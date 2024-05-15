DROP INDEX IF EXISTS newsletters_keyword_tsvector_idx;

ALTER TABLE newsletters DROP COLUMN keyword_tsvector;

DROP TABLE IF EXISTS newsletters;
