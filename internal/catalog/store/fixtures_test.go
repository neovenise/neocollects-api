package store

import (
	"context"
	"strconv"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/neovenise/neocollects-api/internal/catalog"
)

// The catalog is written by neocollects-importer: these rows stand in for its import, for the read queries only.
type fixtures struct{ tx pgx.Tx }

func newFixtures(tx pgx.Tx) *fixtures { return &fixtures{tx: tx} }

type fxBlock struct {
	ID, Name string
	Position int
	Digital  bool
}

type fxSet struct {
	ID, Code, Name, BlockID   string
	OfficialCount, TotalCount int
	ReleaseDate               *time.Time
}

type fxCard struct {
	ID, SetID, LocalID, Name, Rarity   string
	Category                           string
	Types                              []string
	HP                                 *int
	Stage, TrainerType, RegulationMark string
}

type fxPrice struct {
	CardID    string
	Cents     int
	Currency  string
	UpdatedAt time.Time
	ProductID *int
}

// UpsertBlock inserts a block.
func (f *fixtures) UpsertBlock(ctx context.Context, b fxBlock) error {
	_, err := f.tx.Exec(ctx, `
		INSERT INTO blocks (id, name, position, is_digital) VALUES ($1, $2, $3, $4)
		ON CONFLICT (id) DO UPDATE SET name = EXCLUDED.name, position = EXCLUDED.position, is_digital = EXCLUDED.is_digital`,
		b.ID, b.Name, b.Position, b.Digital)
	return err
}

// UpsertSet inserts a set.
func (f *fixtures) UpsertSet(ctx context.Context, s fxSet) error {
	_, err := f.tx.Exec(ctx, `
		INSERT INTO sets (id, code, name, block_id, official_count, total_count, release_date)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		ON CONFLICT (id) DO UPDATE SET code = EXCLUDED.code, name = EXCLUDED.name, block_id = EXCLUDED.block_id,
			official_count = EXCLUDED.official_count, total_count = EXCLUDED.total_count, release_date = EXCLUDED.release_date`,
		s.ID, s.Code, s.Name, s.BlockID, s.OfficialCount, s.TotalCount, s.ReleaseDate)
	return err
}

// UpsertCard inserts a card, or replaces its name, rarity and attributes.
func (f *fixtures) UpsertCard(ctx context.Context, c fxCard) error {
	var number *int
	if n, err := strconv.Atoi(c.LocalID); err == nil {
		number = &n
	}
	types := c.Types
	if types == nil {
		types = []string{}
	}
	_, err := f.tx.Exec(ctx, `
		INSERT INTO cards (id, set_id, local_id, local_number, name, name_search, rarity,
		                   category, types, hp, stage, trainer_type, regulation_mark)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13)
		ON CONFLICT (id) DO UPDATE SET name = EXCLUDED.name, name_search = EXCLUDED.name_search, rarity = EXCLUDED.rarity,
			category = EXCLUDED.category, types = EXCLUDED.types, hp = EXCLUDED.hp, stage = EXCLUDED.stage,
			trainer_type = EXCLUDED.trainer_type, regulation_mark = EXCLUDED.regulation_mark`,
		c.ID, c.SetID, c.LocalID, number, c.Name, catalog.SearchName(c.Name), c.Rarity,
		c.Category, types, c.HP, c.Stage, c.TrainerType, c.RegulationMark)
	return err
}

// UpsertPrice stores a card's price and its history point of that day.
func (f *fixtures) UpsertPrice(ctx context.Context, p fxPrice) error {
	if _, err := f.tx.Exec(ctx, `
		INSERT INTO card_prices (card_id, cents, currency, updated_at, product_id) VALUES ($1, $2, $3, $4, $5)
		ON CONFLICT (card_id) DO UPDATE SET cents = EXCLUDED.cents, currency = EXCLUDED.currency,
			updated_at = EXCLUDED.updated_at, product_id = EXCLUDED.product_id`,
		p.CardID, p.Cents, p.Currency, p.UpdatedAt, p.ProductID); err != nil {
		return err
	}
	_, err := f.tx.Exec(ctx, `
		INSERT INTO card_price_history (card_id, day, cents) VALUES ($1, $2::date, $3)
		ON CONFLICT (card_id, day) DO UPDATE SET cents = EXCLUDED.cents`,
		p.CardID, p.UpdatedAt.UTC().Format(time.DateOnly), p.Cents)
	return err
}

func price(cardID string, cents int, day string) fxPrice {
	t, _ := time.Parse(time.DateOnly, day)
	return fxPrice{CardID: cardID, Cents: cents, Currency: "EUR", UpdatedAt: t.Add(22 * time.Hour)}
}

// setImageKeys records the pictures that neocollects-importer copied for a card.
func setImageKeys(t *testing.T, tx pgx.Tx, cardID, imageKey, thumbKey, hash string) {
	t.Helper()
	if _, err := tx.Exec(context.Background(), `UPDATE cards SET image_key = $2, thumb_key = $3, image_source_hash = $4 WHERE id = $1`, cardID, imageKey, thumbKey, hash); err != nil {
		t.Fatal(err)
	}
}
