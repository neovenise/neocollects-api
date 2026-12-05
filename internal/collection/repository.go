package collection

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

type DB interface {
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
	Begin(ctx context.Context) (pgx.Tx, error)
}

type Repository struct{ db DB }

func NewRepository(db DB) *Repository { return &Repository{db: db} }

func wrap(op string, err error) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf("collection: %s: %w", op, err)
}

const entryColumns = `e.id::text, e.set_id, e.card_id, e.variant_id, e.condition, e.language, e.quantity, e.added_at`

func scanEntry(row pgx.Row, extra ...any) (Entry, error) {
	var e Entry
	err := row.Scan(append([]any{&e.ID, &e.SetID, &e.CardID, &e.VariantID, &e.Condition, &e.Language, &e.Quantity, &e.AddedAt}, extra...)...)
	e.AddedAt = e.AddedAt.UTC()
	return e, err
}

// Delete removes one of the user's entries.
func (r *Repository) Delete(ctx context.Context, userID, entryID string) error {
	tag, err := r.db.Exec(ctx, `DELETE FROM collection_entries WHERE id = $1 AND user_id = $2`, entryID, userID)
	if err != nil {
		return wrap("delete entry", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrEntryNotFound
	}
	return nil
}

// List returns a page of entries, newest first.
func (r *Repository) List(ctx context.Context, userID string, f EntryFilter, limit, offset int) (entries []Entry, hasMore bool, err error) {
	rows, err := r.db.Query(ctx, `
		SELECT `+entryColumns+`
		FROM collection_entries e
		WHERE e.user_id = $1 AND ($2 = '' OR e.set_id = $2) AND ($3 = '' OR e.card_id = $3)
		ORDER BY e.added_at DESC, e.id
		LIMIT $4 OFFSET $5`, userID, f.SetID, f.CardID, limit+1, offset)
	if err != nil {
		return nil, false, wrap("list entries", err)
	}
	defer rows.Close()
	entries = []Entry{}
	for rows.Next() {
		e, err := scanEntry(rows)
		if err != nil {
			return nil, false, wrap("scan entry", err)
		}
		entries = append(entries, e)
	}
	if err := rows.Err(); err != nil {
		return nil, false, wrap("list entries", err)
	}
	if len(entries) > limit {
		return entries[:limit], true, nil
	}
	return entries, false, nil
}

// resolve checks a card, then picks its variant and region language.
func resolve(ctx context.Context, db DB, setID, cardID, variantID, language string) (string, string, error) {
	var known, variantKnown bool
	var variant string
	var code *string
	err := db.QueryRow(ctx, `
		SELECT true, COALESCE(NULLIF($3, ''), c.default_variant),
		       EXISTS (SELECT 1 FROM variants v
		               WHERE v.set_id = c.set_id AND v.card_id = c.id AND v.id = COALESCE(NULLIF($3, ''), c.default_variant)),
		       (SELECT l.code FROM languages l
		        WHERE l.region_code = k.region_code AND lower(l.code) = lower(COALESCE(NULLIF($4, ''), c.language)))
		FROM cards c JOIN sets s ON s.id = c.set_id JOIN catalogs k ON k.id = s.catalog_id
		WHERE c.set_id = $1 AND c.id = $2`, setID, cardID, variantID, language).Scan(&known, &variant, &variantKnown, &code)
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		return "", "", ErrCardNotFound
	case err != nil:
		return "", "", wrap("check card", err)
	case !variantKnown:
		return "", "", ErrVariantNotFound
	case code == nil:
		return "", "", ErrLanguageNotInRegion
	}
	return variant, *code, nil
}
