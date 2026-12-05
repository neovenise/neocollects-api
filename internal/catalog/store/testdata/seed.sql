-- A small catalog written like neocollects-importer's archive: two regions, three catalogs.
INSERT INTO catalogs (id, region_code, language, short, position) VALUES
  ('french', 'intl', 'fr', 'FR', 1), ('english', 'intl', 'en', 'EN', 2), ('japanese', 'asia', 'ja', 'JP', 3);
-- Codes the collection tests do not use: concurrent seeds would wait on each other.
INSERT INTO languages (code, region_code, catalog_id, label, position) VALUES
  ('it', 'intl', 'italian', 'Italian', 12), ('de', 'intl', 'german', 'German', 11), ('ko', 'asia', 'korean', 'Korean', 13);
INSERT INTO vocabulary (kind, value, label, position, tier, rank, raw) VALUES
  ('rarity', 'Common', 'Common', 1, 'common', 1, '{}'), ('rarity', 'Special Illustration Rare', 'Special Illustration Rare', 2, 'secret', 40, '{}');
INSERT INTO eras (id, catalog_id, name, english_name, position) VALUES
  ('french/black-white', 'french', 'Noir & Blanc', 'Black & White', 1300),
  ('english/black-white', 'english', 'Black & White', 'Black & White', 1300),
  ('french/sword-shield', 'french', 'Épée et Bouclier', 'Sword & Shield', 1600),
  ('french/scarlet-violet', 'french', 'Écarlate et Violet', 'Scarlet & Violet', 1700),
  ('japanese/scarlet-violet', 'japanese', 'スカーレット＆バイオレット', 'Scarlet & Violet', 1400);
INSERT INTO sets (id, catalog_id, position, name, english_name, era_id, type, language, printed_total, actual_total,
                  card_count, released, code, printed_code, printed_code_known, logo_key, raw) VALUES
  ('french/shining-fates', 'french', 110, 'Destinées Radieuses', 'Shining Fates', 'french/sword-shield', 'special_expansion', 'fr', 72, 195, 1, '2021-02-19', 'SHF', NULL, true, NULL, '{}'),
  ('french/surging-sparks', 'french', 137, 'Étincelles Déferlantes', 'Surging Sparks', 'french/scarlet-violet', 'expansion', 'fr', 191, 252, 2, '2024-11-08', 'SSP', 'SSP FR', true, 'logos/ssp.avif', '{}'),
  ('english/legendary-treasures', 'english', 148, 'Legendary Treasures', 'Legendary Treasures', 'english/black-white', 'expansion', 'en', 113, 140, 1, '2013-11', 'LTR', NULL, false, NULL, '{}'),
  ('japanese/super-electric-breaker', 'japanese', 419, '超電ブレイカー', 'Super Electric Breaker', 'japanese/scarlet-violet', 'expansion', 'ja', 106, 138, 1, '2024-10-18', 'SV8', 'SV8', true, NULL, '{}');
INSERT INTO set_links (set_id, position, other_set_id, other_catalog, relation, direction, same_card_count) VALUES
  ('french/surging-sparks', 1, 'english/surging-sparks', 'english', 'equivalent', 'both', 252),
  ('french/surging-sparks', 2, 'japanese/super-electric-breaker', 'japanese', 'merged_into', 'to', 138);
INSERT INTO cards (set_id, id, position, name, english_name, name_search, number_printed, number_short, number_value, rarity,
                   card_type, language, released_sort, default_variant, image_key, thumb_key, hp, types, stage, text, raw) VALUES
  ('french/surging-sparks', '001', 1, 'Noeunoeuf', 'Exeggcute', 'noeunoeuf exeggcute', '001/191', '001', 1, 'Common',
   'pokemon', 'fr', '2024-11-08', 'non-holo', 'cards/ssp001.webp', 'cards/ssp001.thumb.webp', 30, '{Grass}', 'Basic', '{"attacks": [{"name": "Rouler"}]}', '{}'),
  ('french/surging-sparks', '238', 2, 'Pikachu ex', 'Pikachu ex', 'pikachu ex', '238/191', '238', 238, 'Special Illustration Rare',
   'pokemon', 'fr', '2024-11-08', 'holo', NULL, NULL, 200, '{Lightning}', 'Basic', NULL, '{}'),
  ('french/shining-fates', '001', 1, 'Yanma', 'Yanma', 'yanma', '001/072', '001', 1, 'Common',
   'pokemon', 'fr', '2021-02-19', 'non-holo', 'cards/shf001.avif', NULL, 60, '{Grass}', 'Basic', NULL, '{}'),
  ('english/legendary-treasures', '1', 1, 'Tangela', 'Tangela', 'tangela', '1/113', '1', 1, 'Common',
   'pokemon', 'en', '2013-11', 'non-holo', NULL, NULL, 90, '{Grass}', 'Basic', NULL, '{}'),
  ('japanese/super-electric-breaker', '001', 1, 'タマタマ', 'Exeggcute', 'タマタマ exeggcute', '001/106', '001', 1, 'Common',
   'pokemon', 'ja', '2024-10-18', 'non-holo', 'cards/sv8001.avif', NULL, 30, '{Grass}', 'Basic', NULL, '{}');
INSERT INTO variants (set_id, card_id, id, position, name, role, finish, image_key, thumb_key, raw) VALUES
  ('french/surging-sparks', '001', 'non-holo', 1, 'Standard', 'standard', 'non_holo', NULL, NULL, '{}'),
  ('french/surging-sparks', '001', 'reverse-holo', 2, 'Reverse holo', 'parallel', 'reverse_holo', 'cards/rev.avif', 'cards/rev.thumb.avif', '{}'),
  ('french/surging-sparks', '238', 'holo', 1, 'Holo', 'standard', 'holo', NULL, NULL, '{}');
INSERT INTO artists (id, name, credits, card_count) VALUES ('tetsu-kayama', 'Tetsu Kayama', '{}', 2);
INSERT INTO card_artists (set_id, card_id, position, artist_id, name) VALUES
  ('french/surging-sparks', '001', 1, 'tetsu-kayama', 'Tetsu Kayama'),
  ('japanese/super-electric-breaker', '001', 1, 'tetsu-kayama', 'Tetsu Kayama');
INSERT INTO pokemon_families (id, raw) VALUES ('exeggcute', '{}');
INSERT INTO species (dex, name, names, generation, family_id, card_count, raw) VALUES
  (102, 'Exeggcute', '{"fr": "Noeunoeuf", "ja": "タマタマ"}', 1, 'exeggcute', 2, '{}');
INSERT INTO card_species (set_id, card_id, position, species, forms) VALUES
  ('french/surging-sparks', '001', 1, 102, '{}'), ('japanese/super-electric-breaker', '001', 1, 102, '{}');
INSERT INTO card_links (set_id, card_id, kind, position, other_set_id, other_card_id, other_catalog, differs) VALUES
  ('french/surging-sparks', '001', 'counterpart', 1, 'german/surging-sparks', '001', 'german', '{}'),
  ('french/surging-sparks', '001', 'counterpart', 2, 'japanese/super-electric-breaker', '001', 'japanese', '{rarity}'),
  ('french/surging-sparks', '001', 'reprint', 1, 'french/shining-fates', '001', 'french', '{}');
INSERT INTO card_foils (set_id, card_id, look, front_key, mask_key, source_hash) VALUES
  ('french/surging-sparks', '238', 'sir', 'foils/front.webp', 'foils/mask.webp', 'h');
