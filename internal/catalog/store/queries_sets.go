package store

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/neovenise/neocollects-api/internal/catalog"
)

// Regions lists the regions with their catalogs.
func (q *Queries) Regions(ctx context.Context) ([]catalog.RegionRow, error) {
	rows, err := q.db.Query(ctx, `
		SELECT r.code, k.id, k.language, k.short,
		       ARRAY(SELECT l.code FROM languages l WHERE l.region_code = r.code ORDER BY l.position, l.code)
		FROM regions r LEFT JOIN catalogs k ON k.region_code = r.code
		ORDER BY r.position, k.position`)
	if err != nil {
		return nil, wrap("list regions", err)
	}
	defer rows.Close()

	regions := []catalog.RegionRow{}
	for rows.Next() {
		var code string
		var id, language, short *string
		var languages []string
		if err := rows.Scan(&code, &id, &language, &short, &languages); err != nil {
			return nil, wrap("scan region", err)
		}
		if len(regions) == 0 || regions[len(regions)-1].Code != code {
			regions = append(regions, catalog.RegionRow{Code: code, Catalogs: []catalog.CatalogRow{}, Languages: languages})
		}
		if id != nil {
			r := &regions[len(regions)-1]
			r.Catalogs = append(r.Catalogs, catalog.CatalogRow{ID: *id, Region: code, Language: *language, Short: *short})
		}
	}
	return regions, wrap("list regions", rows.Err())
}

// Eras lists a region's eras, newest first. An era a backup catalog shares with the first one is listed once.
func (q *Queries) Eras(ctx context.Context, v catalog.View) ([]catalog.EraRow, error) {
	rows, err := q.db.Query(ctx, `
		SELECT e.id, e.catalog_id, e.name, e.english_name
		FROM eras e JOIN catalogs k ON k.id = e.catalog_id
		WHERE k.region_code = $1 AND ($2 = '' OR e.catalog_id = $2)
		  AND ($2 <> '' OR NOT EXISTS (
		      SELECT 1 FROM eras e2 JOIN catalogs k2 ON k2.id = e2.catalog_id
		      WHERE k2.region_code = k.region_code AND k2.position < k.position
		        AND split_part(e2.id, '/', 2) = split_part(e.id, '/', 2)))
		ORDER BY e.position DESC, k.position, e.id`, v.ListedRegion(), v.Catalog)
	if err != nil {
		return nil, wrap("list eras", err)
	}
	defer rows.Close()

	eras := []catalog.EraRow{}
	for rows.Next() {
		var e catalog.EraRow
		if err := rows.Scan(&e.ID, &e.Catalog, &e.Name, &e.EnglishName); err != nil {
			return nil, wrap("scan era", err)
		}
		eras = append(eras, e)
	}
	return eras, wrap("list eras", rows.Err())
}

// Sets lists a region's sets, newest first: by era, then by release, the backup catalog's sets among the others.
func (q *Queries) Sets(ctx context.Context, f catalog.SetFilter) ([]catalog.SetRow, error) {
	rows, err := q.db.Query(ctx, `
		SELECT `+setColumns+`
		FROM sets s `+setJoins+`
		WHERE k.region_code = $1 AND ($2 = '' OR s.catalog_id = $2) AND ($3 = '' OR e.id = $3)
		ORDER BY e.position DESC NULLS LAST, s.released DESC NULLS LAST, k.position, s.position DESC`,
		f.ListedRegion(), f.Catalog, f.EraID)
	if err != nil {
		return nil, wrap("list sets", err)
	}
	defer rows.Close()

	sets := []catalog.SetRow{}
	for rows.Next() {
		s, err := scanSet(rows)
		if err != nil {
			return nil, wrap("scan set", err)
		}
		sets = append(sets, s)
	}
	return sets, wrap("list sets", rows.Err())
}

// Set returns one set and its links, or ErrNotFound.
func (q *Queries) Set(ctx context.Context, id string) (catalog.SetDetailRow, error) {
	s, err := scanSet(q.db.QueryRow(ctx, `SELECT `+setColumns+` FROM sets s `+setJoins+` WHERE s.id = $1`, id))
	if errors.Is(err, pgx.ErrNoRows) {
		return catalog.SetDetailRow{}, catalog.ErrNotFound
	}
	if err != nil {
		return catalog.SetDetailRow{}, wrap("get set", err)
	}
	rows, err := q.db.Query(ctx, `
		SELECT l.other_set_id, l.other_catalog, l.relation, l.direction, l.same_card_count,
		       EXISTS (SELECT 1 FROM sets o WHERE o.id = l.other_set_id)
		FROM set_links l WHERE l.set_id = $1 ORDER BY l.position`, id)
	if err != nil {
		return catalog.SetDetailRow{}, wrap("set links", err)
	}
	defer rows.Close()

	d := catalog.SetDetailRow{SetRow: s, Links: []catalog.SetLinkRow{}}
	for rows.Next() {
		var l catalog.SetLinkRow
		if err := rows.Scan(&l.SetID, &l.Catalog, &l.Relation, &l.Direction, &l.SameCardCount, &l.Loaded); err != nil {
			return catalog.SetDetailRow{}, wrap("scan set link", err)
		}
		d.Links = append(d.Links, l)
	}
	return d, wrap("set links", rows.Err())
}

// SetCards returns a set's cards in printed order, or ErrNotFound.
func (q *Queries) SetCards(ctx context.Context, setID string) ([]catalog.CardRow, error) {
	var exists bool
	if err := q.db.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM sets WHERE id = $1)`, setID).Scan(&exists); err != nil {
		return nil, wrap("find set", err)
	}
	if !exists {
		return nil, catalog.ErrNotFound
	}
	rows, err := q.db.Query(ctx, `SELECT `+cardColumns+` FROM cards c WHERE c.set_id = $1 ORDER BY `+cardOrder, setID)
	if err != nil {
		return nil, wrap("list set cards", err)
	}
	return collectCards(rows)
}

// Vocabulary lists CardCorpus's words, in its order.
func (q *Queries) Vocabulary(ctx context.Context) ([]catalog.WordRow, error) {
	rows, err := q.db.Query(ctx, `SELECT kind, value, label, COALESCE(tier, ''), rank FROM vocabulary ORDER BY kind, position`)
	if err != nil {
		return nil, wrap("list vocabulary", err)
	}
	defer rows.Close()

	words := []catalog.WordRow{}
	for rows.Next() {
		var w catalog.WordRow
		if err := rows.Scan(&w.Kind, &w.Value, &w.Label, &w.Tier, &w.Rank); err != nil {
			return nil, wrap("scan word", err)
		}
		words = append(words, w)
	}
	return words, wrap("list vocabulary", rows.Err())
}
