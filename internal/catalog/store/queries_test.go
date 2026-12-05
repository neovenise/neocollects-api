package store

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/neovenise/neocollects-api/internal/catalog"
)

func setIDs(sets []catalog.SetRow) string {
	ids := make([]string, len(sets))
	for i, s := range sets {
		ids[i] = s.ID
	}
	return strings.Join(ids, ",")
}

func cardKeys(cards []catalog.CardRow) string {
	keys := make([]string, len(cards))
	for i, c := range cards {
		keys[i] = c.SetID + "/" + c.ID
	}
	return strings.Join(keys, ",")
}

func TestRegionsListTheirCatalogsInOrder(t *testing.T) {
	q := newCatalog(t)
	regions, err := q.Regions(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	codes := make([]string, len(regions))
	for i, r := range regions {
		codes[i] = r.Code
	}
	// Every region of the migration, in its order: Indonesia is its own region since 3 December 2026.
	if strings.Join(codes, ",") != "intl,asia,id,cn" {
		t.Fatalf("regions %v", codes)
	}
	if len(regions[0].Catalogs) != 2 || regions[0].Catalogs[0].ID != "french" || regions[0].Catalogs[0].Short != "FR" ||
		strings.Join(regions[0].Languages, ",") != "de,it" || strings.Join(regions[1].Languages, ",") != "ko" {
		t.Fatalf("got %+v", regions)
	}
	// A region the seed gives nothing: no catalog, and an empty list of languages, not null.
	for _, r := range regions[2:] {
		if len(r.Catalogs) != 0 || r.Languages == nil {
			t.Fatalf("empty region %+v", r)
		}
	}
}

func TestErasAndSetsAreNewestFirstWithTheBackupCatalogAmongThem(t *testing.T) {
	q := newCatalog(t)
	ctx := context.Background()
	eras, err := q.Eras(ctx, catalog.View{Catalog: "french"})
	if err != nil || len(eras) != 3 || eras[0].ID != "french/scarlet-violet" {
		t.Fatalf("french eras %+v %v", eras, err)
	}
	eras, err = q.Eras(ctx, catalog.View{})
	if err != nil || len(eras) != 3 || eras[2].ID != "french/black-white" {
		t.Fatalf("intl eras: English's Black & White is French's Noir & Blanc: %+v %v", eras, err)
	}
	sets, err := q.Sets(ctx, catalog.SetFilter{})
	if err != nil {
		t.Fatal(err)
	}
	if got := setIDs(sets); got != "french/surging-sparks,french/shining-fates,english/legendary-treasures" {
		t.Fatalf("intl sets: %s", got)
	}
	if s := sets[0]; s.Region != "intl" || s.EraName != "Écarlate et Violet" || s.PrintedCode != "SSP FR" || *s.PrintedTotal != 191 || *s.LogoKey != "logos/ssp.avif" {
		t.Fatalf("set row: %+v", s)
	}
	if s := sets[2]; s.EraID != "french/black-white" || s.EraName != "Noir & Blanc" {
		t.Fatalf("an English set takes the French era: %+v", s)
	}
	sets, err = q.Sets(ctx, catalog.SetFilter{EraID: "french/black-white"})
	if err != nil || setIDs(sets) != "english/legendary-treasures" {
		t.Fatalf("Noir & Blanc sets: %s %v", setIDs(sets), err)
	}
	sets, err = q.Sets(ctx, catalog.SetFilter{View: catalog.View{Region: "asia"}, EraID: "japanese/scarlet-violet"})
	if err != nil || setIDs(sets) != "japanese/super-electric-breaker" {
		t.Fatalf("asia sets: %s %v", setIDs(sets), err)
	}
}

func TestSetHasItsLinksAndCardsInPrintedOrder(t *testing.T) {
	q := newCatalog(t)
	ctx := context.Background()
	s, err := q.Set(ctx, "french/surging-sparks")
	if err != nil {
		t.Fatal(err)
	}
	if len(s.Links) != 2 || s.Links[0].Loaded || !s.Links[1].Loaded || s.Links[0].Relation != "equivalent" {
		t.Fatalf("links: %+v", s.Links)
	}
	cards, err := q.SetCards(ctx, "french/surging-sparks")
	if err != nil || cardKeys(cards) != "french/surging-sparks/001,french/surging-sparks/238" {
		t.Fatalf("cards: %s %v", cardKeys(cards), err)
	}
	if _, err := q.Set(ctx, "french/nope"); !errors.Is(err, catalog.ErrNotFound) {
		t.Fatalf("missing set: %v", err)
	}
	if _, err := q.SetCards(ctx, "french/nope"); !errors.Is(err, catalog.ErrNotFound) {
		t.Fatalf("missing set cards: %v", err)
	}
}

func TestCardHasEverythingItsPageShows(t *testing.T) {
	q := newCatalog(t)
	d, err := q.Card(context.Background(), catalog.CardKey{SetID: "french/surging-sparks", ID: "001"})
	if err != nil {
		t.Fatal(err)
	}
	if d.Name != "Noeunoeuf" || d.EnglishName != "Exeggcute" || d.NumberPrinted != "001/191" || *d.HP != 30 ||
		d.Types[0] != "Grass" || d.Set.Name != "Étincelles Déferlantes" || !strings.Contains(string(d.Text), "Rouler") {
		t.Fatalf("card: %+v", d)
	}
	if len(d.Artists) != 1 || d.Artists[0].Name != "Tetsu Kayama" {
		t.Fatalf("artists: %+v", d.Artists)
	}
	if len(d.Species) != 1 || d.Species[0].Name != "Noeunoeuf" {
		t.Fatalf("species in the card's language: %+v", d.Species)
	}
	if len(d.Variants) != 2 || *d.Variants[0].ImageKey != "cards/ssp001.webp" || *d.Variants[1].ImageKey != "cards/rev.avif" {
		t.Fatalf("variants take the card's picture unless they have their own: %+v", d.Variants)
	}
	if len(d.Links) != 3 || d.Links[0].Card != nil || d.Links[1].Card == nil || d.Links[1].Card.Name != "タマタマ" ||
		d.Links[1].Differs[0] != "rarity" || d.Links[2].Kind != "reprint" {
		t.Fatalf("links: %+v", d.Links)
	}
	if d.Foil != nil {
		t.Fatalf("no foil expected: %+v", d.Foil)
	}
	d, err = q.Card(context.Background(), catalog.CardKey{SetID: "french/surging-sparks", ID: "238"})
	if err != nil || d.Foil == nil || d.Foil.Look != "sir" || len(d.Links) != 0 {
		t.Fatalf("foil card: %+v %v", d, err)
	}
	if _, err := q.Card(context.Background(), catalog.CardKey{SetID: "french/surging-sparks", ID: "999"}); !errors.Is(err, catalog.ErrNotFound) {
		t.Fatalf("missing card: %v", err)
	}
}

func TestSearchFilters(t *testing.T) {
	q := newCatalog(t)
	one := 1
	size := 191
	dex := 102
	for _, tc := range []struct {
		name   string
		filter catalog.CardFilter
		want   string
	}{
		{"region by default, pictures first", catalog.CardFilter{},
			"french/surging-sparks/001,french/shining-fates/001,french/surging-sparks/238,english/legendary-treasures/1"},
		{"another region", catalog.CardFilter{View: catalog.View{Region: "asia"}}, "japanese/super-electric-breaker/001"},
		{"one catalog", catalog.CardFilter{View: catalog.View{Catalog: "english"}}, "english/legendary-treasures/1"},
		{"name prefix", catalog.CardFilter{Name: "pika"}, "french/surging-sparks/238"},
		{"english name word", catalog.CardFilter{Name: "Exegg"}, "french/surging-sparks/001"},
		{"accents ignored", catalog.CardFilter{Name: "noeu"}, "french/surging-sparks/001"},
		{"exact name", catalog.CardFilter{ExactName: "exeggcute", View: catalog.View{Region: "asia"}}, "japanese/super-electric-breaker/001"},
		{"anywhere in the name", catalog.CardFilter{Query: "chu"}, "french/surging-sparks/238"},
		{"scanner: number, total, printed code", catalog.CardFilter{Number: &one, SetSize: &size, PrintedCode: "ssp fr"}, "french/surging-sparks/001"},
		{"printed code falls back to the code", catalog.CardFilter{PrintedCode: "SHF"}, "french/shining-fates/001"},
		{"keys, any region", catalog.CardFilter{Keys: []catalog.CardKey{{SetID: "japanese/super-electric-breaker", ID: "001"}, {SetID: "french/surging-sparks", ID: "238"}}},
			"french/surging-sparks/238,japanese/super-electric-breaker/001"},
		{"set", catalog.CardFilter{SetIDs: []string{"french/shining-fates"}}, "french/shining-fates/001"},
		{"rarity", catalog.CardFilter{Rarities: []string{"Special Illustration Rare"}}, "french/surging-sparks/238"},
		{"type", catalog.CardFilter{Types: []string{"Lightning"}}, "french/surging-sparks/238"},
		{"artist by name", catalog.CardFilter{Artist: "tetsu kayama"}, "french/surging-sparks/001"},
		{"species", catalog.CardFilter{Species: &dex, View: catalog.View{Region: "asia"}}, "japanese/super-electric-breaker/001"},
		{"punctuation only", catalog.CardFilter{Name: "!!"}, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tc.filter.Limit = 10
			cards, hasMore, err := q.SearchCards(context.Background(), tc.filter)
			if err != nil || hasMore || cardKeys(cards) != tc.want {
				t.Fatalf("got %s (more %v, %v), want %s", cardKeys(cards), hasMore, err, tc.want)
			}
		})
	}
}

