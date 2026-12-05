package catalog

type SetFilter struct {
	View
	EraID string
}

// CardKey names a card: its set ("french/surging-sparks") and its id in the set.
type CardKey struct{ SetID, ID string }

type CardFilter struct {
	View
	Keys        []CardKey
	SetIDs      []string
	Number      *int
	SetSize     *int   // printed total, "/191"
	PrintedCode string // the set code printed on the card, "SSP FR"
	Name        string // a word of the name starts with it
	ExactName   string
	Query       string
	Rarities    []string
	CardTypes   []string
	Types       []string
	Stages      []string
	Subtypes    []string
	Artist      string
	Species     *int
	Limit       int
	Offset      int
}
