-- Hash column for scrapes
ALTER TABLE scrapes ADD COLUMN scrape_hash BYTEA;

-- Canonical text hash for each scrape
CREATE FUNCTION compute_scrape_hash(p_scrape_id BIGINT)
RETURNS BYTEA
LANGUAGE sql STABLE
SET search_path FROM CURRENT
AS $$
    SELECT sha256(convert_to(COALESCE(string_agg(
        concat_ws('|',
            uid, rank, total_points,
            solved, attempted, acceptance_rate,
            avg_time_s, avg_points, EXTRACT(EPOCH FROM last_active)
        ),
        E'\n'
        ORDER BY uid
    ), ''), 'UTF8'))
    FROM scrape_entries
    WHERE scrape_id = p_scrape_id;
$$;

-- Compute scrape hashes for new scrapes
CREATE FUNCTION update_scrape_hashes()
RETURNS TRIGGER
LANGUAGE plpgsql VOLATILE
SET search_path FROM CURRENT
AS $$
BEGIN
    UPDATE scrapes s
    SET scrape_hash = compute_scrape_hash(s.scrape_id)
    WHERE scrape_id IN (SELECT DISTINCT n.scrape_id FROM new_entries n);
    RETURN NULL;
END
$$;

-- Trigger on new scrape entries being inserted
CREATE TRIGGER scrape_entries_update_hash
AFTER INSERT ON scrape_entries
REFERENCING NEW TABLE AS new_entries
FOR EACH STATEMENT EXECUTE FUNCTION update_scrape_hashes();

-- Backfill the hash for all previous scrapes
UPDATE scrapes SET scrape_hash = compute_scrape_hash(scrape_id);
