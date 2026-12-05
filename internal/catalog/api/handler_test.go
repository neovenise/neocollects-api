package api

import (
	"net/http"
	"testing"

	"github.com/neovenise/neocollects-api/internal/catalog"
)

func TestViewIsCheckedAndPassedOn(t *testing.T) {
	reader := &fakeReader{}
	if code := problemCode(t, serve(t, reader, http.MethodGet, "/v1/sets?region=eu"), http.StatusBadRequest); code != "unsupported_region" {
		t.Fatalf("code %s", code)
	}
	if code := problemCode(t, serve(t, reader, http.MethodGet, "/v1/sets?catalog=French!"), http.StatusBadRequest); code != "invalid_parameter" {
		t.Fatalf("code %s", code)
	}
	rec := serve(t, reader, http.MethodGet, "/v1/sets?region=asia&catalog=japanese&eraId=japanese/scarlet-violet")
	if rec.Code != http.StatusOK || reader.setFilter != (catalog.SetFilter{View: catalog.View{Region: "asia", Catalog: "japanese"}, EraID: "japanese/scarlet-violet"}) {
		t.Fatalf("%d %+v", rec.Code, reader.setFilter)
	}
}

func TestRegionsListTheirCatalogs(t *testing.T) {
	reader := &fakeReader{regions: []catalog.RegionRow{
		{Code: "intl", Catalogs: []catalog.CatalogRow{{ID: "french", Region: "intl", Language: "fr", Short: "FR"}}, Languages: []string{"fr", "en"}},
		{Code: "cn", Catalogs: []catalog.CatalogRow{}},
	}}
	got := decode[List[Region]](t, serve(t, reader, http.MethodGet, "/v1/regions"))
	if len(got.Items) != 2 || got.Items[0].Catalogs[0] != (Catalog{ID: "french", Language: "fr", Short: "FR"}) || got.Items[1].Catalogs == nil ||
		len(got.Items[0].Languages) != 2 || got.Items[1].Languages == nil {
		t.Fatalf("got %+v", got)
	}
}

func TestSetPathsJoinCatalogAndSlug(t *testing.T) {
	reader := &fakeReader{set: catalog.SetDetailRow{
		SetRow: catalog.SetRow{ID: "french/surging-sparks", Catalog: "french", LogoKey: ptr("logos/ssp.avif")},
		Links:  []catalog.SetLinkRow{{SetID: "english/surging-sparks", Relation: "equivalent"}},
	}}
	rec := serve(t, reader, http.MethodGet, "/v1/sets/french/surging-sparks")
	got := decode[SetDetail](t, rec)
	if reader.setID != "french/surging-sparks" || *got.LogoURL != "https://img.test/logos/ssp.avif" || got.Links[0].Relation != "equivalent" {
		t.Fatalf("%s %+v", reader.setID, got)
	}
	serve(t, reader, http.MethodGet, "/v1/sets/japanese/sv8/cards")
	if reader.setID != "japanese/sv8" {
		t.Fatalf("set cards of %s", reader.setID)
	}
	reader.notFound = true
	if code := problemCode(t, serve(t, reader, http.MethodGet, "/v1/sets/french/nope/cards"), http.StatusNotFound); code != "set_not_found" {
		t.Fatalf("code %s", code)
	}
}

func TestCardPage(t *testing.T) {
	reader := &fakeReader{detail: catalog.CardDetailRow{
		CardRow:  catalog.CardRow{SetID: "french/surging-sparks", ID: "001", Name: "Noeunoeuf", NumberShort: "001", ImageKey: ptr("cards/a.webp")},
		Set:      catalog.SetRow{ID: "french/surging-sparks"},
		Text:     []byte(`{"attacks": [{"name": "Rouler", "damage": "10"}]}`),
		Variants: []catalog.VariantRow{{ID: "non-holo", ImageKey: ptr("cards/a.webp")}, {ID: "reverse-holo"}},
		Links: []catalog.CardLinkRow{
			{Kind: "counterpart", SetID: "german/surging-sparks", CardID: "001", Catalog: "german"},
			{Kind: "counterpart", SetID: "japanese/sv8", CardID: "001", Catalog: "japanese", Card: &catalog.CardRow{SetID: "japanese/sv8", ID: "001", Name: "タマタマ"}},
		},
		Foil: &catalog.FoilRow{Look: "holo", FrontKey: ptr("f.webp")}, // no mask: no foil
	}}
	got := decode[Card](t, serve(t, reader, http.MethodGet, "/v1/cards/french/surging-sparks/001"))
	if reader.key != (catalog.CardKey{SetID: "french/surging-sparks", ID: "001"}) {
		t.Fatalf("key %+v", reader.key)
	}
	if got.Name != "Noeunoeuf" || *got.ImageURL != "https://img.test/cards/a.webp" || got.Types == nil || got.Artists == nil {
		t.Fatalf("card %+v", got)
	}
	if attacks, ok := got.Text["attacks"].([]any); !ok || len(attacks) != 1 {
		t.Fatalf("text %+v", got.Text)
	}
	if len(got.Variants) != 2 || got.Variants[1].ImageURL != nil || got.Links[0].Card != nil || got.Links[1].Card.Name != "タマタマ" {
		t.Fatalf("variants %+v links %+v", got.Variants, got.Links)
	}
	if got.Foil != nil {
		t.Fatalf("a foil without its mask is left out: %+v", got.Foil)
	}

	reader.detail.Foil.MaskKey = ptr("m.webp")
	got = decode[Card](t, serve(t, reader, http.MethodGet, "/v1/cards/french/surging-sparks/001"))
	if got.Foil == nil || got.Foil.MaskURL != "https://img.test/m.webp" || got.Foil.EtchURL != nil {
		t.Fatalf("foil %+v", got.Foil)
	}
	reader.notFound = true
	if code := problemCode(t, serve(t, reader, http.MethodGet, "/v1/cards/french/surging-sparks/999"), http.StatusNotFound); code != "card_not_found" {
		t.Fatalf("code %s", code)
	}
}

