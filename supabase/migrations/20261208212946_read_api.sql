-- Extract a metric from a singular scrape entry
CREATE FUNCTION entry_metric(e scrape_entries, p_metric TEXT)
RETURNS DOUBLE PRECISION
LANGUAGE sql IMMUTABLE
AS $$
    SELECT CASE p_metric
        WHEN 'rank'            THEN e.rank::float8
        WHEN 'total_points'    THEN e.total_points::float8
        WHEN 'solved'          THEN e.solved::float8
        WHEN 'attempted'       THEN e.attempted::float8
        WHEN 'acceptance_rate' THEN e.acceptance_rate
        WHEN 'avg_time_s'      THEN e.avg_time_s
        WHEN 'avg_points'      THEN e.avg_points
    END
$$;

-- Assert that a metric is valid
CREATE FUNCTION assert_metric(p_metric TEXT)
RETURNS VOID
LANGUAGE plpgsql IMMUTABLE
AS $$
BEGIN
    IF p_metric IS NULL or p_metric NOT IN (
        'rank', 'total_points', 'solved', 'attempted',
        'acceptance_rate', 'avg_time_s', 'avg_points'
    ) THEN
        RAISE EXCEPTION 'unknown metric %', p_metric USING ERRCODE = '22023';
    END IF;
END
$$;

