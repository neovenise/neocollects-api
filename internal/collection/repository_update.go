package collection

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
)

// Update applies a patch to one of the user's entries.
func (r *Repository) Update(ctx context.Context, userID, entryID string, p Patch) (Entry, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return Entry{}, wrap("begin", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	current, err := scanEntry(tx.QueryRow(ctx,
		`SELECT `+entryColumns+` FROM collection_entries e WHERE e.id = $1 AND e.user_id = $2 FOR UPDATE`, entryID, userID))
	if errors.Is(err, pgx.ErrNoRows) {
		return Entry{}, ErrEntryNotFound
	}
	if err != nil {
		return Entry{}, wrap("read entry", err)
	}

	variant, condition, language, quantity := current.VariantID, current.Condition, current.Language, current.Quantity
	if p.Condition != nil {
		condition = *p.Condition
	}
	if p.Quantity != nil {
		quantity = *p.Quantity
	}
	// A new variant or language is checked against the entry's card.
	if p.VariantID != nil || p.Language != nil {
		wantVariant, wantLanguage := variant, language
		if p.VariantID != nil {
			wantVariant = *p.VariantID
		}
		if p.Language != nil {
			wantLanguage = *p.Language
		}
		if variant, language, err = resolve(ctx, tx, current.SetID, current.CardID, wantVariant, wantLanguage); err != nil {
			return Entry{}, err
		}
	}

	var result Entry
	if variant == current.VariantID && condition == current.Condition && language == current.Language {
		result, err = scanEntry(tx.QueryRow(ctx, `
			UPDATE collection_entries e SET quantity = $3 WHERE e.id = $1 AND e.user_id = $2 RETURNING `+entryColumns,
			entryID, userID, quantity))
		if err != nil {
			return Entry{}, wrap("update entry", err)
		}
	} else {
		var targetID string
		var targetQuantity int
		err := tx.QueryRow(ctx, `
			SELECT id::text, quantity FROM collection_entries
			WHERE user_id = $1 AND set_id = $2 AND card_id = $3 AND variant_id = $4 AND condition = $5 AND language = $6
			FOR UPDATE`,
			userID, current.SetID, current.CardID, variant, condition, language).Scan(&targetID, &targetQuantity)
		switch {
		case errors.Is(err, pgx.ErrNoRows):
			result, err = scanEntry(tx.QueryRow(ctx, `
				UPDATE collection_entries e SET variant_id = $3, condition = $4, language = $5, quantity = $6
				WHERE e.id = $1 AND e.user_id = $2 RETURNING `+entryColumns,
				entryID, userID, variant, condition, language, quantity))
			if err != nil {
				return Entry{}, wrap("move entry", err)
			}
		case err != nil:
			return Entry{}, wrap("read merge target", err)
		default:
			if targetQuantity+quantity > MaxQuantity {
				return Entry{}, ErrQuantityTooLarge
			}
			result, err = scanEntry(tx.QueryRow(ctx, `
				UPDATE collection_entries e SET quantity = $3 WHERE e.id = $1 AND e.user_id = $2 RETURNING `+entryColumns,
				targetID, userID, targetQuantity+quantity))
			if err != nil {
				return Entry{}, wrap("merge entry", err)
			}
			if _, err := tx.Exec(ctx, `DELETE FROM collection_entries WHERE id = $1 AND user_id = $2`, entryID, userID); err != nil {
				return Entry{}, wrap("remove merged entry", err)
			}
		}
	}
	return result, wrap("commit", tx.Commit(ctx))
}
