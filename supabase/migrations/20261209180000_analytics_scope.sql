-- Period-scoped read API: every time-based query names its leaderboard scope
-- (kind + period), so monthly data is never mixed across months

-- Assert that a leaderboard scope is well formed
CREATE FUNCTION assert_leaderboard_scope(p_kind leaderboard, p_period DATE)
RETURNS VOID
LANGUAGE plpgsql IMMUTABLE
AS $$
BEGIN
    IF p_kind IS NULL THEN
        RAISE EXCEPTION 'leaderboard kind is required' USING ERRCODE = '22023';
    END IF;
    IF p_kind = 'monthly' AND (p_period IS NULL OR EXTRACT(DAY FROM p_period) <> 1) THEN
        RAISE EXCEPTION 'monthly leaderboard needs a period on the first of a month' USING ERRCODE = '22023';
    END IF;
    IF p_kind = 'global' AND p_period IS NOT NULL THEN
        RAISE EXCEPTION 'global leaderboard has no period' USING ERRCODE = '22023';
    END IF;
END
$$;

-- Leaderboard scopes that have scrapes, newest month first
CREATE FUNCTION leaderboard_periods()
RETURNS TABLE (
    kind     leaderboard,
    period   DATE,
    first_at TIMESTAMPTZ,
    last_at  TIMESTAMPTZ,
    scrapes  INT
)
LANGUAGE sql STABLE
SET search_path FROM CURRENT
AS $$
    SELECT s.kind, s.period, MIN(s.scraped_at), MAX(s.scraped_at), COUNT(*)::INT
    FROM scrapes s
    GROUP BY s.kind, s.period
    ORDER BY s.kind, s.period DESC NULLS FIRST
$$;

DROP FUNCTION scrape_pair(leaderboard, TEXT, TIMESTAMPTZ);

-- The current scrape of a leaderboard scope and the baseline to diff it against.
-- current:  latest scrape in scope with scraped_at < p_at (latest overall when NULL)
-- baseline: always in the same scope, chosen by p_vs:
--   last_change  latest earlier scrape whose content differs
--   previous     latest earlier scrape
--   24h | 7d     latest scrape at or before current - interval
--   1d           latest scrape before ET midnight of current's day
--   at           latest scrape at or before p_vs_at
--   period_start earliest scrape in scope
-- When 24h | 1d | 7d | at find nothing that old, the earliest scrape in scope is used and fallback is set
CREATE FUNCTION resolve_scrape_pair(
    p_kind   leaderboard,
    p_period DATE,
    p_vs     TEXT        DEFAULT 'last_change',
    p_at     TIMESTAMPTZ DEFAULT NULL,
    p_vs_at  TIMESTAMPTZ DEFAULT NULL
)
RETURNS TABLE (
    curr_id  BIGINT,
    curr_at  TIMESTAMPTZ,
    period   DATE,
    prev_id  BIGINT,
    prev_at  TIMESTAMPTZ,
    fallback BOOLEAN
)
LANGUAGE plpgsql STABLE
SET search_path FROM CURRENT
AS $$
#variable_conflict use_column
DECLARE
    curr        scrapes;
    prev        scrapes;
    curr_hash   BYTEA;
    cutoff      TIMESTAMPTZ;
    is_fallback BOOLEAN := false;
