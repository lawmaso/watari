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

