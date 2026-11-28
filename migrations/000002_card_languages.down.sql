-- Fails while a Chinese entry exists: it has no two-letter code to fall back to.
ALTER TABLE collection_entries
    DROP CONSTRAINT collection_entries_language_check,
    ADD CONSTRAINT collection_entries_language_check CHECK (language ~ '^[A-Z]{2}$');
