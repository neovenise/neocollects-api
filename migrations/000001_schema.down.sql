DROP TRIGGER IF EXISTS users_default_lists ON users;
DROP FUNCTION IF EXISTS create_default_lists();
DROP TABLE IF EXISTS list_cards, lists, idempotency_keys, collection_entries;
DROP TABLE IF EXISTS access_tokens, refresh_tokens, sessions, users;
DROP TABLE IF EXISTS card_foils, variant_marketplaces, variant_distributions,
    variants, card_links, card_characters, card_species, card_artists, cards;
DROP TABLE IF EXISTS curated_collections, plays, paintings, species_forms, species, pokemon_families, characters, artists;
DROP TABLE IF EXISTS set_distributions, set_links, sets, distributions, distribution_series, lines, eras;
DROP TABLE IF EXISTS vocabulary, languages, catalogs, regions;
