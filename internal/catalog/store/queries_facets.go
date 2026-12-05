package store

import (
	"context"

	"github.com/neovenise/neocollects-api/internal/catalog"
)

// Facets counts a region's cards per filter value, most common first.
func (q *Queries) Facets(ctx context.Context, v catalog.View) (catalog.Facets, error) {
	var f catalog.Facets
	for _, spec := range []struct {
		into *[]catalog.FacetValue
		expr string
	}{
		{&f.Rarities, "c.rarity"},
		{&f.CardTypes, "c.card_type"},
		{&f.Types, "unnest(c.types)"},
		{&f.Stages, "c.stage"},
		{&f.Subtypes, "c.subtype"},
	} {
		rows, err := q.db.Query(ctx, `
			SELECT v, count(*) FROM (
				SELECT `+spec.expr+` AS v FROM cards c JOIN sets s ON s.id = c.set_id JOIN catalogs k ON k.id = s.catalog_id
				WHERE k.region_code = $1 AND ($2 = '' OR s.catalog_id = $2)) t
			WHERE v <> ''
			GROUP BY v ORDER BY count(*) DESC, v`, v.ListedRegion(), v.Catalog)
		if err != nil {
			return catalog.Facets{}, wrap("facets", err)
		}
		values := []catalog.FacetValue{}
		for rows.Next() {
			var value catalog.FacetValue
			if err := rows.Scan(&value.Value, &value.Count); err != nil {
				rows.Close()
				return catalog.Facets{}, wrap("scan facet", err)
			}
			values = append(values, value)
		}
		rows.Close()
		if err := rows.Err(); err != nil {
			return catalog.Facets{}, wrap("facets", err)
		}
		*spec.into = values
	}
	return f, nil
}