func TestSearchReadsItsFilters(t *testing.T) {
	reader := &fakeReader{cards: []catalog.CardRow{{SetID: "french/s", ID: "1"}}, hasMore: true}
	rec := serve(t, reader, http.MethodGet, "/v1/cards?region=intl&catalog=french&number=1&setSize=191&printedCode=SSP%20FR"+
		"&ids=french/surging-sparks/001,japanese/sv8/TG01&rarity=Common&rarity=Rare&cardType=pokemon&species=25&artist=Tetsu%20Kayama&limit=1")
	page := decode[Page[CardSummary]](t, rec)
	f := reader.cardFilter
	if *f.Number != 1 || *f.SetSize != 191 || f.PrintedCode != "SSP FR" || *f.Species != 25 || f.Artist != "Tetsu Kayama" ||
		len(f.Rarities) != 2 || f.CardTypes[0] != "pokemon" || f.Catalog != "french" || f.Limit != 1 {
		t.Fatalf("filter %+v", f)
	}
	if len(f.Keys) != 2 || f.Keys[1] != (catalog.CardKey{SetID: "japanese/sv8", ID: "TG01"}) {
		t.Fatalf("keys %+v", f.Keys)
	}
	if len(page.Items) != 1 || page.NextCursor == nil {
		t.Fatalf("page %+v", page)
	}
	for _, bad := range []string{"ids=surging-sparks", "ids=french/s/", "number=-1", "type=", "species=x"} {
		if code := problemCode(t, serve(t, reader, http.MethodGet, "/v1/cards?"+bad), http.StatusBadRequest); code != "invalid_parameter" {
			t.Fatalf("%s: code %s", bad, code)
		}
	}
}

func TestSnapshotIsCompactAndCached(t *testing.T) {
	reader := &fakeReader{
		snapSets:  []catalog.SnapshotSet{{ID: "french/surging-sparks", Catalog: "french", PrintedCode: "SSP FR", Name: "Étincelles Déferlantes"}},
		snapCards: []catalog.SnapshotCard{{SetID: "french/surging-sparks", ID: "001", Number: "001", Name: "Noeunoeuf", EnglishName: "Exeggcute", Rarity: "Common"}},
	}
	rec := serve(t, reader, http.MethodGet, "/v1/catalog/snapshot")
	got := decode[struct {
		Sets     []SnapshotSet `json:"sets"`
		Rarities []string      `json:"rarities"`
		Cards    [][]any       `json:"cards"`
	}](t, rec)
	if len(got.Cards) != 1 || len(got.Cards[0]) != 6 || got.Cards[0][1] != "001" || got.Cards[0][4] != "Exeggcute" || got.Rarities[0] != "Common" ||
		got.Sets[0].PrintedCode != "SSP FR" || reader.view.Region != "intl" {
		t.Fatalf("got %+v (view %+v)", got, reader.view)
	}
	again := serve(t, reader, http.MethodGet, "/v1/catalog/snapshot", "If-None-Match", rec.Header().Get("ETag"))
	if again.Code != http.StatusNotModified {
		t.Fatalf("status %d", again.Code)
	}
}

func TestVocabularyKeepsTheKindsAskedFor(t *testing.T) {
	rank := 3
	reader := &fakeReader{words: []catalog.WordRow{{Kind: "rarity", Value: "Rare", Label: "Rare", Rank: &rank}, {Kind: "stamp", Value: "x", Label: "X"}}}
	got := decode[List[Word]](t, serve(t, reader, http.MethodGet, "/v1/vocabulary?kind=rarity"))
	if len(got.Items) != 1 || *got.Items[0].Rank != 3 {
		t.Fatalf("got %+v", got)
	}
	if got := decode[List[Word]](t, serve(t, reader, http.MethodGet, "/v1/vocabulary")); len(got.Items) != 2 {
		t.Fatalf("every kind without a filter: %+v", got)
	}
}