BEGIN
    PERFORM assert_leaderboard_scope(p_kind, p_period);

    IF p_vs IS NULL OR p_vs NOT IN (
        'last_change', 'previous',
        '24h', '1d', '7d', 'at',
        'period_start'
    ) THEN
        RAISE EXCEPTION 'unknown vs %', p_vs USING ERRCODE = '22023';
    END IF;

    IF (p_vs = 'at') <> (p_vs_at IS NOT NULL) THEN
        RAISE EXCEPTION 'vs_at is required for, and only for, vs = at' USING ERRCODE = '22023';
    END IF;

    SELECT * INTO curr
    FROM scrapes s
    WHERE (
        s.kind = p_kind AND
        s.period IS NOT DISTINCT FROM p_period AND
        (p_at IS NULL OR s.scraped_at < p_at)
    )
    ORDER BY s.scraped_at DESC
    LIMIT 1;

    IF NOT FOUND THEN
        RETURN;
    END IF;

    IF p_vs = 'last_change' THEN
        curr_hash := COALESCE(curr.scrape_hash, compute_scrape_hash(curr.scrape_id));
    END IF;

    cutoff := CASE p_vs
        WHEN '24h' THEN curr.scraped_at - INTERVAL '24 hours'
        WHEN '7d'  THEN curr.scraped_at - INTERVAL '7 days'
        WHEN '1d'  THEN DATE_TRUNC('day', curr.scraped_at, 'America/New_York')
        WHEN 'at'  THEN p_vs_at
    END;

    SELECT * INTO prev
    FROM scrapes s
    WHERE (
        s.kind = curr.kind AND
        s.period IS NOT DISTINCT FROM curr.period AND
        s.scraped_at < curr.scraped_at AND
        CASE
            WHEN p_vs = 'last_change' THEN COALESCE(s.scrape_hash, compute_scrape_hash(s.scrape_id)) <> curr_hash
            WHEN p_vs = '1d'          THEN s.scraped_at < cutoff
            WHEN cutoff IS NOT NULL   THEN s.scraped_at <= cutoff
            ELSE true
        END
    )
    ORDER BY
        CASE WHEN p_vs = 'period_start' THEN s.scraped_at END ASC,
        s.scraped_at DESC
    LIMIT 1;

    IF NOT FOUND AND p_vs IN ('24h', '1d', '7d', 'at') THEN
        SELECT * INTO prev
        FROM scrapes s
        WHERE (
            s.kind = curr.kind AND
            s.period IS NOT DISTINCT FROM curr.period AND
            s.scraped_at < curr.scraped_at
        )
        ORDER BY s.scraped_at ASC
        LIMIT 1;
        is_fallback := FOUND;
    END IF;

    RETURN QUERY SELECT
        curr.scrape_id, curr.scraped_at, curr.period,
        prev.scrape_id, prev.scraped_at, is_fallback;
END
$$;

DROP FUNCTION leaderboard_series(leaderboard, TEXT, TIMESTAMPTZ, TIMESTAMPTZ, TEXT);

-- Distribution of a metric over time within one leaderboard scope, window [p_from, p_to)
CREATE FUNCTION leaderboard_series(
    p_kind   leaderboard,
    p_period DATE,
    p_metric TEXT,
    p_from   TIMESTAMPTZ,
    p_to     TIMESTAMPTZ,
    p_bucket TEXT DEFAULT NULL
)
RETURNS TABLE (
    bucket       TIMESTAMPTZ,
    scrape_id    BIGINT,
    scraped_at   TIMESTAMPTZ,
    players      INT,
    mean         DOUBLE PRECISION,
    min          DOUBLE PRECISION,
    p10          DOUBLE PRECISION,
    p25          DOUBLE PRECISION,
    median       DOUBLE PRECISION,
    p75          DOUBLE PRECISION,
    p90          DOUBLE PRECISION,
    max          DOUBLE PRECISION,
    top1_points  INT,
    top10_points INT,
    top25_points INT,
    top50_points INT
)
LANGUAGE plpgsql STABLE
SET search_path FROM CURRENT
AS $$
#variable_conflict use_column
DECLARE
    unit TEXT;
BEGIN
    PERFORM assert_leaderboard_scope(p_kind, p_period);
    PERFORM assert_metric(p_metric);
    unit := resolve_bucket(p_from, p_to, p_bucket);

    RETURN QUERY
    WITH picked AS (
        SELECT DISTINCT ON (1)
            DATE_TRUNC(unit, s.scraped_at, 'America/New_York') AS bucket,
            s.scrape_id,
            s.scraped_at
        FROM scrapes s
        WHERE (
            s.kind = p_kind AND
            s.period IS NOT DISTINCT FROM p_period AND
            s.scraped_at >= p_from AND
            s.scraped_at <  p_to
        )
        ORDER BY 1, s.scraped_at DESC
    ), agg AS (
        SELECT
            p.bucket, p.scrape_id, p.scraped_at,
            COUNT(*)::int AS players,
            AVG(entry_metric(e, p_metric)) AS mean,
            MIN(entry_metric(e, p_metric)) AS min,
            MAX(entry_metric(e, p_metric)) AS max,
            percentile_cont(ARRAY[0.1, 0.25, 0.5, 0.75, 0.9])
                WITHIN GROUP (ORDER BY entry_metric(e, p_metric)) AS q,
            MAX(e.rank) AS max_rank,
            MIN(e.total_points) FILTER (WHERE e.rank <= 1)  AS top1,
            MIN(e.total_points) FILTER (WHERE e.rank <= 10) AS top10,
            MIN(e.total_points) FILTER (WHERE e.rank <= 25) AS top25,
            MIN(e.total_points) FILTER (WHERE e.rank <= 50) AS top50
        FROM picked p JOIN scrape_entries e ON e.scrape_id = p.scrape_id
        GROUP BY p.bucket, p.scrape_id, p.scraped_at
    )
    SELECT
        a.bucket, a.scrape_id, a.scraped_at, a.players, a.mean,
        a.min, a.q[1], a.q[2], a.q[3], a.q[4], a.q[5], a.max,
        a.top1,
        CASE WHEN a.max_rank >= 10 THEN a.top10 END,
        CASE WHEN a.max_rank >= 25 THEN a.top25 END,
        CASE WHEN a.max_rank >= 50 THEN a.top50 END
    FROM agg a
    ORDER BY a.bucket;
