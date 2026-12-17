CREATE INDEX IF NOT EXISTS idx_notes_created_id ON notes (created_at, id);
CREATE INDEX IF NOT EXISTS idx_notes_title_gin ON notes USING GIN (to_tsvector('simple', title));
ANALYZE notes;
\di+ notes*
\di+ idx*
