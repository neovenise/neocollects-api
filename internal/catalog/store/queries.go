package store

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/neovenise/neocollects-api/internal/catalog"
)

type DBTX interface {
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

func wrap(what string, err error) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf("catalog: %s: %w", what, err)
}

type Queries struct {
	db DBTX
}

func NewQueries(db DBTX) *Queries {
	return &Queries{db: db}
}

// setColumns selects a set; setJoins gives its catalog and era.
const setColumns = `s.id, s.catalog_id, k.region_code, s.name, s.english_name, COALESCE(e.id, ''), COALESCE(e.name, ''),
	s.type, COALESCE(s.code, ''), COALESCE(s.printed_code, ''), s.printed_total, s.actual_total, s.card_count,
	COALESCE(s.released, ''), s.logo_key, s.symbol_key, s.back_key`

// A set of a backup catalog (English) takes the same era of the region's first catalog: Noir & Blanc, not Black & White.
const setJoins = `JOIN catalogs k ON k.id = s.catalog_id
	LEFT JOIN LATERAL (
		SELECT e2.id, e2.name, e2.position FROM eras e2 JOIN catalogs k2 ON k2.id = e2.catalog_id
		WHERE k2.region_code = k.region_code AND split_part(e2.id, '/', 2) = split_part(s.era_id, '/', 2)
		ORDER BY k2.position LIMIT 1) e ON true`

const cardColumns = `c.set_id, c.id, c.name, c.english_name, COALESCE(c.number_printed, ''), c.number_short,
	COALESCE(c.rarity, ''), COALESCE(c.card_type, ''), c.image_key, c.thumb_key`

// Cards are listed in set order, then printed order.
const cardOrder = `c.position`

func scanSet(row pgx.Row) (catalog.SetRow, error) {
	var s catalog.SetRow
	err := row.Scan(&s.ID, &s.Catalog, &s.Region, &s.Name, &s.EnglishName, &s.EraID, &s.EraName, &s.Type, &s.Code,
		&s.PrintedCode, &s.PrintedTotal, &s.ActualTotal, &s.CardCount, &s.Released, &s.LogoKey, &s.SymbolKey, &s.BackKey)
	return s, err
}

func cardFields(c *catalog.CardRow) []any {
	return []any{&c.SetID, &c.ID, &c.Name, &c.EnglishName, &c.NumberPrinted, &c.NumberShort, &c.Rarity, &c.CardType, &c.ImageKey, &c.ThumbKey}
}

func collectCards(rows pgx.Rows) ([]catalog.CardRow, error) {
	defer rows.Close()
	cards := []catalog.CardRow{}
	for rows.Next() {
		var c catalog.CardRow
		if err := rows.Scan(cardFields(&c)...); err != nil {
			return nil, wrap("scan card", err)
		}
		cards = append(cards, c)
	}
	return cards, wrap("list cards", rows.Err())
}
