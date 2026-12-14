-- Connection setup (DNS + TCP + TLS) paid before the timed scrape;
-- NULL for scrapes before connection warming was implemented or when warming fails
ALTER TABLE scrapes ADD COLUMN connect_ms INT CHECK (connect_ms >= 0);
