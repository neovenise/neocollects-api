package collection

import (
	"errors"
	"time"
)

const MaxQuantity = 9999

const idempotencyTTL = 24 * time.Hour

var (
	ErrCardNotFound = errors.New("collection: card not found")

	ErrVariantNotFound = errors.New("collection: variant not found")

	ErrLanguageNotInRegion = errors.New("collection: language not printed in the card's region")

	ErrEntryNotFound = errors.New("collection: entry not found")

	ErrQuantityTooLarge = errors.New("collection: quantity too large")

	ErrKeyReused = errors.New("collection: idempotency key reused for another request")
)

// Entry is a number of copies of one variant, in one condition and language.
type Entry struct {
	ID        string    `json:"id"`
	SetID     string    `json:"setId"`
	CardID    string    `json:"cardId"`
	VariantID string    `json:"variantId"`
	Condition string    `json:"condition"`
	Language  string    `json:"language"`
	Quantity  int       `json:"quantity"`
	AddedAt   time.Time `json:"addedAt"`
}

// RankedCard names a card of an order, whatever its variants.
type RankedCard struct {
	SetID  string `json:"setId"`
	CardID string `json:"cardId"`
}

// NewEntry is a copy to add; an empty variant or language takes the card's.
type NewEntry struct {
	SetID     string
	CardID    string
	VariantID string
	Condition string
	Language  string
	Quantity  int
}

type Patch struct {
	Quantity  *int
	Condition *string
	Language  *string
	VariantID *string
}

type Idempotency struct {
	Key         string
	RequestHash []byte
}

type AddResult struct {
	Entry    Entry
	Created  bool
	Replayed bool
}

// EntryFilter narrows a listing to a set, or to one card of it.
type EntryFilter struct {
	SetID  string
	CardID string
}

type Summary struct {
	TotalQuantity int        `json:"totalQuantity"`
	DistinctCards int        `json:"distinctCards"`
	Sets          []SetCount `json:"sets"`
}

type SetCount struct {
	SetID      string `json:"setId"`
	OwnedCount int    `json:"ownedCount"`
}
