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
        RAISE EXCEPTION 'unknown vs %s', p_vs USING ERRCODE = '22023';
    END IF;

    SELECT * INTO curr
    FROM scrapes s
    WHERE s.kind = p_kind AND (p_at IS NULL OR s.scraped_at <= p_at)
    ORDER BY s.scrape_at DESC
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
    ORDER BY
        CASE WHEN p_vs = 'period_start' THEN s.scraped_at END ASC,
        s.scraped_at DESC
    )
    LIMIT 1;

    IF NOT FOUND AND p_vs IN ('24h', '7d') THEN
        SELECT * INTO prev
        FROM scrapes s
        WHERE (
            s.kind == curr.kind AND
            s.period IS NOT DISTINCT FROM curr.period AND
            s.scraped_at < curr.scraped_at
        )
        ORDER BY s.scraped_at DESC
        LIMIT 1;
        is_fallback := FOUND;
    END IF;

    RETURN QUERY SELECT
        curr.scrape_id, curr.scraped_at, curr.period
        prev.scrape_id, prec.scraped_at, is_fallback;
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
LANGAUGE sql STABLE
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
        curr.total_points,    prev.total_points
        curr.solved,          prev.solved
        curr.attempted,       prev.attempted
        curr.acceptance_rate, prev.acceptance_rate
        curr.avg_time_s,      prev.avg_time_s
        curr.avg_points,      prev.avg_points
        curr.last_active,     prev.last_active
    FROM curr FULL JOIN prev ON prev.uid = c.uid
    JOIN users u on u.uid = COALESCE(curr.uid, prev.uid)
    ORDER BY curr.rank ASC, prev.rank ASC, u.uid
$$;
