INSERT INTO notes (title, content)
SELECT 'Go ' || i, 'fixture' FROM generate_series(1, 3) AS i;
INSERT INTO notes (title, content) VALUES ('PostgreSQL', 'fixture');
