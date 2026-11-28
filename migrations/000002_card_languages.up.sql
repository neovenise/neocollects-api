-- A copy is in one of the printed card languages; Chinese needs a region to be told apart.
ALTER TABLE collection_entries
    DROP CONSTRAINT collection_entries_language_check,
    ADD CONSTRAINT collection_entries_language_check
        CHECK (language IN ('FR', 'EN', 'DE', 'ES', 'IT', 'PT', 'JA', 'KO', 'ZH-TW', 'ZH-CN', 'TH', 'ID'));