-- The latest scrape of a leaderboard kind and the previous scrape to diff it against
CREATE FUNCTION scrape_pair(
    p_kind leaderboard,
    p_vs   TEXT        DEFAULT 'last_change',
    p_at   TIMESTAMPTZ DEFAULT NULL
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
    is_fallback BOOLEAN := false;
BEGIN
    IF p_vs IS NULL OR p_vs NOT IN (
        'last_change', 'previous',
        '24h', '7d',
        'period_start'
    ) THEN
        RAISE EXCEPTION 'unknown vs %', p_vs USING ERRCODE = '22023';
    END IF;

    SELECT * INTO curr
    FROM scrapes s
    WHERE s.kind = p_kind AND (p_at IS NULL OR s.scraped_at <= p_at)
    ORDER BY s.scraped_at DESC
    LIMIT 1;

    IF NOT FOUND THEN
        RETURN;
    END IF;

    curr_hash := COALESCE(curr.scrape_hash, compute_scrape_hash(curr.scrape_id));

    SELECT * INTO prev
    FROM scrapes s
    WHERE (
        s.kind = curr.kind AND
        s.period IS NOT DISTINCT FROM curr.period AND
        s.scraped_at < curr.scraped_at AND
        CASE p_vs
            WHEN 'last_change' THEN COALESCE(s.scrape_hash, compute_scrape_hash(s.scrape_id)) <> curr_hash
            WHEN '24h'         THEN s.scraped_at <= curr.scraped_at - INTERVAL '24 hours'
            WHEN '7d'          THEN s.scraped_at <= curr.scraped_at - INTERVAL '7 days'
            ELSE true
        END
    )
    ORDER BY
        CASE WHEN p_vs = 'period_start' THEN s.scraped_at END ASC,
        s.scraped_at DESC
    LIMIT 1;

    IF NOT FOUND AND p_vs IN ('24h', '7d') THEN
        SELECT * INTO prev
        FROM scrapes s
        WHERE (
            s.kind = curr.kind AND
            s.period IS NOT DISTINCT FROM curr.period AND
            s.scraped_at < curr.scraped_at
        )
        ORDER BY s.scraped_at DESC
        LIMIT 1;
        is_fallback := FOUND;
    END IF;

    RETURN QUERY SELECT
        curr.scrape_id, curr.scraped_at, curr.period,
        prev.scrape_id, prev.scraped_at, is_fallback;
END
$$;

-- Diff leaderboards
CREATE FUNCTION leaderboard_diff(p_curr BIGINT, p_prev BIGINT)
RETURNS TABLE (
    uid                  INT,
    username             TEXT,
    member_since         DATE,
    status               TEXT,
    rank                 INT,
    prev_rank            INT,
    total_points         INT,
    prev_total_points    INT,
    solved               INT,
    prev_solved          INT,
    attempted            INT,
    prev_attempted       INT,
    acceptance_rate      DOUBLE PRECISION,
    prev_acceptance_rate DOUBLE PRECISION,
    avg_time_s           DOUBLE PRECISION,
    prev_avg_time_s      DOUBLE PRECISION,
    avg_points           DOUBLE PRECISION,
    prev_avg_points      DOUBLE PRECISION,
    last_active          TIMESTAMPTZ,
    prev_last_active     TIMESTAMPTZ
)
LANGUAGE sql STABLE
SET search_path FROM CURRENT
AS $$
    WITH curr AS (SELECT * FROM scrape_entries WHERE scrape_id = p_curr),
         prev AS (SELECT * FROM scrape_entries WHERE scrape_id = p_prev)
    SELECT
        u.uid, u.username, u.member_since,
        CASE
            WHEN prev.uid IS NULL then 'new'
            WHEN curr.uid IS NULL then 'dropped'
            ELSE 'same'
        END,
        curr.rank,            prev.rank,
        curr.total_points,    prev.total_points,
        curr.solved,          prev.solved,
        curr.attempted,       prev.attempted,
        curr.acceptance_rate, prev.acceptance_rate,
        curr.avg_time_s,      prev.avg_time_s,
        curr.avg_points,      prev.avg_points,
        curr.last_active,     prev.last_active
    FROM curr FULL JOIN prev ON prev.uid = curr.uid
    JOIN users u on u.uid = COALESCE(curr.uid, prev.uid)
    ORDER BY curr.rank ASC, prev.rank ASC, u.uid
$$;

-- Validate a time range and determine the unit to bucket it by
CREATE FUNCTION resolve_bucket(p_from TIMESTAMPTZ, p_to TIMESTAMPTZ, p_bucket TEXT)
RETURNS TEXT
LANGUAGE plpgsql IMMUTABLE
AS $$
DECLARE
    span   INTERVAL;
    bucket TEXT;
BEGIN
    IF p_from IS NULL OR p_to IS NULL or p_from >= p_to THEN
        RAISE EXCEPTION 'range must have from < to' USING ERRCODE = '22023';
    END IF;

    span := p_to - p_from;
    IF span > INTERVAL '1000 days' THEN
        RAISE EXCEPTION 'range longer than 1000 days' USING ERRCODE = '22023';
    END IF;

    bucket := COALESCE(p_bucket, CASE
        WHEN span <= INTERVAL '4 days'   THEN 'hour'
        WHEN span <= INTERVAL '180 days' THEN 'day'
        ELSE 'week'
    END);

    IF bucket NOT IN ('hour', 'day', 'week') THEN
        RAISE EXCEPTION 'unknown bucket %', bucket USING ERRCODE = '22023';
    END IF;

    IF EXTRACT(EPOCH FROM span) / EXTRACT(EPOCH FROM ('1' || bucket)::INTERVAL) > 1000 THEN
        RAISE EXCEPTION 'range has more than 1000 buckets' USING ERRCODE = '22023';
    END IF;

    RETURN bucket;
END
$$;

-- Map a leaderboard over time
CREATE FUNCTION leaderboard_series(
    p_kind   leaderboard,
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
    PERFORM assert_metric(p_metric);
    unit := resolve_bucket(p_from, p_to, p_bucket);

    IF p_kind = 'monthly' AND
       DATE_TRUNC('month', p_from, 'America/New_York') <> DATE_TRUNC('month', p_to, 'America/New_York')
    THEN
        RAISE EXCEPTION 'monthly range must be in the same period' USING ERRCODE = '22023';
    END IF;

    RETURN QUERY
    WITH picked AS (
        SELECT DISTINCT ON (1)
            DATE_TRUNC(unit, s.scraped_at, 'America/New_York') AS bucket,
            s.scrape_id,
            s.scraped_at
        FROM scrapes s
        WHERE s.kind = p_kind AND s.scraped_at BETWEEN p_from AND p_to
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

-- Build a generalized histogram for a metric
CREATE FUNCTION metric_histogram(
    p_curr   BIGINT,
    p_prev   BIGINT,
    p_metric TEXT,
    p_bins   INT DEFAULT 20
)
RETURNS TABLE (
    bin    INT,
    lo     DOUBLE PRECISION,
    hi     DOUBLE PRECISION,
    n_now  INT,
    n_then INT
)
LANGUAGE plpgsql STABLE
SET search_path FROM CURRENT
AS $$
#variable_conflict use_column
BEGIN
    PERFORM assert_metric(p_metric);
    IF p_bins IS NULL or p_bins < 1 OR p_bins > 100 THEN
        RAISE EXCEPTION 'bins must be in [1, 100]' USING ERRCODE = '22023';
    END IF;

    RETURN QUERY
    WITH v AS (
        SELECT true AS is_now, entry_metric(e1, p_metric) AS x
        FROM scrape_entries e1 WHERE e1.scrape_id = p_curr
        UNION ALL
        SELECT false, entry_metric(e2, p_metric)
        FROM scrape_entries e2 WHERE e2.scrape_id = p_prev
    ), r AS (
        SELECT
            MIN(v.x) AS lo,
            CASE
                WHEN MAX(v.x) > MIN(v.x) THEN MAX(v.x)
                ELSE MIN(v.x) + 1
            END AS hi
        FROM v
    ), b AS (
        SELECT
            LEAST(width_bucket(v.x, r.lo, r.hi, p_bins), p_bins) AS bin,
            v.is_now
        FROM v, r
    )
    SELECT
        g.bin,
        r.lo + (g.bin - 1) * (r.hi - r.lo) / p_bins,
        r.lo + g.bin * (r.hi - r.lo) / p_bins,
        (COUNT(b.bin) FILTER (WHERE b.is_now))::INT,
        (COUNT(b.bin) FILTER (WHERE NOT b.is_now))::INT
    FROM r
    CROSS JOIN GENERATE_SERIES(1, p_bins) AS g(bin)
    LEFT JOIN b ON b.bin = g.bin
    WHERE r.lo IS NOT NULL
    GROUP BY g.bin, r.lo, r.hi
    ORDER BY g.bin;
END
$$;

-- Summary statistics of a metric
CREATE FUNCTION metric_summary(p_curr BIGINT, p_prev BIGINT, p_metric TEXT)
RETURNS TABLE (
    side   TEXT,  -- now|then
    n      INT,
    mean   DOUBLE PRECISION,
    stddev DOUBLE PRECISION,
    min    DOUBLE PRECISION,
    p10    DOUBLE PRECISION,
    p25    DOUBLE PRECISION,
    median DOUBLE PRECISION,
    p75    DOUBLE PRECISION,
    p90    DOUBLE PRECISION,
    max    DOUBLE PRECISION
)
LANGUAGE plpgsql STABLE
SET search_path FROM CURRENT
AS $$
#variable_conflict use_column
BEGIN
    PERFORM assert_metric(p_metric);

    RETURN QUERY
    WITH v AS (
        SELECT 'now' AS side, entry_metric(e1, p_metric) AS x
        FROM scrape_entries e1 WHERE e1.scrape_id = p_curr
        UNION ALL
        SELECT 'then' AS side, entry_metric(e2, p_metric)
        FROM scrape_entries e2 WHERE e2.scrape_id = p_prev
    ), agg AS (
        SELECT
            v.side,
            COUNT(*)::INT AS n,
            AVG(v.x) AS mean,
            stddev_samp(v.x) AS stddev,
            MIN(v.x) AS min,
            MAX(v.x) AS max,
            PERCENTILE_CONT(ARRAY[0.1, 0.25, 0.5, 0.75, 0.9])
                WITHIN GROUP (ORDER BY v.x) AS q
        FROM v
        GROUP BY v.side
    )
    SELECT
        a.side, a.n, a.mean, a.stddev,
        a.min, a.q[1], a.q[2], a.q[3], a.q[4], a.q[5], a.max
    FROM agg a
    ORDER BY a.side;
END
$$;

-- User profile data
CREATE FUNCTION user_profile(p_uid INT)
RETURNS TABLE (
    uid             INT,
    username        TEXT,
    member_since    DATE,
    first_seen      TIMESTAMPTZ,
    last_seen       TIMESTAMPTZ,
    monthly_scrapes INT,
    global_scrapes  INT
)
LANGUAGE sql STABLE
SET search_path FROM CURRENT
AS $$
    SELECT
        u.uid, u.username, u.member_since,
        MIN(s.scraped_at), MAX(s.scraped_at),
        (COUNT(*) FILTER (WHERE s.kind = 'monthly'))::INT,
        (COUNT(*) FILTER (WHERE s.kind = 'global'))::INT
    FROM users u
    LEFT JOIN scrape_entries e ON e.uid = u.uid
    LEFT JOIN scrapes s ON s.scrape_id = e.scrape_id
    WHERE u.uid = p_uid
    GROUP BY u.uid
$$;

-- User entries over time
CREATE FUNCTION user_history(
    p_uid    INT,
    p_kind   leaderboard,
    p_from   TIMESTAMPTZ,
    p_to     TIMESTAMPTZ,
    p_bucket TEXT DEFAULT NULL
)
RETURNS TABLE (
    bucket           TIMESTAMPTZ,
    scrape_id        BIGINT,
    scraped_at       TIMESTAMPTZ,
    period           DATE,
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
    unit := resolve_bucket(p_from, p_to, p_bucket);

    RETURN QUERY
    WITH picked AS (
        SELECT DISTINCT ON (1)
            DATE_TRUNC(unit, s.scraped_at, 'America/New_York') AS bucket,
            s.scrape_id, s.scraped_at, s.period,
            e.rank, e.total_points, e.solved, e.attempted,
            e.acceptance_rate, e.avg_time_s, e.avg_points, e.last_active
        FROM scrape_entries e
        JOIN scrapes s ON s.scrape_id = e.scrape_id
        WHERE (
            e.uid = p_uid AND
            s.kind = p_kind AND
            s.scraped_at BETWEEN p_from AND p_to
        )
        ORDER BY 1, s.scraped_at DESC
    )
    SELECT
        p.bucket, p.scrape_id, p.scraped_at, p.period,
        (SELECT COUNT(*) FROM scrape_entries e WHERE e.scrape_id = p.scrape_id)::int,
        p.rank, p.total_points, p.solved, p.attempted,
        p.acceptance_rate, p.avg_time_s, p.avg_points, p.last_active
    FROM picked p
    ORDER BY p.bucket;
END
$$;
