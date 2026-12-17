\echo === 1. OFFSET ===
EXPLAIN (ANALYZE, BUFFERS)
SELECT id, title, created_at FROM notes ORDER BY created_at DESC, id DESC OFFSET 250000 LIMIT 20;
\echo === 2. keyset ===
SELECT created_at AS c, id AS i FROM notes ORDER BY created_at DESC, id DESC OFFSET 250000 LIMIT 1 \gset
EXPLAIN (ANALYZE, BUFFERS)
SELECT id, title, created_at FROM notes WHERE (created_at, id) < (:'c', :i) ORDER BY created_at DESC, id DESC LIMIT 20;
\echo === 3. search ===
EXPLAIN (ANALYZE, BUFFERS)
SELECT id, title FROM notes WHERE to_tsvector('simple', title) @@ plainto_tsquery('simple', 'redis');
