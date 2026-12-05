-- The whole schema: catalog, accounts, collection and lists.
-- The catalog follows CardCorpus (cardcorpus.com, CC BY 4.0) and its structure:
-- catalogs hold sets, sets hold cards, cards hold variants (what a copy is).
-- Columns hold what is searched, sorted, joined or listed; `raw` keeps CardCorpus's
-- whole object, so nothing it publishes is lost. ../neocollects-importer fills it.

------------------------------------------------------------------------------
-- Catalog
------------------------------------------------------------------------------

-- Cards are printed for four regions; codes only, each app names them.
CREATE TABLE regions (
    code     TEXT PRIMARY KEY,
    position INT  NOT NULL
);
INSERT INTO regions (code, position) VALUES ('intl', 1), ('asia', 2), ('id', 3), ('cn', 4);

-- A catalog is one numbering structure, mostly one language; regions group them.
CREATE TABLE catalogs (
    id          TEXT PRIMARY KEY,
    region_code TEXT NOT NULL REFERENCES regions (code),
    language    TEXT NOT NULL,
    short       TEXT NOT NULL DEFAULT '',
    position    INT  NOT NULL
);

-- Print languages by region, every CardCorpus catalog's, loaded or not:
-- a copy may be in any language of its card's region.
CREATE TABLE languages (
    code        TEXT PRIMARY KEY,
    region_code TEXT NOT NULL REFERENCES regions (code),
    catalog_id  TEXT NOT NULL,
    label       TEXT NOT NULL,
    position    INT  NOT NULL
);

-- Labels of every coded value (rarity, finish, role…), by group.
CREATE TABLE vocabulary (
    kind     TEXT  NOT NULL,
    value    TEXT  NOT NULL,
    label    TEXT  NOT NULL,
    position INT   NOT NULL,
    tier     TEXT,
    rank     INT,
    raw      JSONB NOT NULL,
    PRIMARY KEY (kind, value)
);

CREATE TABLE eras (
    id           TEXT PRIMARY KEY,
    catalog_id   TEXT NOT NULL REFERENCES catalogs (id),
    name         TEXT NOT NULL,
    english_name TEXT NOT NULL,
    position     INT  NOT NULL
);

CREATE TABLE lines (
    id         TEXT PRIMARY KEY,
    catalog_id TEXT NOT NULL REFERENCES catalogs (id),
    name       TEXT NOT NULL
);

CREATE TABLE distribution_series (
    id       TEXT PRIMARY KEY,
    name     TEXT  NOT NULL,
    category TEXT  NOT NULL,
    raw      JSONB NOT NULL
);

CREATE TABLE distributions (
    id        TEXT PRIMARY KEY,
    name      TEXT  NOT NULL,
    short     TEXT,
    category  TEXT  NOT NULL,
    series_id TEXT REFERENCES distribution_series (id),
    raw       JSONB NOT NULL
);

