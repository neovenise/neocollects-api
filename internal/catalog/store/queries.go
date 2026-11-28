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

// setColumns selects a set, named in the language of the given parameter.
func setColumns(language string) string {
	return `s.id, s.code, ` + setName(language) + `, s.block_id, b.name, s.official_count, s.total_count, s.release_date,
	s.logo_key, s.symbol_key, s.region_code,
	ARRAY(SELECT language_code FROM set_languages WHERE set_id = s.id ORDER BY language_code)`
}

// cardColumns selects a card, named in the language of the given parameter.
func cardColumns(language string) string {
	return `c.id, c.set_id, c.local_id, ` + cardName(language) + `, c.rarity, c.image_key, c.thumb_key`
}

// An unknown or empty language falls back to the reference name.
func setName(language string) string {
	return `COALESCE((SELECT sl.name FROM set_languages sl WHERE sl.set_id = s.id AND sl.language_code = ` + language + `), s.name)`
}

func cardName(language string) string {
	return `COALESCE((SELECT cl.name FROM card_languages cl WHERE cl.card_id = c.id AND cl.language_code = ` + language + `), c.name)`
}

func scanSet(row pgx.Row) (catalog.SetRow, error) {
	var s catalog.SetRow
	err := row.Scan(&s.ID, &s.Code, &s.Name, &s.BlockID, &s.BlockName, &s.OfficialCount, &s.TotalCount,
		&s.ReleaseDate, &s.LogoKey, &s.SymbolKey, &s.Region, &s.Languages)
	return s, err
}

func scanCard(row pgx.Row) (catalog.CardRow, error) {
	var c catalog.CardRow
	err := row.Scan(&c.ID, &c.SetID, &c.LocalID, &c.Name, &c.Rarity, &c.ImageKey, &c.ThumbKey)
	return c, err
}
