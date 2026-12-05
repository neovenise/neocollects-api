package store

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/neovenise/neocollects-api/internal/catalog"
)

// Card returns one card with its set, variants, text, people and links.
func (q *Queries) Card(ctx context.Context, key catalog.CardKey) (catalog.CardDetailRow, error) {
	var d catalog.CardDetailRow
	fields := append(cardFields(&d.CardRow),
		&d.Set.ID, &d.Set.Catalog, &d.Set.Region, &d.Set.Name, &d.Set.EnglishName, &d.Set.EraID, &d.Set.EraName, &d.Set.Type,
		&d.Set.Code, &d.Set.PrintedCode, &d.Set.PrintedTotal, &d.Set.ActualTotal, &d.Set.CardCount, &d.Set.Released,
		&d.Set.LogoKey, &d.Set.SymbolKey, &d.Set.BackKey,
		&d.Subtitle, &d.EnglishSubtitle, &d.Language, &d.Released, &d.Credit, &d.DefaultVariant,
		&d.HP, &d.Types, &d.Stage, &d.Subtype, &d.EvolvesFrom, &d.Text)
	err := q.db.QueryRow(ctx, `
		SELECT `+cardColumns+`, `+setColumns+`,
		       COALESCE(c.subtitle, ''), COALESCE(c.english_subtitle, ''), c.language, COALESCE(c.released, ''),
		       COALESCE(c.credit, ''), c.default_variant, c.hp, c.types, COALESCE(c.stage, ''), COALESCE(c.subtype, ''),
		       COALESCE(c.evolves_from, ''), c.text
		FROM cards c JOIN sets s ON s.id = c.set_id `+setJoins+`
		WHERE c.set_id = $1 AND c.id = $2`, key.SetID, key.ID).Scan(fields...)
	if errors.Is(err, pgx.ErrNoRows) {
		return catalog.CardDetailRow{}, catalog.ErrNotFound
	}
	if err != nil {
		return catalog.CardDetailRow{}, wrap("get card", err)
	}
	// The parts of the page, one query each.
	for _, part := range []func(context.Context, *catalog.CardDetailRow) error{q.artists, q.species, q.variants, q.links, q.foil} {
		if err := part(ctx, &d); err != nil {
			return catalog.CardDetailRow{}, err
		}
	}
	return d, nil
}

func (q *Queries) artists(ctx context.Context, d *catalog.CardDetailRow) error {
	rows, err := q.db.Query(ctx, `SELECT artist_id, name FROM card_artists WHERE set_id = $1 AND card_id = $2 ORDER BY position`, d.SetID, d.ID)
	if err != nil {
		return wrap("card artists", err)
	}
	d.Artists, err = pgx.CollectRows(rows, func(r pgx.CollectableRow) (catalog.ArtistRow, error) {
		var a catalog.ArtistRow
		return a, r.Scan(&a.ID, &a.Name)
	})
	return wrap("card artists", err)
}

// species names each Pokémon in the card's language, else in English.
func (q *Queries) species(ctx context.Context, d *catalog.CardDetailRow) error {
	rows, err := q.db.Query(ctx, `
		SELECT cs.species, COALESCE(sp.names ->> $3, sp.name), cs.forms
		FROM card_species cs JOIN species sp ON sp.dex = cs.species
		WHERE cs.set_id = $1 AND cs.card_id = $2 ORDER BY cs.position`, d.SetID, d.ID, d.Language)
	if err != nil {
		return wrap("card species", err)
	}
	d.Species, err = pgx.CollectRows(rows, func(r pgx.CollectableRow) (catalog.SpeciesRow, error) {
		var s catalog.SpeciesRow
		return s, r.Scan(&s.Dex, &s.Name, &s.Forms)
	})
	return wrap("card species", err)
}

// variants takes the card's picture when a variant has none of its own.
func (q *Queries) variants(ctx context.Context, d *catalog.CardDetailRow) error {
	rows, err := q.db.Query(ctx, `
		SELECT v.id, v.name, v.role, COALESCE(v.finish, ''), COALESCE(v.material, ''), COALESCE(v.edition, ''),
		       COALESCE(v.stamp, ''), COALESCE(v.error_state, ''), COALESCE(v.serial_code, ''),
		       COALESCE(v.image_key, c.image_key), COALESCE(v.thumb_key, c.thumb_key)
		FROM variants v JOIN cards c ON c.set_id = v.set_id AND c.id = v.card_id
		WHERE v.set_id = $1 AND v.card_id = $2 ORDER BY v.position`, d.SetID, d.ID)
	if err != nil {
		return wrap("card variants", err)
	}
	d.Variants, err = pgx.CollectRows(rows, func(r pgx.CollectableRow) (catalog.VariantRow, error) {
		var v catalog.VariantRow
		return v, r.Scan(&v.ID, &v.Name, &v.Role, &v.Finish, &v.Material, &v.Edition, &v.Stamp, &v.ErrorState, &v.SerialCode, &v.ImageKey, &v.ThumbKey)
	})
	return wrap("card variants", err)
}

// links lists the other prints, with the card when it is in this catalog.
func (q *Queries) links(ctx context.Context, d *catalog.CardDetailRow) error {
	rows, err := q.db.Query(ctx, `
		SELECT l.kind, l.other_set_id, l.other_card_id, l.other_catalog, l.differs, o.set_id IS NOT NULL,
		       COALESCE(o.set_id, ''), COALESCE(o.id, ''), COALESCE(o.name, ''), COALESCE(o.english_name, ''),
		       COALESCE(o.number_printed, ''), COALESCE(o.number_short, ''), COALESCE(o.rarity, ''), COALESCE(o.card_type, ''),
		       o.image_key, o.thumb_key
		FROM card_links l LEFT JOIN cards o ON o.set_id = l.other_set_id AND o.id = l.other_card_id
		WHERE l.set_id = $1 AND l.card_id = $2
		ORDER BY array_position(ARRAY['counterpart', 'reprint_of', 'reprint', 'parallel'], l.kind), l.position`, d.SetID, d.ID)
	if err != nil {
		return wrap("card links", err)
	}
	d.Links, err = pgx.CollectRows(rows, func(r pgx.CollectableRow) (catalog.CardLinkRow, error) {
		var l catalog.CardLinkRow
		var loaded bool
		var o catalog.CardRow
		if err := r.Scan(append([]any{&l.Kind, &l.SetID, &l.CardID, &l.Catalog, &l.Differs, &loaded}, cardFields(&o)...)...); err != nil {
			return l, err
		}
		if loaded {
			l.Card = &o
		}
		return l, nil
	})
	return wrap("card links", err)
}

func (q *Queries) foil(ctx context.Context, d *catalog.CardDetailRow) error {
	var f catalog.FoilRow
	err := q.db.QueryRow(ctx, `SELECT look, front_key, mask_key, etch_key FROM card_foils WHERE set_id = $1 AND card_id = $2`,
		d.SetID, d.ID).Scan(&f.Look, &f.FrontKey, &f.MaskKey, &f.EtchKey)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil
	}
	if err != nil {
		return wrap("card foil", err)
	}
	d.Foil = &f
	return nil
}
