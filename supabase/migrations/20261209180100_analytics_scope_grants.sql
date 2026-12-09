GRANT EXECUTE ON FUNCTION
    public.assert_leaderboard_scope(public.leaderboard, DATE),
    public.leaderboard_periods(),
    public.resolve_scrape_pair(public.leaderboard, DATE, TEXT, TIMESTAMPTZ, TIMESTAMPTZ),
    public.leaderboard_series(public.leaderboard, DATE, TEXT, TIMESTAMPTZ, TIMESTAMPTZ, TEXT),
    public.users_history(INT[], public.leaderboard, DATE, TIMESTAMPTZ, TIMESTAMPTZ, TEXT)
TO anon, authenticated;
