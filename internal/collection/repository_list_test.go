package collection

import (
	"testing"
	"time"
)

func TestListPagesNewestFirstAndFiltersBySetOrCard(t *testing.T) {
	r, tx := newRepo(t)
	user := newUser(t, tx, "ann")
	for i, card := range []cardKey{alpha, beta, gamma, delta} {
		mustAdd(t, r, user, entry(card, "mint", "fr", 1))

		mustExec(t, tx, `UPDATE collection_entries SET added_at = $1 WHERE user_id = $2 AND set_id = $3 AND card_id = $4`,
			time.Now().Add(-time.Duration(4-i)*time.Hour), user, card.set, card.id)
	}

	first, more, err := r.List(ctx(), user, EntryFilter{}, 3, 0)
	if err != nil || !more || len(first) != 3 || keyOf(first[0]) != delta || keyOf(first[2]) != beta {
		t.Fatalf("page 1 = %+v, more %v, %v; want delta, gamma, beta and more", first, more, err)
	}
	last, more, err := r.List(ctx(), user, EntryFilter{}, 3, 3)
	if err != nil || more || len(last) != 1 || keyOf(last[0]) != alpha {
		t.Fatalf("page 2 = %+v, more %v, %v; want alpha only", last, more, err)
	}
	inSet, more, _ := r.List(ctx(), user, EntryFilter{SetID: "zzfr/one"}, 10, 0)
	if more || len(inSet) != 3 {
		t.Errorf("set zzfr/one = %+v, want 3 entries", inSet)
	}
	oneCard, _, _ := r.List(ctx(), user, EntryFilter{SetID: beta.set, CardID: beta.id}, 10, 0)
	if len(oneCard) != 1 || keyOf(oneCard[0]) != beta {
		t.Errorf("card beta = %+v, want its entry only", oneCard)
	}
}

func keyOf(e Entry) cardKey { return cardKey{e.SetID, e.CardID} }
