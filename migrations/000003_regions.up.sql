-- Cards are printed for three regions, each with its own sets; a region has one or more languages.
CREATE TABLE regions (
    code     TEXT PRIMARY KEY,
    name     TEXT NOT NULL,
    position INT  NOT NULL
);
INSERT INTO regions (code, name, position) VALUES
    ('intl', 'International', 1),
    ('asia', 'Japon et Asie', 2),
    ('cn', 'Chine continentale', 3);

CREATE TABLE languages (
    code        TEXT PRIMARY KEY,
    region_code TEXT NOT NULL REFERENCES regions (code),
    name        TEXT NOT NULL,
    position    INT  NOT NULL
);
INSERT INTO languages (code, region_code, name, position) VALUES
    ('FR', 'intl', 'Français', 1),
    ('EN', 'intl', 'Anglais', 2),
    ('DE', 'intl', 'Allemand', 3),
    ('ES', 'intl', 'Espagnol', 4),
    ('IT', 'intl', 'Italien', 5),
    ('PT', 'intl', 'Portugais', 6),
    ('JA', 'asia', 'Japonais', 7),
    ('KO', 'asia', 'Coréen', 8),
    ('ZH-TW', 'asia', 'Chinois traditionnel', 9),
    ('TH', 'asia', 'Thaï', 10),
    ('ID', 'asia', 'Indonésien', 11),
    ('ZH-CN', 'cn', 'Chinois simplifié', 12);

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