func TestSearchPages(t *testing.T) {
	q := newCatalog(t)
	cards, hasMore, err := q.SearchCards(context.Background(), catalog.CardFilter{Limit: 2, Offset: 2})
	if err != nil || hasMore || cardKeys(cards) != "french/surging-sparks/238,english/legendary-treasures/1" {
		t.Fatalf("got %s %v %v", cardKeys(cards), hasMore, err)
	}
	_, hasMore, err = q.SearchCards(context.Background(), catalog.CardFilter{Limit: 1})
	if err != nil || !hasMore {
		t.Fatalf("first page must have more: %v", err)
	}
}

func TestFacetsCountTheRegionOrCatalog(t *testing.T) {
	q := newCatalog(t)
	f, err := q.Facets(context.Background(), catalog.View{Catalog: "french"})
	if err != nil {
		t.Fatal(err)
	}
	if len(f.Rarities) != 2 || f.Rarities[0] != (catalog.FacetValue{Value: "Common", Count: 2}) || f.Types[0].Value != "Grass" || len(f.Subtypes) != 0 {
		t.Fatalf("got %+v", f)
	}
}

func TestSnapshotAndVocabulary(t *testing.T) {
	q := newCatalog(t)
	sets, cards, err := q.Snapshot(context.Background(), catalog.View{})
	if err != nil {
		t.Fatal(err)
	}
	if len(sets) != 3 || sets[0].PrintedCode != "SSP FR" || sets[2].EraName != "Noir & Blanc" || len(cards) != 4 {
		t.Fatalf("sets %+v cards %+v", sets, cards)
	}
	for _, c := range cards {
		if c.SetID == "french/surging-sparks" && c.ID == "001" && c.EnglishName != "Exeggcute" {
			t.Fatalf("english name kept when it differs: %+v", c)
		}
		if c.SetID == "english/legendary-treasures" && c.EnglishName != "" {
			t.Fatalf("english name left out when the same: %+v", c)
		}
	}
	words, err := q.Vocabulary(context.Background())
	if err != nil || len(words) != 2 || *words[1].Rank != 40 {
		t.Fatalf("vocabulary %+v %v", words, err)
	}
}
