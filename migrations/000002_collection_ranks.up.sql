-- The order a user gave to some cards of their collection, best first.
-- A preference, not something owned: it goes away with its card or its account.
CREATE TABLE collection_ranks (
    user_id  UUID NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    set_id   TEXT NOT NULL,
    card_id  TEXT NOT NULL,
    position INT  NOT NULL,
    PRIMARY KEY (user_id, set_id, card_id),
    FOREIGN KEY (set_id, card_id) REFERENCES cards (set_id, id) ON DELETE CASCADE
);
CREATE INDEX collection_ranks_card_idx ON collection_ranks (set_id, card_id);
