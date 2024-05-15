DROP INDEX IF EXISTS products_keyword_tsvector_idx;

ALTER TABLE products
DROP COLUMN keyword_tsvector;

DROP TABLE IF EXISTS products;