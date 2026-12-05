package api

import (
	"slices"

	"github.com/gin-gonic/gin"
	"github.com/neovenise/neocollects-api/internal/catalog"
	"github.com/neovenise/neocollects-api/internal/platform/httpserver"
)

// Regions returns the regions and their catalogs.
func (h *Handler) Regions(c *gin.Context) {
	regions, err := h.reader.Regions(c.Request.Context())
	if err != nil {
		h.fail(c, err)
		return
	}
	out := make([]Region, 0, len(regions))
	for _, r := range regions {
		region := Region{Code: r.Code, Catalogs: make([]Catalog, 0, len(r.Catalogs)), Languages: r.Languages}
		if region.Languages == nil {
			region.Languages = []string{}
		}
		for _, k := range r.Catalogs {
			region.Catalogs = append(region.Catalogs, Catalog{ID: k.ID, Language: k.Language, Short: k.Short})
		}
		out = append(out, region)
	}
	httpserver.WriteCachedJSON(c, List[Region]{Items: out}, cacheAge)
}

// Eras returns a region's eras, newest first.
func (h *Handler) Eras(c *gin.Context) {
	eras, err := h.reader.Eras(c.Request.Context(), viewOf(c))
	if err != nil {
		h.fail(c, err)
		return
	}
	out := make([]Era, 0, len(eras))
	for _, e := range eras {
		out = append(out, Era{ID: e.ID, Catalog: e.Catalog, Name: e.Name, EnglishName: e.EnglishName})
	}
	httpserver.WriteCachedJSON(c, List[Era]{Items: out}, cacheAge)
}

// Sets returns a region's sets, newest first.
func (h *Handler) Sets(c *gin.Context) {
	sets, err := h.reader.Sets(c.Request.Context(), catalog.SetFilter{View: viewOf(c), EraID: c.Query("eraId")})
	if err != nil {
		h.fail(c, err)
		return
	}
	out := make([]Set, 0, len(sets))
	for _, s := range sets {
		out = append(out, h.toSet(s))
	}
	httpserver.WriteCachedJSON(c, List[Set]{Items: out}, cacheAge)
}

// Set returns one set and its links to other sets.
func (h *Handler) Set(c *gin.Context) {
	s, err := h.reader.Set(c.Request.Context(), setID(c))
	if err != nil {
		h.notFoundOr(c, err, "set_not_found")
		return
	}
	out := SetDetail{Set: h.toSet(s.SetRow), Links: make([]SetLink, 0, len(s.Links))}
	for _, l := range s.Links {
		out.Links = append(out.Links, SetLink{SetID: l.SetID, Catalog: l.Catalog, Relation: l.Relation,
			Direction: l.Direction, SameCardCount: l.SameCardCount, Loaded: l.Loaded})
	}
	httpserver.WriteCachedJSON(c, out, cacheAge)
}

// SetCards returns every card of a set in printed order.
func (h *Handler) SetCards(c *gin.Context) {
	cards, err := h.reader.SetCards(c.Request.Context(), setID(c))
	if err != nil {
		h.notFoundOr(c, err, "set_not_found")
		return
	}
	httpserver.WriteCachedJSON(c, List[CardSummary]{Items: h.cardSummaries(cards)}, cacheAge)
}

// Vocabulary returns CardCorpus's words: labels and rarity order, optionally of some kinds.
func (h *Handler) Vocabulary(c *gin.Context) {
	kinds, ok := valuesParam(c, "kind")
	if !ok {
		return
	}
	words, err := h.reader.Vocabulary(c.Request.Context())
	if err != nil {
		h.fail(c, err)
		return
	}
	out := make([]Word, 0, len(words))
	for _, w := range words {
		if len(kinds) > 0 && !slices.Contains(kinds, w.Kind) {
			continue
		}
		out = append(out, Word{Kind: w.Kind, Value: w.Value, Label: w.Label, Tier: w.Tier, Rank: w.Rank})
	}
	httpserver.WriteCachedJSON(c, List[Word]{Items: out}, cacheAge)
}
