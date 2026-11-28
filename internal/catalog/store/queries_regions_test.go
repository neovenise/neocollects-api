package store

import (
	"context"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/neovenise/neocollects-api/internal/catalog"
)

// seedAsia adds a Japanese set sharing its card number with the French catalog.
func seedAsia(t *testing.T, tx pgx.Tx) {
	t.Helper()
	for _, sql := range []string{
		`INSERT INTO blocks (id, name, position, region_code) VALUES ('asia:SV', 'SV', 1, 'asia')`,
		`INSERT INTO sets (id, name, block_id, official_count, total_count, region_code) VALUES ('asia:SV3', '黒炎', 'asia:SV', 197, 230, 'asia')`,
		`INSERT INTO cards (id, set_id, local_id, local_number, name, name_search) VALUES ('asia:SV3-125', 'asia:SV3', '125', 125, 'リザードンex', 'リザードンex')`,
		`INSERT INTO set_languages (set_id, language_code, name, official_count, total_count) VALUES ('asia:SV3', 'JA', '黒炎', 197, 230), ('asia:SV3', 'ZH-TW', '黯焰', 197, 230)`,
		`INSERT INTO card_languages (card_id, language_code, name, name_search) VALUES ('asia:SV3-125', 'ZH-TW', '噴火龍ex', '噴火龍ex')`,
		`INSERT INTO card_languages (card_id, language_code, name, name_search) VALUES ('sv03-125', 'EN', 'Charizard ex', 'charizard ex')`,
	} {
		if _, err := tx.Exec(context.Background(), sql); err != nil {
			t.Fatal(err)
		}
	}
}

func TestARegionIsOnlyListedWhenAskedFor(t *testing.T) {
	_, tx := newTx(t)
	q := seedCatalog(t, tx)
	seedAsia(t, tx)
	number, size := 125, 197
	asia := catalog.View{Region: "asia"}

	if got := search(t, q, catalog.CardFilter{Number: &number, SetSize: &size}); !equal(got, []string{"sv03-125"}) {
		t.Errorf("default scan found %v", got)
	}
	if got := search(t, q, catalog.CardFilter{View: asia, Number: &number, SetSize: &size}); !equal(got, []string{"asia:SV3-125"}) {
		t.Errorf("asian scan found %v", got)
	}
	// A collection reads its cards by id, whatever their region.
	if got := search(t, q, catalog.CardFilter{IDs: []string{"sv03-125", "asia:SV3-125"}}); !sameSet(got, "sv03-125", "asia:SV3-125") {
		t.Errorf("by ids found %v", got)
	}
	if got := search(t, q, catalog.CardFilter{SetIDs: []string{"asia:SV3"}}); !equal(got, []string{"asia:SV3-125"}) {
		t.Errorf("by set found %v", got)
	}
	sets, _ := q.Sets(context.Background(), catalog.SetFilter{View: asia})
	if len(sets) != 1 || sets[0].Region != "asia" || len(sets[0].Languages) != 2 {
		t.Errorf("asian sets = %+v", sets)
	}
	_, cards, err := q.Snapshot(context.Background(), catalog.View{})
	for _, c := range cards {
		if c.SetID == "asia:SV3" || err != nil {
			t.Fatalf("the default snapshot holds %s (%v)", c.ID, err)
		}
	}
}

func TestNamesFollowTheLanguageWhenKnown(t *testing.T) {
	_, tx := newTx(t)
	q := seedCatalog(t, tx)
	seedAsia(t, tx)
	ctx := context.Background()

	for _, c := range []struct{ id, language, want string }{
		{"asia:SV3-125", "", "リザードンex"},
		{"asia:SV3-125", "ZH-TW", "噴火龍ex"},
		{"asia:SV3-125", "FR", "リザードンex"},
		{"sv03-125", "EN", "Charizard ex"},
		{"sv03-125", "", "Dracaufeu-ex"},
	} {
		card, err := q.Card(ctx, c.id, catalog.View{Language: c.language})
		if err != nil || card.Name != c.want {
			t.Errorf("%s in %q = %q (%v), want %q", c.id, c.language, card.Name, err, c.want)
		}
	}
	if set, _ := q.Set(ctx, "asia:SV3", catalog.View{Language: "ZH-TW"}); set.Name != "黯焰" {
		t.Errorf("set name = %q", set.Name)
	}
	if got := search(t, q, catalog.CardFilter{View: catalog.View{Language: "EN"}, Query: "chariz"}); !equal(got, []string{"sv03-125"}) {
		t.Errorf("english search found %v", got)
	}
	if got := search(t, q, catalog.CardFilter{View: catalog.View{Region: "asia"}, Query: "リザー"}); !equal(got, []string{"asia:SV3-125"}) {
		t.Errorf("japanese search found %v", got)
	}
}

func TestTheRegionsComeWithTheirLanguages(t *testing.T) {
	_, tx := newTx(t)

	regions, err := NewQueries(tx).Regions(context.Background())

	if err != nil || len(regions) != 3 || regions[0].Code != catalog.DefaultRegion {
		t.Fatalf("%+v %v", regions, err)
	}
	// The lists in code must match the rows of the migrations.
	count := 0
	for _, r := range regions {
		if !catalog.Regions[r.Code] {
			t.Errorf("region %s is unknown to the code", r.Code)
		}
		for _, language := range r.Languages {
			count++
			if !catalog.Languages[language] {
				t.Errorf("language %s is unknown to the code", language)
			}
		}
	}
	if count != len(catalog.Languages) {
		t.Errorf("%d languages in the database, %d in the code", count, len(catalog.Languages))
	}
}
