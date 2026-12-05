package collection

import "testing"

func TestSummaryCountsCopiesDistinctCardsAndCardsPerSet(t *testing.T) {
	r, tx := newRepo(t)
	user := newUser(t, tx, "ann")
	reverse := entry(alpha, "mint", "fr", 1)
	reverse.VariantID = "reverse"
	mustAdd(t, r, user, entry(alpha, "mint", "fr", 2))
	mustAdd(t, r, user, entry(alpha, "played", "en", 1))
	mustAdd(t, r, user, reverse)
	mustAdd(t, r, user, entry(beta, "mint", "fr", 1))
	mustAdd(t, r, user, entry(gamma, "mint", "fr", 1))
	mustAdd(t, r, user, entry(delta, "mint", "fr", 4))
	mustAdd(t, r, user, entry(kanji, "mint", "ja", 1))

	s, err := r.Summary(ctx(), user)

	if err != nil {
		t.Fatal(err)
	}
	if s.TotalQuantity != 11 || s.DistinctCards != 5 {
		t.Errorf("summary = %+v, want 11 copies of 5 cards (the same id in two sets is two cards)", s)
	}
	want := []SetCount{{"zzfr/one", 3}, {"zzfr/two", 1}, {"zzjp/one", 1}}
	if len(s.Sets) != len(want) {
		t.Fatalf("sets = %+v, want %+v", s.Sets, want)
	}
	for i := range want {
		if s.Sets[i] != want[i] {
			t.Errorf("sets = %+v, want %+v (distinct cards, not copies)", s.Sets, want)
		}
	}
}

func TestAnEmptyCollectionHasAnEmptySummaryAndAnEmptyListNotNulls(t *testing.T) {
	r, tx := newRepo(t)
	user := newUser(t, tx, "ann")

	s, err := r.Summary(ctx(), user)
	list, more, _ := r.List(ctx(), user, EntryFilter{}, 10, 0)

	if err != nil || s.Sets == nil || s.TotalQuantity != 0 {
		t.Errorf("summary = %+v, %v", s, err)
	}
	if list == nil || more {
		t.Errorf("list = %#v, more %v, want an empty non-nil slice", list, more)
	}
}
