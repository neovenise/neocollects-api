package api

import (
	"time"

	"github.com/neovenise/neocollects-api/internal/catalog"
)

type Block struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type Region struct {
	Code      string   `json:"code"`
	Languages []string `json:"languages"`
}

type Set struct {
	ID            string   `json:"id"`
	Code          string   `json:"code"`
	Name          string   `json:"name"`
	BlockID       string   `json:"blockId"`
	BlockName     string   `json:"blockName"`
	OfficialCount int      `json:"officialCount"`
	TotalCount    int      `json:"totalCount"`
	ReleaseDate   *string  `json:"releaseDate,omitempty"`
	Region        string   `json:"region"`
	Languages     []string `json:"languages"`
	LogoURL       *string  `json:"logoUrl,omitempty"`
	SymbolURL     *string  `json:"symbolUrl,omitempty"`
}

type CardSummary struct {
	ID       string  `json:"id"`
	LocalID  string  `json:"localId"`
	Name     string  `json:"name"`
	Rarity   string  `json:"rarity"`
	ImageURL *string `json:"imageUrl,omitempty"`
	ThumbURL *string `json:"thumbUrl,omitempty"`
	SetID    string  `json:"setId"`
}

type Card struct {
	CardSummary
	Set Set `json:"set"`

	Illustrator    string     `json:"illustrator,omitempty"`
	PriceCents     *int       `json:"priceCents,omitempty"`
	PriceCurrency  *string    `json:"priceCurrency,omitempty"`
	PriceUpdatedAt *time.Time `json:"priceUpdatedAt,omitempty"`

	PriceAverages *PriceAverages `json:"priceAverages,omitempty"`
}

type PriceAverages struct {
	Day   *int `json:"day,omitempty"`
	Week  *int `json:"week,omitempty"`
	Month *int `json:"month,omitempty"`
}

type Foil struct {
	Look     string  `json:"look"`
	FrontURL string  `json:"frontUrl"`
	MaskURL  string  `json:"maskUrl"`
	EtchURL  *string `json:"etchUrl,omitempty"`
}

type PricePoint struct {
	Date  string `json:"date"`
	Cents int    `json:"cents"`
}

type List[T any] struct {
	Items []T `json:"items"`
}

type Page[T any] struct {
	Items      []T     `json:"items"`
	NextCursor *string `json:"nextCursor"`
}

func (h *Handler) toSet(s catalog.SetRow) Set {
	out := Set{
		ID: s.ID, Code: s.Code, Name: s.Name, BlockID: s.BlockID, BlockName: s.BlockName,
		OfficialCount: s.OfficialCount, TotalCount: s.TotalCount,
		LogoURL: h.urls.SetLogo(s), SymbolURL: h.urls.SetSymbol(s),
		Region: s.Region, Languages: append([]string{}, s.Languages...),
	}
	if s.ReleaseDate != nil {
		date := s.ReleaseDate.Format(time.DateOnly)
		out.ReleaseDate = &date
	}
	return out
}

func (h *Handler) cardSummary(c catalog.CardRow) CardSummary {
	image, thumb := h.urls.Card(c)
	return CardSummary{
		ID: c.ID, LocalID: c.LocalID, Name: c.Name, Rarity: c.Rarity, ImageURL: image, ThumbURL: thumb, SetID: c.SetID,
	}
}

func (h *Handler) cardSummaries(cards []catalog.CardRow) []CardSummary {
	out := make([]CardSummary, 0, len(cards))
	for _, c := range cards {
		out = append(out, h.cardSummary(c))
	}
	return out
}
