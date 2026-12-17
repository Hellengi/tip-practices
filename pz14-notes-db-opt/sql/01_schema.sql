CREATE EXTENSION IF NOT EXISTS pg_stat_statements;
DROP TABLE IF EXISTS notes;
CREATE TABLE notes (
  id BIGSERIAL PRIMARY KEY,
  title TEXT NOT NULL,
  content TEXT NOT NULL,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
INSERT INTO notes (title, content, created_at)
SELECT CASE WHEN i % 1000 = 0 THEN 'redis note ' ELSE 'note ' END || i,
       repeat('text ', 20),
       now() - (i || ' seconds')::interval
FROM generate_series(1, 300000) AS i;
ANALYZE notes;
SELECT count(*), pg_size_pretty(pg_total_relation_size('notes')) AS size FROM notes;
