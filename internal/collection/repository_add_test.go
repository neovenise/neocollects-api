package collection

import (
	"errors"
	"testing"
)

func TestAddingTheSameCopyRaisesTheQuantityInsteadOfCreatingASecondEntry(t *testing.T) {
	r, tx := newRepo(t)
	user := newUser(t, tx, "ann")

	first := mustAdd(t, r, user, entry(alpha, "nearMint", "fr", 1))
	second := mustAdd(t, r, user, entry(alpha, "nearMint", "fr", 2))

	if !first.Created || second.Created {
		t.Errorf("created = %v then %v, want true then false", first.Created, second.Created)
	}
	if second.Entry.ID != first.Entry.ID || second.Entry.Quantity != 3 {
		t.Errorf("merged entry = %+v, want the first one with quantity 3", second.Entry)
	}
	if !second.Entry.AddedAt.Equal(first.Entry.AddedAt) {
		t.Error("a merge must keep the date the card was first added")
	}
}

func TestAnotherVariantConditionOrLanguageIsAnotherEntry(t *testing.T) {
	r, tx := newRepo(t)
	user := newUser(t, tx, "ann")
	reverse := entry(alpha, "nearMint", "fr", 1)
	reverse.VariantID = "reverse"

	ids := map[string]bool{}
	for _, in := range []NewEntry{entry(alpha, "nearMint", "fr", 1), entry(alpha, "played", "fr", 1), entry(alpha, "nearMint", "en", 1), reverse} {
		res := mustAdd(t, r, user, in)
		if !res.Created {
			t.Errorf("%+v merged into another entry", in)
		}
		ids[res.Entry.ID] = true
	}
	if len(ids) != 4 {
		t.Errorf("%d entries, want four distinct ones", len(ids))
	}
}

func TestAnUnknownCardOrVariantOrALanguageOutsideTheRegionIsRefused(t *testing.T) {
	r, tx := newRepo(t)
	user := newUser(t, tx, "ann")
	reverse := entry(beta, "mint", "fr", 1)
	reverse.VariantID = "reverse"

	cases := []struct {
		in   NewEntry
		want error
	}{
		{entry(cardKey{"zzfr/one", "9"}, "mint", "fr", 1), ErrCardNotFound},
		{entry(cardKey{"zzfr/nope", "1"}, "mint", "fr", 1), ErrCardNotFound},
		{reverse, ErrVariantNotFound},
		{entry(alpha, "mint", "ja", 1), ErrLanguageNotInRegion},
		{entry(kanji, "mint", "fr", 1), ErrLanguageNotInRegion},
		{entry(alpha, "mint", "xx", 1), ErrLanguageNotInRegion},
	}
	for _, c := range cases {
		if _, err := r.Add(ctx(), user, c.in, nil); !errors.Is(err, c.want) {
			t.Errorf("add %+v: err = %v, want %v", c.in, err, c.want)
		}
	}
	if list, _, _ := r.List(ctx(), user, EntryFilter{}, 10, 0); len(list) != 0 {
		t.Errorf("refused adds left %+v", list)
	}
}

func TestTheCardsDefaultVariantAndLanguageAreUsedWhenNoneIsGiven(t *testing.T) {
	r, tx := newRepo(t)
	user := newUser(t, tx, "ann")

	fr := mustAdd(t, r, user, entry(alpha, "mint", "", 1)).Entry
	jp := mustAdd(t, r, user, entry(kanji, "mint", "", 1)).Entry

	if fr.VariantID != "normal" || fr.Language != "fr" || jp.Language != "ja" || fr.SetID != alpha.set || fr.CardID != alpha.id {
		t.Errorf("entries = %+v and %+v, want the normal variant in the card's language", fr, jp)
	}
}

func TestAnyLanguageOfTheRegionIsTakenInItsCanonicalSpelling(t *testing.T) {
	r, tx := newRepo(t)
	user := newUser(t, tx, "ann")

	en := mustAdd(t, r, user, entry(alpha, "mint", "EN", 1)).Entry
	tw := mustAdd(t, r, user, entry(kanji, "mint", "ZH-HANT", 1)).Entry

	if en.Language != "en" || tw.Language != "zh-Hant" {
		t.Errorf("languages = %q and %q, want en and zh-Hant", en.Language, tw.Language)
	}
}

