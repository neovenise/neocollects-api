package collection

import "context"

// Ranking returns the user's ordered cards, first one first.
func (r *Repository) Ranking(ctx context.Context, userID string) ([]RankedCard, error) {
	rows, err := r.db.Query(ctx, `
		SELECT set_id, card_id FROM collection_ranks WHERE user_id = $1 ORDER BY position`, userID)
	if err != nil {
		return nil, wrap("read ranking", err)
	}
	defer rows.Close()
	cards := []RankedCard{}
	for rows.Next() {
		var c RankedCard
		if err := rows.Scan(&c.SetID, &c.CardID); err != nil {
			return nil, wrap("scan ranked card", err)
		}
		cards = append(cards, c)
	}
	return cards, wrap("read ranking", rows.Err())
}

// SetRanking replaces the user's whole order, all or nothing.
func (r *Repository) SetRanking(ctx context.Context, userID string, cards []RankedCard) error {
	sets, ids := make([]string, len(cards)), make([]string, len(cards))
	for i, c := range cards {
		sets[i], ids[i] = c.SetID, c.CardID
	}
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return wrap("begin", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	// Two saves at once would otherwise insert the same rows.
	if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended($1, 0))`, userID+":ranking"); err != nil {
		return wrap("lock ranking", err)
	}
	if _, err := tx.Exec(ctx, `DELETE FROM collection_ranks WHERE user_id = $1`, userID); err != nil {
		return wrap("clear ranking", err)
	}
	// The join leaves unknown cards out: fewer rows means one of them.
	tag, err := tx.Exec(ctx, `
		INSERT INTO collection_ranks (user_id, set_id, card_id, position)
		SELECT $1, c.set_id, c.id, r.position
		FROM unnest($2::text[], $3::text[]) WITH ORDINALITY AS r (set_id, card_id, position)
		JOIN cards c ON c.set_id = r.set_id AND c.id = r.card_id`, userID, sets, ids)
	if err != nil {
		return wrap("save ranking", err)
	}
	if tag.RowsAffected() != int64(len(cards)) {
		return ErrCardNotFound
	}
	return wrap("commit", tx.Commit(ctx))
}
