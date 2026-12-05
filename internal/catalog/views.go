package catalog

import "encoding/json"

type RegionRow struct {
	Code      string
	Catalogs  []CatalogRow
	Languages []string
}

type CatalogRow struct {
	ID, Region, Language, Short string
}

type EraRow struct {
	ID, Catalog, Name, EnglishName string
}

type SetRow struct {
	ID, Catalog, Region         string
	Name, EnglishName           string
	EraID, EraName, Type        string
	Code, PrintedCode           string
	PrintedTotal, ActualTotal   *int
	CardCount                   int
	Released                    string
	LogoKey, SymbolKey, BackKey *string
}

// SetDetailRow is a set with its links to other sets.
type SetDetailRow struct {
	SetRow
	Links []SetLinkRow
}

type SetLinkRow struct {
	SetID, Catalog, Relation, Direction string
	SameCardCount                       int
	Loaded                              bool // the other set is in this catalog
}

type CardRow struct {
	SetID, ID                  string
	Name, EnglishName          string
	NumberPrinted, NumberShort string
	Rarity, CardType           string
	ImageKey, ThumbKey         *string
}

// CardDetailRow is everything one card's page shows.
type CardDetailRow struct {
	CardRow
	Set                         SetRow
	Subtitle, EnglishSubtitle   string
	Language, Released, Credit  string
	DefaultVariant              string
	HP                          *int
	Types                       []string
	Stage, Subtype, EvolvesFrom string
	Text                        json.RawMessage // CardCorpus's printed text, as it is
	Artists                     []ArtistRow
	Species                     []SpeciesRow
	Variants                    []VariantRow
	Links                       []CardLinkRow
	Foil                        *FoilRow
}

type ArtistRow struct{ ID, Name string }

type SpeciesRow struct {
	Dex   int
	Name  string
	Forms []string
}

type VariantRow struct {
	ID, Name, Role                   string
	Finish, Material, Edition, Stamp string
	ErrorState, SerialCode           string
	ImageKey, ThumbKey               *string
}

// CardLinkRow is another print: a counterpart in another catalog, a reprint, a parallel.
type CardLinkRow struct {
	Kind, SetID, CardID, Catalog string
	Differs                      []string
	Card                         *CardRow // nil when that card is not in this catalog
}

type FoilRow struct {
	Look     string
	FrontKey *string
	MaskKey  *string
	EtchKey  *string
}

type WordRow struct {
	Kind, Value, Label, Tier string
	Rank                     *int
}