END
$$;

DROP FUNCTION user_history(INT, leaderboard, TIMESTAMPTZ, TIMESTAMPTZ, TEXT);

-- Entries of several users over time within one leaderboard scope, window [p_from, p_to).
-- Each bucket uses its latest scrape and has one row per requested uid; users missing
-- from that scrape get present = false and NULL metrics. Buckets without scrapes are omitted
CREATE FUNCTION users_history(
    p_uids   INT[],
    p_kind   leaderboard,
    p_period DATE,
    p_from   TIMESTAMPTZ,
    p_to     TIMESTAMPTZ,
    p_bucket TEXT DEFAULT NULL
)
RETURNS TABLE (
    bucket           TIMESTAMPTZ,
    scrape_id        BIGINT,
    scraped_at       TIMESTAMPTZ,
    uid              INT,
    present          BOOLEAN,
    leaderboard_size INT,
    rank             INT,
    total_points     INT,
    solved           INT,
    attempted        INT,
    acceptance_rate  DOUBLE PRECISION,
    avg_time_s       DOUBLE PRECISION,
    avg_points       DOUBLE PRECISION,
    last_active      TIMESTAMPTZ
)
LANGUAGE plpgsql STABLE
SET search_path FROM CURRENT
AS $$
#variable_conflict use_column
DECLARE
    unit TEXT;
BEGIN
    PERFORM assert_leaderboard_scope(p_kind, p_period);
    IF p_uids IS NULL OR cardinality(p_uids) NOT BETWEEN 1 AND 100 THEN
        RAISE EXCEPTION 'uids must have 1 to 100 entries' USING ERRCODE = '22023';
    END IF;
    unit := resolve_bucket(p_from, p_to, p_bucket);

    RETURN QUERY
    WITH picked AS (
        SELECT DISTINCT ON (1)
            DATE_TRUNC(unit, s.scraped_at, 'America/New_York') AS bucket,
            s.scrape_id,
            s.scraped_at
        FROM scrapes s
        WHERE (
            s.kind = p_kind AND
            s.period IS NOT DISTINCT FROM p_period AND
            s.scraped_at >= p_from AND
            s.scraped_at <  p_to
        )
        ORDER BY 1, s.scraped_at DESC
    ), sizes AS (
        SELECT e.scrape_id, COUNT(*)::INT AS n
        FROM picked p JOIN scrape_entries e ON e.scrape_id = p.scrape_id
        GROUP BY e.scrape_id
    ), ids AS (
        SELECT DISTINCT x AS id FROM unnest(p_uids) AS x
    )
    SELECT
        p.bucket, p.scrape_id, p.scraped_at, ids.id,
        e.scrape_id IS NOT NULL,
        COALESCE(z.n, 0),
        e.rank, e.total_points, e.solved, e.attempted,
        e.acceptance_rate, e.avg_time_s, e.avg_points, e.last_active
    FROM picked p
    CROSS JOIN ids
    LEFT JOIN scrape_entries e ON e.scrape_id = p.scrape_id AND e.uid = ids.id
    LEFT JOIN sizes z ON z.scrape_id = p.scrape_id
    ORDER BY p.bucket, ids.id;
END
$$;
