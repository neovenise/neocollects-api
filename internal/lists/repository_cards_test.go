package lists

import (
	"errors"
	"strings"
	"testing"
)

func TestAddingCardsKeepsTheOrderOfAdditionAndTheFirstThreeAsPreview(t *testing.T) {
	r, tx := newRepo(t)
	user := newUser(t, tx, "ann")
	wishlist := byKind(mustLists(t, r, user, false), "wishlist")

	for _, card := range []string{gamma, alpha, beta} {
		if err := r.PutCard(ctx(), user, wishlist.ID, ref(card), nil); err != nil {
			t.Fatal(err)
		}
	}

	got := byKind(mustLists(t, r, user, true), "wishlist")
	if got.CardCount != 3 || strings.Join(cardIDs(got), ",") != gamma+","+alpha+","+beta || strings.Join(previewIDs(got), ",") != gamma+","+alpha+","+beta {
		t.Errorf("list = %+v, want gamma, alpha, beta in that order", got)
	}
	if without := byKind(mustLists(t, r, user, false), "wishlist"); without.Cards != nil || without.CardCount != 3 {
		t.Errorf("without include the cards must be absent: %+v", without)
	}
}

func TestThePreviewIsCutToThreeCardsAndANewCardGoesLast(t *testing.T) {
	r, tx := newRepo(t)
	user := newUser(t, tx, "ann")
	favorites := byKind(mustLists(t, r, user, false), "favorites")
	mustExec(t, tx, `INSERT INTO cards (set_id, id, position, name, english_name, name_search, number_short, language, released_sort, default_variant, raw)
		VALUES ('zzl/one', '4', 4, 'Delta', 'Delta', 'delta', '4', 'fr', '', 'normal', '{}')`)
	for _, card := range []string{alpha, beta, gamma, "zzl/one/4"} {
		if err := r.PutCard(ctx(), user, favorites.ID, ref(card), nil); err != nil {
			t.Fatal(err)
		}
	}

	got := byKind(mustLists(t, r, user, true), "favorites")

	if len(got.PreviewCards) != 3 || got.CardCount != 4 || cardIDs(got)[3] != "zzl/one/4" {
		t.Errorf("list = %+v", got)
	}
}

func TestAddingTheSameCardTwiceChangesNothing(t *testing.T) {
	r, tx := newRepo(t)
	user := newUser(t, tx, "ann")
	favorites := byKind(mustLists(t, r, user, false), "favorites")

	for i := 0; i < 3; i++ {
		if err := r.PutCard(ctx(), user, favorites.ID, ref(alpha), nil); err != nil {
			t.Fatalf("add #%d: %v", i, err)
		}
	}

	if got := byKind(mustLists(t, r, user, true), "favorites"); got.CardCount != 1 {
		t.Errorf("list = %+v, want one card", got)
	}
}

func TestAddingAnUnknownOrDigitalOnlyCardIsRefused(t *testing.T) {
	r, tx := newRepo(t)
	user := newUser(t, tx, "ann")
	favorites := byKind(mustLists(t, r, user, false), "favorites")

	for _, card := range []string{"zzl/one/9", "zzl/nope/1"} {
		if err := r.PutCard(ctx(), user, favorites.ID, ref(card), nil); !errors.Is(err, ErrCardNotFound) {
			t.Errorf("add %q: err = %v, want ErrCardNotFound", card, err)
		}
	}
}

func TestAListHasALimitButAnExistingCardIsStillAccepted(t *testing.T) {
	r, tx := newRepo(t)
	user := newUser(t, tx, "ann")
	favorites := byKind(mustLists(t, r, user, false), "favorites")
	if err := r.PutCard(ctx(), user, favorites.ID, ref(alpha), nil); err != nil {
		t.Fatal(err)
	}

	mustExec(t, tx, `INSERT INTO cards (set_id, id, position, name, english_name, name_search, number_short, language, released_sort, default_variant, raw)
		SELECT 'zzl/one', 'f' || n, n + 10, 'F' || n, 'F' || n, 'f' || n, 'f' || n, 'fr', '', 'normal', '{}' FROM generate_series(1, $1) n`, MaxCardsPerList-1)
	mustExec(t, tx, `INSERT INTO list_cards (list_id, set_id, card_id, position) SELECT $1, 'zzl/one', 'f' || n, n + 1 FROM generate_series(1, $2) n`, favorites.ID, MaxCardsPerList-1)

	if err := r.PutCard(ctx(), user, favorites.ID, ref(beta), nil); !errors.Is(err, ErrListFull) {
		t.Errorf("a new card in a full list: err = %v, want ErrListFull", err)
	}
	if err := r.PutCard(ctx(), user, favorites.ID, ref(alpha), nil); err != nil {
		t.Errorf("a card already there is not 'one more': %v", err)
	}
}

func TestRemovingACardAndRemovingItAgain(t *testing.T) {
	r, tx := newRepo(t)
	user := newUser(t, tx, "ann")
	favorites := byKind(mustLists(t, r, user, false), "favorites")
	_ = r.PutCard(ctx(), user, favorites.ID, ref(alpha), nil)
	_ = r.PutCard(ctx(), user, favorites.ID, ref(beta), nil)

	for i := 0; i < 2; i++ {
		if err := r.RemoveCard(ctx(), user, favorites.ID, ref(alpha)); err != nil {
			t.Fatalf("remove #%d: %v", i, err)
		}
	}

	if got := byKind(mustLists(t, r, user, true), "favorites"); strings.Join(cardIDs(got), ",") != beta {
		t.Errorf("list = %+v, want only beta", got)
	}
}

func TestAFullListStillAcceptsANewQuantityForACardItHolds(t *testing.T) {
	r, tx := newRepo(t)
	user := newUser(t, tx, "ann")
	favorites := byKind(mustLists(t, r, user, false), "favorites")
	_ = r.PutCard(ctx(), user, favorites.ID, ref(alpha), nil)
	mustExec(t, tx, `INSERT INTO cards (set_id, id, position, name, english_name, name_search, number_short, language, released_sort, default_variant, raw)
		SELECT 'zzl/one', 'f' || n, n + 10, 'F' || n, 'F' || n, 'f' || n, 'f' || n, 'fr', '', 'normal', '{}' FROM generate_series(1, $1) n`, MaxCardsPerList-1)
	mustExec(t, tx, `INSERT INTO list_cards (list_id, set_id, card_id, position) SELECT $1, 'zzl/one', 'f' || n, n + 1 FROM generate_series(1, $2) n`, favorites.ID, MaxCardsPerList-1)

	two := 2
	if err := r.PutCard(ctx(), user, favorites.ID, ref(alpha), &two); err != nil {
		t.Errorf("changing a quantity is not adding a card: %v", err)
	}
	if err := r.PutCard(ctx(), user, favorites.ID, ref(beta), &two); !errors.Is(err, ErrListFull) {
		t.Errorf("a new card with a quantity in a full list: err = %v, want ErrListFull", err)
	}
}
