package api

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/neovenise/neocollects-api/internal/catalog"
	"github.com/neovenise/neocollects-api/internal/platform/httpserver"
)

// SearchCards returns a page of cards matching the filters.
func (h *Handler) SearchCards(c *gin.Context) {
	filter := catalog.CardFilter{View: viewOf(c), Name: c.Query("name"), ExactName: c.Query("exactName"), Query: c.Query("q"),
		Artist: strings.TrimSpace(c.Query("artist")), PrintedCode: strings.TrimSpace(c.Query("printedCode"))}
	for _, text := range []string{filter.Name, filter.ExactName, filter.Query, filter.Artist, filter.PrintedCode} {
		if len(text) > maxTextParam {
			httpserver.WriteProblem(c, http.StatusBadRequest, "invalid_parameter", "a text parameter is too long")
			return
		}
	}

	var ok bool
	for _, n := range []struct {
		name string
		into **int
	}{{"number", &filter.Number}, {"setSize", &filter.SetSize}, {"species", &filter.Species}} {
		if *n.into, ok = optionalInt(c, n.name); !ok {
			return
		}
	}
	if filter.Keys, ok = cardKeys(c); !ok {
		return
	}
	for _, f := range []struct {
		name string
		into *[]string
	}{
		{"setId", &filter.SetIDs}, {"rarity", &filter.Rarities}, {"cardType", &filter.CardTypes}, {"type", &filter.Types},
		{"stage", &filter.Stages}, {"subtype", &filter.Subtypes},
	} {
		if *f.into, ok = valuesParam(c, f.name); !ok {
			return
		}
	}
	if filter.Limit, ok = httpserver.LimitParam(c, httpserver.DefaultPageSize, httpserver.MaxPageSize); !ok {
		return
	}
	if filter.Offset, ok = httpserver.OffsetParam(c); !ok {
		return
	}

	cards, hasMore, err := h.reader.SearchCards(c.Request.Context(), filter)
	if err != nil {
		h.fail(c, err)
		return
	}
	page := Page[CardSummary]{Items: h.cardSummaries(cards)}
	if hasMore {
		next := httpserver.EncodeOffsetCursor(filter.Offset + filter.Limit)
		page.NextCursor = &next
	}
	httpserver.WriteCachedJSON(c, page, cacheAge)
}

// Facets counts the region's cards by filter value.
func (h *Handler) Facets(c *gin.Context) {
	facets, err := h.reader.Facets(c.Request.Context(), viewOf(c))
	if err != nil {
		h.fail(c, err)
		return
	}
	httpserver.WriteCachedJSON(c, facets, cacheAge)
}
