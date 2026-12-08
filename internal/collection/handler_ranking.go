package collection

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/neovenise/neocollects-api/internal/platform/httpserver"
)

// MaxRanked bounds an order, as lists are bounded.
const MaxRanked = 5000

const maxRankingBody = 512 << 10

// Ranking is the body of GET and PUT /v1/me/collection/ranking.
type Ranking struct {
	Items []RankedCard `json:"items" maxItems:"5000" description:"the ordered cards, first one first"`
}

// Ranking returns the order the user gave to their cards.
func (h *Handler) Ranking(c *gin.Context) {
	cards, err := h.repo.Ranking(c.Request.Context(), userID(c))
	if err != nil {
		h.fail(c, err)
		return
	}
	httpserver.Private(c)
	c.JSON(http.StatusOK, Ranking{Items: cards})
}

// SetRanking replaces that order; an empty list clears it.
func (h *Handler) SetRanking(c *gin.Context) {
	var req Ranking
	if !httpserver.ReadJSON(c, &req, maxRankingBody) {
		return
	}
	// A missing field must not silently clear the order.
	if req.Items == nil {
		httpserver.WriteProblem(c, http.StatusBadRequest, "invalid_body", "items is required")
		return
	}
	if len(req.Items) > MaxRanked {
		httpserver.WriteProblem(c, http.StatusUnprocessableEntity, "invalid_ranking", "at most "+strconv.Itoa(MaxRanked)+" cards")
		return
	}
	seen := make(map[RankedCard]bool, len(req.Items))
	for _, card := range req.Items {
		if seen[card] {
			httpserver.WriteProblem(c, http.StatusUnprocessableEntity, "invalid_ranking", "a card is there twice")
			return
		}
		seen[card] = true
	}
	if err := h.repo.SetRanking(c.Request.Context(), userID(c), req.Items); err != nil {
		h.fail(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}
