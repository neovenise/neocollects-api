package api

import "github.com/neovenise/neocollects-api/internal/catalog"

type Region struct {
	Code      string    `json:"code" enum:"intl,asia,id,cn"`
	Catalogs  []Catalog `json:"catalogs"`
	Languages []string  `json:"languages" description:"Print languages of the region, for a copy in the collection: fr, en, it…"`
}

type Catalog struct {
	ID       string `json:"id" description:"CardCorpus catalog: french, english, japanese, zh-hans."`
	Language string `json:"language" description:"BCP 47 language of its cards: fr, ja, zh-Hans."`
	Short    string `json:"short" description:"Short label: FR, JP."`
}

type Era struct {
	ID          string `json:"id"`
	Catalog     string `json:"catalog"`
	Name        string `json:"name"`
	EnglishName string `json:"englishName"`
}

type Set struct {
	ID           string  `json:"id" description:"catalog/slug: french/surging-sparks."`
	Catalog      string  `json:"catalog"`
	Region       string  `json:"region"`
	Name         string  `json:"name"`
	EnglishName  string  `json:"englishName"`
	EraID        string  `json:"eraId,omitempty"`
	EraName      string  `json:"eraName,omitempty"`
	Type         string  `json:"type" description:"Vocabulary setType: expansion, special_expansion, promo…"`
	Code         string  `json:"code,omitempty" description:"Short code: SSP."`
	PrintedCode  string  `json:"printedCode,omitempty" description:"The code printed on the cards: SSP FR."`
	PrintedTotal *int    `json:"printedTotal,omitempty" description:"The number after the slash: 191."`
	ActualTotal  *int    `json:"actualTotal,omitempty"`
	CardCount    int     `json:"cardCount"`
	Released     string  `json:"released,omitempty" description:"1999, 1999-06 or 1999-06-16."`
	LogoURL      *string `json:"logoUrl,omitempty"`
	SymbolURL    *string `json:"symbolUrl,omitempty"`
	BackURL      *string `json:"backUrl,omitempty"`
}

type SetDetail struct {
	Set
	Links []SetLink `json:"links"`
}

type SetLink struct {
	SetID         string `json:"setId"`
	Catalog       string `json:"catalog"`
	Relation      string `json:"relation" description:"Vocabulary setLink: equivalent, merged_into, subset_of…"`
	Direction     string `json:"direction"`
	SameCardCount int    `json:"sameCardCount"`
	Loaded        bool   `json:"loaded" description:"The other set is in this catalog."`
}

type CardSummary struct {
	SetID         string  `json:"setId"`
	ID            string  `json:"id" description:"Unique in its set."`
	Name          string  `json:"name"`
	EnglishName   string  `json:"englishName"`
	NumberPrinted string  `json:"numberPrinted,omitempty" description:"As printed: 001/191."`
	Number        string  `json:"number" description:"Short number: 001."`
	Rarity        string  `json:"rarity,omitempty" description:"Vocabulary rarity, in English."`
	CardType      string  `json:"cardType,omitempty" description:"pokemon, trainer or energy."`
	ImageURL      *string `json:"imageUrl,omitempty"`
	ThumbURL      *string `json:"thumbUrl,omitempty"`
}

type Card struct {
	CardSummary
	Set             Set            `json:"set"`
	Subtitle        string         `json:"subtitle,omitempty"`
	EnglishSubtitle string         `json:"englishSubtitle,omitempty"`
	Language        string         `json:"language"`
	Released        string         `json:"released,omitempty"`
	Credit          string         `json:"credit,omitempty" description:"The illustrator line as printed."`
	DefaultVariant  string         `json:"defaultVariant"`
	HP              *int           `json:"hp,omitempty"`
	Types           []string       `json:"types"`
	Stage           string         `json:"stage,omitempty"`
	Subtype         string         `json:"subtype,omitempty"`
	EvolvesFrom     string         `json:"evolvesFrom,omitempty"`
	Text            map[string]any `json:"text,omitempty" description:"CardCorpus's printed text (attacks, abilities, rules), as it is."`
	Artists         []Artist       `json:"artists"`
	Species         []Species      `json:"species"`
	Variants        []Variant      `json:"variants"`
	Links           []CardLink     `json:"links"`
	Foil            *Foil          `json:"foil,omitempty"`
}

