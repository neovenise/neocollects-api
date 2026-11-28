-- Rows of the other regions stay in blocks, sets and cards: nothing tells them apart afterwards.
DROP TABLE card_languages;
DROP TABLE set_languages;
DROP INDEX sets_region_idx;
ALTER TABLE sets   DROP COLUMN region_code;
ALTER TABLE blocks DROP COLUMN region_code;
DROP TABLE languages;
DROP TABLE regions;