func TestMergingOverTheMaximumIsRefusedAndLeavesTheEntryAndTheTransactionUsable(t *testing.T) {
	r, tx := newRepo(t)
	user := newUser(t, tx, "ann")
	mustAdd(t, r, user, entry(alpha, "mint", "fr", MaxQuantity-1))

	_, err := r.Add(ctx(), user, entry(alpha, "mint", "fr", 2), nil)

	if !errors.Is(err, ErrQuantityTooLarge) {
		t.Fatalf("err = %v, want ErrQuantityTooLarge", err)
	}

	got := mustAdd(t, r, user, entry(alpha, "mint", "fr", 1))
	if got.Entry.Quantity != MaxQuantity {
		t.Errorf("quantity = %d, want %d", got.Entry.Quantity, MaxQuantity)
	}
}

func TestARetriedAddWithTheSameKeyReturnsTheFirstAnswerAndAddsNothing(t *testing.T) {
	r, tx := newRepo(t)
	user := newUser(t, tx, "ann")
	idem := &Idempotency{Key: "k1", RequestHash: []byte("h1")}

	first, err := r.Add(ctx(), user, entry(alpha, "mint", "fr", 2), idem)
	if err != nil {
		t.Fatal(err)
	}
	retry, err := r.Add(ctx(), user, entry(alpha, "mint", "fr", 2), idem)
	if err != nil {
		t.Fatal(err)
	}

	if !retry.Replayed || !retry.Created || retry.Entry != first.Entry {
		t.Errorf("retry = %+v, want the first answer (%+v) marked as replayed", retry, first)
	}
	list, _, _ := r.List(ctx(), user, EntryFilter{}, 10, 0)
	if len(list) != 1 || list[0].Quantity != 2 {
		t.Errorf("collection = %+v, want one entry of 2 (the retry added nothing)", list)
	}
}

func TestTheSameKeyForADifferentRequestIsRefused(t *testing.T) {
	r, tx := newRepo(t)
	user := newUser(t, tx, "ann")
	if _, err := r.Add(ctx(), user, entry(alpha, "mint", "fr", 1), &Idempotency{Key: "k1", RequestHash: []byte("h1")}); err != nil {
		t.Fatal(err)
	}

	_, err := r.Add(ctx(), user, entry(gamma, "mint", "fr", 1), &Idempotency{Key: "k1", RequestHash: []byte("h2")})

	if !errors.Is(err, ErrKeyReused) {
		t.Errorf("err = %v, want ErrKeyReused", err)
	}
}

func TestAnotherKeyAddsAgainAndAnotherUserCanUseTheSameKey(t *testing.T) {
	r, tx := newRepo(t)
	ann, bob := newUser(t, tx, "ann"), newUser(t, tx, "bob")
	same := func(key string) *Idempotency { return &Idempotency{Key: key, RequestHash: []byte("h")} }

	_, _ = r.Add(ctx(), ann, entry(alpha, "mint", "fr", 1), same("k1"))
	second, _ := r.Add(ctx(), ann, entry(alpha, "mint", "fr", 1), same("k2"))
	forBob, err := r.Add(ctx(), bob, entry(alpha, "mint", "fr", 1), same("k1"))

	if second.Replayed || second.Entry.Quantity != 2 {
		t.Errorf("a new key must add: %+v", second)
	}
	if err != nil || forBob.Replayed || forBob.Entry.Quantity != 1 {
		t.Errorf("another user's key is another key: %+v, %v", forBob, err)
	}
}

func TestAnExpiredKeyIsForgottenAndTheRequestRunsAgain(t *testing.T) {
	r, tx := newRepo(t)
	user := newUser(t, tx, "ann")
	idem := &Idempotency{Key: "k1", RequestHash: []byte("h")}
	mustAddKeyed(t, r, user, idem)
	mustExec(t, tx, `UPDATE idempotency_keys SET created_at = now() - interval '25 hours'`)

	again := mustAddKeyed(t, r, user, idem)

	if again.Replayed || again.Entry.Quantity != 2 {
		t.Errorf("after the delay the request must run again: %+v", again)
	}
}

func mustAddKeyed(t *testing.T, r *Repository, user string, idem *Idempotency) AddResult {
	t.Helper()
	res, err := r.Add(ctx(), user, entry(alpha, "mint", "fr", 1), idem)
	if err != nil {
		t.Fatal(err)
	}
	return res
}
