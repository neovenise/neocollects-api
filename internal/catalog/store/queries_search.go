package store

import (
	"context"
	"strconv"
	"strings"

	"github.com/neovenise/neocollects-api/internal/catalog"
)

// SearchCards finds the cards matching every filter, newest set first.
func (q *Queries) SearchCards(ctx context.Context, f catalog.CardFilter) (cards []catalog.CardRow, hasMore bool, err error) {
	var conds []string
	var args []any
	// add binds one argument; every ? of the condition is that argument.
	add := func(cond string, arg any) {
		args = append(args, arg)
		conds = append(conds, strings.ReplaceAll(cond, "?", "$"+strconv.Itoa(len(args))))
	}

	// Cards named by key or set are found whatever their region.
	if len(f.Keys) == 0 && len(f.SetIDs) == 0 {
		add("k.region_code = ?", f.ListedRegion())
	}
	if f.Catalog != "" {
		add("s.catalog_id = ?", f.Catalog)
	}
	if len(f.Keys) > 0 {
		sets, ids := make([]string, len(f.Keys)), make([]string, len(f.Keys))
		for i, k := range f.Keys {
			sets[i], ids[i] = k.SetID, k.ID
		}
		args = append(args, sets, ids)
		conds = append(conds, "(c.set_id, c.id) IN (SELECT * FROM unnest($"+strconv.Itoa(len(args)-1)+"::text[], $"+strconv.Itoa(len(args))+"::text[]))")
	}
	if len(f.SetIDs) > 0 {
		add("c.set_id = ANY(?)", f.SetIDs)
	}
	if f.Number != nil {
		add("c.number_value = ?", *f.Number)
	}
	if f.SetSize != nil {
		add("s.printed_total = ?", *f.SetSize)
	}
	if f.PrintedCode != "" {
		add("(upper(s.printed_code) = upper(?) OR upper(s.code) = upper(?))", f.PrintedCode)
	}
	if f.Name != "" {
		name := catalog.SearchName(f.Name)
		if name == "" {
			return []catalog.CardRow{}, false, nil
		}
		// A word of the name, or of its English one, starts with it.
		add(`(c.name_search LIKE ? ESCAPE '\' OR c.name_search LIKE '% ' || ? ESCAPE '\')`, escapeLike(name)+"%")
	}
	if f.ExactName != "" {
		name := catalog.SearchName(f.ExactName)
		if name == "" {
			return []catalog.CardRow{}, false, nil
		}
		add("(lower(c.name) = lower(?) OR lower(c.english_name) = lower(?))", f.ExactName)
	}

	relevance := ""
	if f.Query != "" {
		part := catalog.SearchName(f.Query)
		if part == "" {
			return []catalog.CardRow{}, false, nil
		}
		add(`c.name_search LIKE ? ESCAPE '\'`, "%"+escapeLike(part)+"%")
		args = append(args, escapeLike(part)+"%")
		relevance = `(c.name_search LIKE $` + strconv.Itoa(len(args)) + ` ESCAPE '\') DESC, `
	}
	if len(f.Rarities) > 0 {
		add("c.rarity = ANY(?)", f.Rarities)
	}
	if len(f.CardTypes) > 0 {
		add("c.card_type = ANY(?)", f.CardTypes)
	}
	if len(f.Types) > 0 {
		add("c.types && ?::text[]", f.Types)
	}
	if len(f.Stages) > 0 {
		add("c.stage = ANY(?)", f.Stages)
	}
	if len(f.Subtypes) > 0 {
		add("c.subtype = ANY(?)", f.Subtypes)
	}
	if f.Artist != "" {
		add("EXISTS (SELECT 1 FROM card_artists a WHERE a.set_id = c.set_id AND a.card_id = c.id AND (a.artist_id = ? OR lower(a.name) = lower(?)))", f.Artist)
	}
	if f.Species != nil {
		add("EXISTS (SELECT 1 FROM card_species p WHERE p.set_id = c.set_id AND p.card_id = c.id AND p.species = ?)", *f.Species)
	}

	// Newest first, the backup catalog's cards among the others.
	order := relevance + "c.released_sort DESC NULLS LAST, k.position, s.position DESC, " + cardOrder
	// A browsing list shows the cards with a picture first.
	if len(f.Keys) == 0 && f.Number == nil && f.Name == "" && f.ExactName == "" {
		order = "c.image_key IS NULL, " + order
	}
	where := "true"
	if len(conds) > 0 {
		where = strings.Join(conds, " AND ")
	}
	args = append(args, f.Limit+1, f.Offset)
	query := `SELECT ` + cardColumns + `
		FROM cards c JOIN sets s ON s.id = c.set_id JOIN catalogs k ON k.id = s.catalog_id
		WHERE ` + where + `
		ORDER BY ` + order + `
		LIMIT $` + strconv.Itoa(len(args)-1) + ` OFFSET $` + strconv.Itoa(len(args))

	rows, err := q.db.Query(ctx, query, args...)
	if err != nil {
		return nil, false, wrap("search cards", err)
	}
	cards, err = collectCards(rows)
	if err != nil {
		return nil, false, err
	}
	if len(cards) > f.Limit {
		return cards[:f.Limit], true, nil
	}
	return cards, false, nil
}

func escapeLike(s string) string {
	return strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(s)
}
