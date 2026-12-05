package store

import (
	"context"

	"github.com/neovenise/neocollects-api/internal/catalog"
)

// Snapshot returns a region's sets and cards, for offline search and the scanner.
func (q *Queries) Snapshot(ctx context.Context, v catalog.View) ([]catalog.SnapshotSet, []catalog.SnapshotCard, error) {
	setRows, err := q.db.Query(ctx, `
		SELECT s.id, s.catalog_id, COALESCE(s.code, ''), COALESCE(s.printed_code, ''), s.name, COALESCE(e.name, ''),
		       s.printed_total, s.card_count
		FROM sets s `+setJoins+`
		WHERE k.region_code = $1 AND ($2 = '' OR s.catalog_id = $2)
		ORDER BY e.position DESC NULLS LAST, s.released DESC NULLS LAST, k.position, s.position DESC`, v.ListedRegion(), v.Catalog)
	if err != nil {
		return nil, nil, wrap("snapshot sets", err)
	}
	defer setRows.Close()
	sets := []catalog.SnapshotSet{}
	for setRows.Next() {
		var s catalog.SnapshotSet
		if err := setRows.Scan(&s.ID, &s.Catalog, &s.Code, &s.PrintedCode, &s.Name, &s.EraName, &s.PrintedTotal, &s.CardCount); err != nil {
			return nil, nil, wrap("scan snapshot set", err)
		}
		sets = append(sets, s)
	}
	if err := setRows.Err(); err != nil {
		return nil, nil, wrap("snapshot sets", err)
	}

	cardRows, err := q.db.Query(ctx, `
		SELECT c.set_id, c.id, c.number_short, c.name, CASE WHEN c.english_name <> c.name THEN c.english_name ELSE '' END,
		       COALESCE(c.rarity, '')
		FROM cards c JOIN sets s ON s.id = c.set_id JOIN catalogs k ON k.id = s.catalog_id
		WHERE k.region_code = $1 AND ($2 = '' OR s.catalog_id = $2)
		ORDER BY c.set_id, c.position`, v.ListedRegion(), v.Catalog)
	if err != nil {
		return nil, nil, wrap("snapshot cards", err)
	}
	defer cardRows.Close()
	cards := []catalog.SnapshotCard{}
	for cardRows.Next() {
		var c catalog.SnapshotCard
		if err := cardRows.Scan(&c.SetID, &c.ID, &c.Number, &c.Name, &c.EnglishName, &c.Rarity); err != nil {
			return nil, nil, wrap("scan snapshot card", err)
		}
		cards = append(cards, c)
	}
	return sets, cards, wrap("snapshot cards", cardRows.Err())
}