-- position: the set's place in its catalog's list (era, date, then CardCorpus's order).
-- released: 1999, 1999-06 or 1999-06-16, as precisely as known.
-- printed_code: NULL with printed_code_known = true when the cards print none.
CREATE TABLE sets (
    id                 TEXT PRIMARY KEY,
    catalog_id         TEXT    NOT NULL REFERENCES catalogs (id),
    position           INT     NOT NULL,
    name               TEXT    NOT NULL,
    english_name       TEXT    NOT NULL,
    era_id             TEXT REFERENCES eras (id),
    type               TEXT    NOT NULL,
    language           TEXT    NOT NULL,
    line_id            TEXT REFERENCES lines (id),
    line_part          TEXT,
    printed_total      INT,
    actual_total       INT,
    card_count         INT     NOT NULL,
    released           TEXT,
    released_inferred  BOOLEAN NOT NULL DEFAULT false,
    code               TEXT,
    printed_code       TEXT,
    printed_code_known BOOLEAN NOT NULL DEFAULT false,
    logo_key           TEXT,
    symbol_key         TEXT,
    back_key           TEXT,
    raw                JSONB   NOT NULL
);
CREATE INDEX sets_catalog_idx ON sets (catalog_id, position);
CREATE INDEX sets_era_idx ON sets (era_id);
CREATE INDEX sets_code_idx ON sets (upper(code));
CREATE INDEX sets_printed_code_idx ON sets (upper(printed_code));

-- The other set may be outside the loaded catalogs: no foreign key on it.
CREATE TABLE set_links (
    set_id          TEXT NOT NULL REFERENCES sets (id) ON DELETE CASCADE,
    position        INT  NOT NULL,
    other_set_id    TEXT NOT NULL,
    other_catalog   TEXT NOT NULL,
    relation        TEXT NOT NULL,
    direction       TEXT NOT NULL,
    same_card_count INT  NOT NULL,
    PRIMARY KEY (set_id, other_set_id, relation, direction)
);

CREATE TABLE set_distributions (
    set_id          TEXT NOT NULL REFERENCES sets (id) ON DELETE CASCADE,
    distribution_id TEXT NOT NULL REFERENCES distributions (id),
    position        INT  NOT NULL,
    as_kind         TEXT,
    region          TEXT,
    PRIMARY KEY (set_id, distribution_id)
);

CREATE TABLE artists (
    id         TEXT PRIMARY KEY,
    name       TEXT   NOT NULL,
    credits    TEXT[] NOT NULL DEFAULT '{}',
    card_count INT    NOT NULL
);

CREATE TABLE characters (
    id         TEXT PRIMARY KEY,
    name       TEXT NOT NULL,
    card_count INT  NOT NULL
);

CREATE TABLE pokemon_families (
    id  TEXT PRIMARY KEY,
    raw JSONB NOT NULL
);

CREATE TABLE species (
    dex         INT PRIMARY KEY,
    name        TEXT   NOT NULL,
    names       JSONB  NOT NULL DEFAULT '{}',
    generation  INT    NOT NULL,
    family_id   TEXT   NOT NULL REFERENCES pokemon_families (id),
    types       TEXT[] NOT NULL DEFAULT '{}',
    artwork_key TEXT,
    card_count  INT    NOT NULL,
    raw         JSONB  NOT NULL
);

CREATE TABLE species_forms (
    id          TEXT PRIMARY KEY,
    species     INT    NOT NULL REFERENCES species (dex),
    position    INT    NOT NULL,
    name        TEXT   NOT NULL,
    names       JSONB  NOT NULL DEFAULT '{}',
    category    TEXT,
    types       TEXT[] NOT NULL DEFAULT '{}',
    artwork_key TEXT,
    raw         JSONB  NOT NULL
);

-- raw: every print of the painting, grouped card by card, and their links.
CREATE TABLE paintings (
    id               TEXT PRIMARY KEY,
    first_print_set  TEXT  NOT NULL,
    first_print_card TEXT  NOT NULL,
    print_count      INT   NOT NULL,
    card_count       INT   NOT NULL,
    raw              JSONB NOT NULL
);

-- Cards that play the same whatever their picture; raw holds errata and cards.
CREATE TABLE plays (
    id         TEXT PRIMARY KEY,
    name       TEXT  NOT NULL,
    card_count INT   NOT NULL,
    raw        JSONB NOT NULL
);

-- Hand-picked lists of variants across sets ("All 25th Stamped Cards").
CREATE TABLE curated_collections (
    id    TEXT PRIMARY KEY,
    title TEXT  NOT NULL,
    raw   JSONB NOT NULL
);

-- One entry of a set's checklist. name is as printed, english_name on every card.
-- number_value: the digits of number_short, for the scanner and sorting.
-- picture_variant: whose photo image_key is (CardCorpus's picture.front.of).
-- text: the printed text (text/{set}.json); hp, types… are copied out of it.
CREATE TABLE cards (
    set_id            TEXT    NOT NULL REFERENCES sets (id),
    id                TEXT    NOT NULL,
    position          INT     NOT NULL,
    name              TEXT    NOT NULL,
    english_name      TEXT    NOT NULL,
    subtitle          TEXT,
    english_subtitle  TEXT,
    name_search       TEXT    NOT NULL,
    number_printed    TEXT,
    number_short      TEXT    NOT NULL,
    number_value      INT,
    rarity            TEXT,
    card_type         TEXT,
    language          TEXT    NOT NULL,
    released          TEXT,
    released_sort     TEXT    NOT NULL,
    released_inferred BOOLEAN NOT NULL DEFAULT false,
    credit            TEXT,
    default_variant   TEXT    NOT NULL,
    picture_variant   TEXT,
    image_key         TEXT,
    thumb_key         TEXT,
    painting_id       TEXT,
    play_id           TEXT,
    hp                INT,
    types             TEXT[]  NOT NULL DEFAULT '{}',
    stage             TEXT,
    subtype           TEXT,
    evolves_from      TEXT,
    text              JSONB,
    text_checked      TEXT,
    raw               JSONB   NOT NULL,
    PRIMARY KEY (set_id, id)
);
CREATE INDEX cards_set_position_idx ON cards (set_id, position);
CREATE INDEX cards_name_search_idx ON cards (name_search text_pattern_ops);
CREATE INDEX cards_number_idx ON cards (number_value, set_id);
CREATE INDEX cards_number_short_idx ON cards (upper(number_short));
CREATE INDEX cards_rarity_idx ON cards (rarity);
CREATE INDEX cards_types_idx ON cards USING GIN (types);
CREATE INDEX cards_released_idx ON cards (released_sort);
CREATE INDEX cards_painting_idx ON cards (painting_id) WHERE painting_id IS NOT NULL;
CREATE INDEX cards_play_idx ON cards (play_id) WHERE play_id IS NOT NULL;

CREATE TABLE card_artists (
    set_id    TEXT NOT NULL,
    card_id   TEXT NOT NULL,
    position  INT  NOT NULL,
    artist_id TEXT NOT NULL REFERENCES artists (id),
    name      TEXT NOT NULL,
    PRIMARY KEY (set_id, card_id, position),
    FOREIGN KEY (set_id, card_id) REFERENCES cards (set_id, id) ON DELETE CASCADE
);
CREATE INDEX card_artists_artist_idx ON card_artists (artist_id);

CREATE TABLE card_species (
    set_id   TEXT   NOT NULL,
    card_id  TEXT   NOT NULL,
    position INT    NOT NULL,
    species  INT    NOT NULL REFERENCES species (dex),
    forms    TEXT[] NOT NULL DEFAULT '{}',
    PRIMARY KEY (set_id, card_id, position),
    FOREIGN KEY (set_id, card_id) REFERENCES cards (set_id, id) ON DELETE CASCADE
);
CREATE INDEX card_species_species_idx ON card_species (species);

CREATE TABLE card_characters (
    set_id       TEXT NOT NULL,
    card_id      TEXT NOT NULL,
    position     INT  NOT NULL,
    character_id TEXT NOT NULL REFERENCES characters (id),
    role         TEXT NOT NULL,
    PRIMARY KEY (set_id, card_id, position),
    FOREIGN KEY (set_id, card_id) REFERENCES cards (set_id, id) ON DELETE CASCADE
);
CREATE INDEX card_characters_character_idx ON card_characters (character_id);

-- From the painting files: counterpart (same card in another catalog), reprint_of,
-- reprint, parallel. The other card may be outside the loaded catalogs.
CREATE TABLE card_links (
    set_id        TEXT   NOT NULL,
    card_id       TEXT   NOT NULL,
    kind          TEXT   NOT NULL CHECK (kind IN ('counterpart', 'reprint_of', 'reprint', 'parallel')),
    position      INT    NOT NULL,
    other_set_id  TEXT   NOT NULL,
    other_card_id TEXT   NOT NULL,
    other_catalog TEXT   NOT NULL,
    differs       TEXT[] NOT NULL DEFAULT '{}',
    print_count   INT,
    via           TEXT,
    PRIMARY KEY (set_id, card_id, kind, other_set_id, other_card_id),
    FOREIGN KEY (set_id, card_id) REFERENCES cards (set_id, id) ON DELETE CASCADE
);
CREATE INDEX card_links_other_idx ON card_links (other_set_id, other_card_id);

-- What a copy is: a finish, an edition, a stamp, an error… One card has one or more.
-- picture_of: the variant whose photo stands in, where it has none of its own.
CREATE TABLE variants (
    set_id      TEXT  NOT NULL,
    card_id     TEXT  NOT NULL,
    id          TEXT  NOT NULL,
    position    INT   NOT NULL,
    name        TEXT  NOT NULL,
    role        TEXT  NOT NULL,
    finish      TEXT,
    material    TEXT,
    edition     TEXT,
    stamp       TEXT,
    error_state TEXT,
    serial_code TEXT,
    image_key   TEXT,
    thumb_key   TEXT,
    picture_of  TEXT,
    raw         JSONB NOT NULL,
    PRIMARY KEY (set_id, card_id, id),
    FOREIGN KEY (set_id, card_id) REFERENCES cards (set_id, id) ON DELETE CASCADE
);
CREATE INDEX variants_finish_idx ON variants (finish);

CREATE TABLE variant_distributions (
    set_id          TEXT NOT NULL,
    card_id         TEXT NOT NULL,
    variant_id      TEXT NOT NULL,
    distribution_id TEXT NOT NULL REFERENCES distributions (id),
    position        INT  NOT NULL,
    as_kind         TEXT,
    region          TEXT,
    PRIMARY KEY (set_id, card_id, variant_id, distribution_id),
    FOREIGN KEY (set_id, card_id, variant_id) REFERENCES variants (set_id, card_id, id) ON DELETE CASCADE
);
CREATE INDEX variant_distributions_distribution_idx ON variant_distributions (distribution_id);

-- The variant's product on each marketplace (an id, no price).
CREATE TABLE variant_marketplaces (
    set_id       TEXT    NOT NULL,
    card_id      TEXT    NOT NULL,
    variant_id   TEXT    NOT NULL,
    marketplace  TEXT    NOT NULL CHECK (marketplace IN ('cardmarket', 'tcgplayer')),
    product      BIGINT  NOT NULL,
    subtype      TEXT,
    reverse_holo BOOLEAN NOT NULL DEFAULT false,
    PRIMARY KEY (set_id, card_id, variant_id, marketplace),
    FOREIGN KEY (set_id, card_id, variant_id) REFERENCES variants (set_id, card_id, id) ON DELETE CASCADE
);

-- The foil of a French card, from malie.io (see docs/FOIL.md of the iOS repository).
CREATE TABLE card_foils (
    set_id           TEXT NOT NULL,
    card_id          TEXT NOT NULL,
    look             TEXT NOT NULL CHECK (look IN ('holo', 'pillar', 'fullArt', 'ex', 'sir', 'reverse', 'gold')),
    front_key        TEXT,
    mask_key         TEXT,
    etch_key         TEXT,
    front_source_url TEXT,
    mask_source_url  TEXT,
    etch_source_url  TEXT,
    source_hash      TEXT NOT NULL,
    copied_hash      TEXT,
    PRIMARY KEY (set_id, card_id),
    FOREIGN KEY (set_id, card_id) REFERENCES cards (set_id, id) ON DELETE CASCADE,
    CONSTRAINT card_foils_has_images CHECK (
        (front_key IS NOT NULL AND mask_key IS NOT NULL) OR (front_source_url IS NOT NULL AND mask_source_url IS NOT NULL))
);

------------------------------------------------------------------------------
-- Accounts
------------------------------------------------------------------------------

CREATE TABLE users (
    id            UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    username      TEXT NOT NULL,
    password_hash TEXT NOT NULL,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX users_username_key ON users (lower(username));

CREATE TABLE sessions (
    id         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id    UUID NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX sessions_user_idx ON sessions (user_id);

CREATE TABLE refresh_tokens (
    token_hash BYTEA PRIMARY KEY,
    session_id UUID NOT NULL REFERENCES sessions (id) ON DELETE CASCADE,
    expires_at TIMESTAMPTZ NOT NULL,
    used_at    TIMESTAMPTZ
);
CREATE INDEX refresh_tokens_session_idx ON refresh_tokens (session_id);

CREATE TABLE access_tokens (
    token_hash BYTEA PRIMARY KEY,
    session_id UUID NOT NULL REFERENCES sessions (id) ON DELETE CASCADE,
    expires_at TIMESTAMPTZ NOT NULL
);
CREATE INDEX access_tokens_session_idx ON access_tokens (session_id);

------------------------------------------------------------------------------
-- Collection and lists
------------------------------------------------------------------------------

-- A copy is one variant of one card, in one condition and one language of the card's region.
CREATE TABLE collection_entries (
    id         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id    UUID        NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    set_id     TEXT        NOT NULL,
    card_id    TEXT        NOT NULL,
    variant_id TEXT        NOT NULL,
    condition  TEXT        NOT NULL CHECK (condition IN ('mint', 'nearMint', 'excellent', 'good', 'lightPlayed', 'played', 'poor')),
    language   TEXT        NOT NULL REFERENCES languages (code),
    quantity   INT         NOT NULL CHECK (quantity BETWEEN 1 AND 9999),
    added_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (user_id, set_id, card_id, variant_id, condition, language),
    FOREIGN KEY (set_id, card_id, variant_id) REFERENCES variants (set_id, card_id, id)
);
CREATE INDEX collection_entries_user_added_idx ON collection_entries (user_id, added_at DESC, id);
CREATE INDEX collection_entries_card_idx ON collection_entries (set_id, card_id);

CREATE TABLE idempotency_keys (
    user_id      UUID        NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    key          TEXT        NOT NULL CHECK (length(key) BETWEEN 1 AND 128),
    request_hash BYTEA       NOT NULL,
    created      BOOLEAN     NOT NULL,
    entry        JSONB       NOT NULL,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (user_id, key)
);

CREATE TABLE lists (
    id         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id    UUID        NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    kind       TEXT        NOT NULL CHECK (kind IN ('favorites', 'trade', 'wishlist', 'custom')),
    name       TEXT        NOT NULL CHECK (length(name) BETWEEN 1 AND 60),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX lists_default_kind_idx ON lists (user_id, kind) WHERE kind <> 'custom';
CREATE INDEX lists_user_idx ON lists (user_id, created_at);

-- A list names cards, not variants: "I want this card", whatever its finish.
CREATE TABLE list_cards (
    list_id  UUID        NOT NULL REFERENCES lists (id) ON DELETE CASCADE,
    set_id   TEXT        NOT NULL,
    card_id  TEXT        NOT NULL,
    position BIGINT      NOT NULL,
    quantity INT         NOT NULL DEFAULT 1 CHECK (quantity BETWEEN 1 AND 99),
    added_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (list_id, set_id, card_id),
    FOREIGN KEY (set_id, card_id) REFERENCES cards (set_id, id)
);
CREATE INDEX list_cards_order_idx ON list_cards (list_id, position);
CREATE INDEX list_cards_card_idx ON list_cards (set_id, card_id);

-- Every account starts with its three default lists.
CREATE FUNCTION create_default_lists() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    INSERT INTO lists (user_id, kind, name) VALUES
        (NEW.id, 'favorites', 'Favoris'),
        (NEW.id, 'trade', 'À échanger'),
        (NEW.id, 'wishlist', 'Liste de souhaits');
    RETURN NEW;
END $$;
CREATE TRIGGER users_default_lists AFTER INSERT ON users FOR EACH ROW EXECUTE FUNCTION create_default_lists();