type Artist struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type Species struct {
	Dex   int      `json:"dex"`
	Name  string   `json:"name" description:"In the card's language, else in English."`
	Forms []string `json:"forms"`
}

type Variant struct {
	ID         string  `json:"id" description:"Unique in its card: non-holo, reverse-holo."`
	Name       string  `json:"name"`
	Role       string  `json:"role" description:"standard, parallel…"`
	Finish     string  `json:"finish,omitempty"`
	Material   string  `json:"material,omitempty"`
	Edition    string  `json:"edition,omitempty"`
	Stamp      string  `json:"stamp,omitempty"`
	ErrorState string  `json:"errorState,omitempty"`
	SerialCode string  `json:"serialCode,omitempty"`
	ImageURL   *string `json:"imageUrl,omitempty" description:"Its own picture, else the card's."`
	ThumbURL   *string `json:"thumbUrl,omitempty"`
}

type CardLink struct {
	Kind    string       `json:"kind" enum:"counterpart,reprint_of,reprint,parallel"`
	SetID   string       `json:"setId"`
	CardID  string       `json:"cardId"`
	Catalog string       `json:"catalog"`
	Differs []string     `json:"differs" description:"What differs from this card (vocabulary differs)."`
	Card    *CardSummary `json:"card,omitempty" description:"The other card, when it is in this catalog."`
}

type Foil struct {
	Look     string  `json:"look"`
	FrontURL string  `json:"frontUrl"`
	MaskURL  string  `json:"maskUrl"`
	EtchURL  *string `json:"etchUrl,omitempty"`
}

type Word struct {
	Kind  string `json:"kind" description:"rarity, rarityTier, finish, stamp…"`
	Value string `json:"value"`
	Label string `json:"label"`
	Tier  string `json:"tier,omitempty"`
	Rank  *int   `json:"rank,omitempty" description:"Rarity order: higher is rarer."`
}

type List[T any] struct {
	Items []T `json:"items"`
}

type Page[T any] struct {
	Items      []T     `json:"items"`
	NextCursor *string `json:"nextCursor"`
}

func (h *Handler) toSet(s catalog.SetRow) Set {
	return Set{
		ID: s.ID, Catalog: s.Catalog, Region: s.Region, Name: s.Name, EnglishName: s.EnglishName,
		EraID: s.EraID, EraName: s.EraName, Type: s.Type, Code: s.Code, PrintedCode: s.PrintedCode,
		PrintedTotal: s.PrintedTotal, ActualTotal: s.ActualTotal, CardCount: s.CardCount, Released: s.Released,
		LogoURL: h.urls.Of(s.LogoKey), SymbolURL: h.urls.Of(s.SymbolKey), BackURL: h.urls.Of(s.BackKey),
	}
}

func (h *Handler) cardSummary(c catalog.CardRow) CardSummary {
	return CardSummary{
		SetID: c.SetID, ID: c.ID, Name: c.Name, EnglishName: c.EnglishName, NumberPrinted: c.NumberPrinted,
		Number: c.NumberShort, Rarity: c.Rarity, CardType: c.CardType, ImageURL: h.urls.Of(c.ImageKey), ThumbURL: h.urls.Of(c.ThumbKey),
	}
}

func (h *Handler) cardSummaries(cards []catalog.CardRow) []CardSummary {
	out := make([]CardSummary, 0, len(cards))
	for _, c := range cards {
		out = append(out, h.cardSummary(c))
	}
	return out
}
