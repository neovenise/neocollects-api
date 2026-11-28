-- Cards are printed for three regions, each with its own sets; a region has one or more languages.
-- Codes only: each application names them in its user's language. position orders the lists.
CREATE TABLE regions (
    code     TEXT PRIMARY KEY,
    position INT  NOT NULL
);
INSERT INTO regions (code, position) VALUES ('intl', 1), ('asia', 2), ('cn', 3);

CREATE TABLE languages (
    code        TEXT PRIMARY KEY,
    region_code TEXT NOT NULL REFERENCES regions (code),
    position    INT  NOT NULL
);
INSERT INTO languages (code, region_code, position) VALUES
    ('FR', 'intl', 1), ('EN', 'intl', 2), ('DE', 'intl', 3), ('ES', 'intl', 4), ('IT', 'intl', 5), ('PT', 'intl', 6),
    ('JA', 'asia', 7), ('KO', 'asia', 8), ('ZH-TW', 'asia', 9), ('TH', 'asia', 10), ('ID', 'asia', 11),
    ('ZH-CN', 'cn', 12);

-- Everything stored so far is international: the default fills the existing rows.
ALTER TABLE blocks ADD COLUMN region_code TEXT NOT NULL DEFAULT 'intl' REFERENCES regions (code);
ALTER TABLE sets   ADD COLUMN region_code TEXT NOT NULL DEFAULT 'intl' REFERENCES regions (code);
CREATE INDEX sets_region_idx ON sets (region_code);

-- The languages a set was printed in; sets.name and the counts stay those of its reference language.
CREATE TABLE set_languages (
    set_id         TEXT NOT NULL REFERENCES sets (id) ON DELETE CASCADE,
    language_code  TEXT NOT NULL REFERENCES languages (code),
    name           TEXT NOT NULL,
    official_count INT  NOT NULL,
    total_count    INT  NOT NULL,
    release_date   DATE,
    PRIMARY KEY (set_id, language_code)
);

-- A card in one language; cards.name stays that of its reference language.
CREATE TABLE card_languages (
    card_id          TEXT NOT NULL REFERENCES cards (id) ON DELETE CASCADE,
    language_code    TEXT NOT NULL REFERENCES languages (code),
    name             TEXT NOT NULL,
    name_search      TEXT NOT NULL,
    source_image_url TEXT,
    PRIMARY KEY (card_id, language_code)
);

-- The catalog stored so far was imported in French.
INSERT INTO set_languages (set_id, language_code, name, official_count, total_count, release_date)
SELECT id, 'FR', name, official_count, total_count, release_date FROM sets;
INSERT INTO card_languages (card_id, language_code, name, name_search, source_image_url)
SELECT id, 'FR', name, name_search, source_image_url FROM cards;
