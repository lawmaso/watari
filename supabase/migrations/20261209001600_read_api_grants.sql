GRANT EXECUTE ON FUNCTION
    public.entry_metric(public.scrape_entries, TEXT),
    public.assert_metric(TEXT),
    public.scrape_pair(public.leaderboard, TEXT, TIMESTAMPTZ),
    public.leaderboard_diff(BIGINT, BIGINT),
    public.resolve_bucket(TIMESTAMPTZ, TIMESTAMPTZ, TEXT),
    public.leaderboard_series(public.leaderboard, TEXT, TIMESTAMPTZ, TIMESTAMPTZ, TEXT),
    public.metric_histogram(BIGINT, BIGINT, TEXT, INT),
    public.metric_summary(BIGINT, BIGINT, TEXT),
    public.user_profile(INT),
    public.user_history(INT, public.leaderboard, TIMESTAMPTZ, TIMESTAMPTZ, TEXT)
TO anon, authenticated;
