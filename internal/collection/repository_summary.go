package collection

import "context"

// Summary counts copies, distinct cards, and cards per set.
func (r *Repository) Summary(ctx context.Context, userID string) (Summary, error) {
	s := Summary{Sets: []SetCount{}}

	err := r.db.QueryRow(ctx, `
		SELECT COALESCE(SUM(e.quantity), 0), COUNT(DISTINCT (e.set_id, e.card_id))
		FROM collection_entries e
		WHERE e.user_id = $1`, userID).Scan(&s.TotalQuantity, &s.DistinctCards)
	if err != nil {
		return Summary{}, wrap("summary totals", err)
	}

	rows, err := r.db.Query(ctx, `
		SELECT e.set_id, COUNT(DISTINCT e.card_id)
		FROM collection_entries e
		WHERE e.user_id = $1
		GROUP BY e.set_id ORDER BY e.set_id`, userID)
	if err != nil {
		return Summary{}, wrap("summary sets", err)
	}
	defer rows.Close()
	for rows.Next() {
		var sc SetCount
		if err := rows.Scan(&sc.SetID, &sc.OwnedCount); err != nil {
			return Summary{}, wrap("scan set count", err)
		}
		s.Sets = append(s.Sets, sc)
	}
	return s, wrap("summary sets", rows.Err())
}
