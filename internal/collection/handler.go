package collection

import (
	"crypto/sha256"
	"errors"
	"log/slog"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/neovenise/neocollects-api/internal/auth"
	"github.com/neovenise/neocollects-api/internal/platform/httpserver"
)

const (
	maxBody = 4 << 10
)

var conditions = map[string]bool{
	"mint": true, "nearMint": true, "excellent": true, "good": true, "lightPlayed": true, "played": true, "poor": true,
}

// AddEntryRequest is the body of POST /v1/me/collection/entries.
// Without variantId or language, the card's own are used.
type AddEntryRequest struct {
	SetID     string `json:"setId"`
	CardID    string `json:"cardId"`
	VariantID string `json:"variantId,omitempty"`
	Condition string `json:"condition" enum:"mint,nearMint,excellent,good,lightPlayed,played,poor"`
	Language  string `json:"language,omitempty" description:"a language code of the card's region, from GET /v1/regions"`
	Quantity  *int   `json:"quantity" minimum:"1" maximum:"9999" default:"1"`
}

// UpdateEntryRequest is the body of PATCH /v1/me/collection/entries/{entryID}.
type UpdateEntryRequest struct {
	Quantity  *int    `json:"quantity" minimum:"1" maximum:"9999"`
	Condition *string `json:"condition" enum:"mint,nearMint,excellent,good,lightPlayed,played,poor"`
	Language  *string `json:"language" description:"a language code of the card's region, from GET /v1/regions"`
	VariantID *string `json:"variantId" description:"another variant of the same card"`
}

// EntryPage is one page of the user's entries.
type EntryPage struct {
	Items      []Entry `json:"items"`
	NextCursor string  `json:"nextCursor,omitempty"`
}

type Handler struct {
	repo   *Repository
	logger *slog.Logger
}

func NewHandler(repo *Repository, logger *slog.Logger) *Handler {
	return &Handler{repo: repo, logger: logger}
}

// List returns a page of the user's entries.
func (h *Handler) List(c *gin.Context) {
	limit, ok := httpserver.LimitParam(c, httpserver.DefaultPageSize, httpserver.MaxPageSize)
	if !ok {
		return
	}
	offset, ok := httpserver.OffsetParam(c)
	if !ok {
		return
	}
	filter := EntryFilter{SetID: c.Query("setId"), CardID: c.Query("cardId")}
	if filter.CardID != "" && filter.SetID == "" {
		httpserver.WriteProblem(c, http.StatusBadRequest, "invalid_parameter", "cardId needs setId")
		return
	}
	entries, hasMore, err := h.repo.List(c.Request.Context(), userID(c), filter, limit, offset)
	if err != nil {
		h.fail(c, err)
		return
	}
	page := EntryPage{Items: entries}
	if hasMore {
		page.NextCursor = httpserver.EncodeOffsetCursor(offset + limit)
	}
	httpserver.Private(c)
	c.JSON(http.StatusOK, page)
}

// Add puts copies of a card in the collection.
func (h *Handler) Add(c *gin.Context) {
	var req AddEntryRequest
	if !httpserver.ReadJSON(c, &req, maxBody) {
		return
	}
	in := NewEntry{
		SetID: strings.TrimSpace(req.SetID), CardID: strings.TrimSpace(req.CardID), VariantID: strings.TrimSpace(req.VariantID),
		Condition: req.Condition, Language: strings.TrimSpace(req.Language), Quantity: 1,
	}
	if req.Quantity != nil {
		in.Quantity = *req.Quantity
	}
	if in.SetID == "" || in.CardID == "" {
		httpserver.WriteProblem(c, http.StatusUnprocessableEntity, "unknown_card", "setId and cardId are required")
		return
	}
	if !validCondition(c, in.Condition) || !validQuantity(c, in.Quantity) {
		return
	}

	var idem *Idempotency
	if key := c.GetHeader("Idempotency-Key"); key != "" {
		if !validKey(key) {
			httpserver.WriteProblem(c, http.StatusBadRequest, "invalid_idempotency_key", "the key must be 1 to 128 printable ASCII characters")
			return
		}

		sum := sha256.Sum256([]byte(strings.Join([]string{in.SetID, in.CardID, in.VariantID, in.Condition, in.Language, strconv.Itoa(in.Quantity)}, "\x00")))
		idem = &Idempotency{Key: key, RequestHash: sum[:]}
	}

	result, err := h.repo.Add(c.Request.Context(), userID(c), in, idem)
	if err != nil {
		h.fail(c, err)
		return
	}
	status := http.StatusOK
	if result.Created {
		status = http.StatusCreated
	}
	if result.Replayed {
		c.Header("Idempotent-Replayed", "true")
	}
	httpserver.Private(c)
	c.JSON(status, result.Entry)
}

// Update changes an entry's quantity, condition, language or variant.
func (h *Handler) Update(c *gin.Context) {
	entryID := c.Param("entryID")
	if !httpserver.IsUUID(entryID) {
		h.fail(c, ErrEntryNotFound)
		return
	}
	var req UpdateEntryRequest
	if !httpserver.ReadJSON(c, &req, maxBody) {
		return
	}
	if req.Quantity == nil && req.Condition == nil && req.Language == nil && req.VariantID == nil {
		httpserver.WriteProblem(c, http.StatusBadRequest, "invalid_body", "give at least one of quantity, condition, language, variantId")
		return
	}
	patch := Patch{Quantity: req.Quantity, Condition: req.Condition, Language: trimmed(req.Language), VariantID: trimmed(req.VariantID)}
	if req.Quantity != nil && !validQuantity(c, *req.Quantity) {
		return
	}
	if req.Condition != nil && !validCondition(c, *req.Condition) {
		return
	}

	entry, err := h.repo.Update(c.Request.Context(), userID(c), entryID, patch)
	if err != nil {
		h.fail(c, err)
		return
	}
	httpserver.Private(c)
	c.JSON(http.StatusOK, entry)
}

// Remove deletes an entry.
func (h *Handler) Remove(c *gin.Context) {
	entryID := c.Param("entryID")
	if !httpserver.IsUUID(entryID) {
		h.fail(c, ErrEntryNotFound)
		return
	}
	if err := h.repo.Delete(c.Request.Context(), userID(c), entryID); err != nil {
		h.fail(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

// Summary returns the collection's totals and per-set counts.
func (h *Handler) Summary(c *gin.Context) {
	s, err := h.repo.Summary(c.Request.Context(), userID(c))
	if err != nil {
		h.fail(c, err)
		return
	}
	httpserver.Private(c)
	c.JSON(http.StatusOK, s)
}

func userID(c *gin.Context) string { return auth.PrincipalOf(c).UserID }

func validCondition(c *gin.Context, s string) bool {
	if !conditions[s] {
		httpserver.WriteProblem(c, http.StatusUnprocessableEntity, "invalid_condition", "condition must be mint, nearMint, excellent, good, lightPlayed, played or poor")
		return false
	}
	return true
}

func trimmed(s *string) *string {
	if s == nil {
		return nil
	}
	t := strings.TrimSpace(*s)
	return &t
}

func validQuantity(c *gin.Context, n int) bool {
	if n < 1 || n > MaxQuantity {
		httpserver.WriteProblem(c, http.StatusUnprocessableEntity, "invalid_quantity", "quantity must be between 1 and "+strconv.Itoa(MaxQuantity))
		return false
	}
	return true
}

func validKey(s string) bool {
	if len(s) < 1 || len(s) > 128 {
		return false
	}
	for i := 0; i < len(s); i++ {
		if s[i] < 0x21 || s[i] > 0x7e {
			return false
		}
	}
	return true
}

func (h *Handler) fail(c *gin.Context, err error) {
	switch {
	case errors.Is(err, ErrCardNotFound):
		httpserver.WriteProblem(c, http.StatusUnprocessableEntity, "unknown_card", "no card has this setId and cardId")
	case errors.Is(err, ErrVariantNotFound):
		httpserver.WriteProblem(c, http.StatusUnprocessableEntity, "unknown_variant", "the card has no variant with this id")
	case errors.Is(err, ErrLanguageNotInRegion):
		httpserver.WriteProblem(c, http.StatusUnprocessableEntity, "invalid_language", "language must be one of the card's region, see GET /v1/regions")
	case errors.Is(err, ErrEntryNotFound):
		httpserver.WriteProblem(c, http.StatusNotFound, "entry_not_found", "")
	case errors.Is(err, ErrQuantityTooLarge):
		httpserver.WriteProblem(c, http.StatusUnprocessableEntity, "quantity_too_large", "the total would go over "+strconv.Itoa(MaxQuantity))
	case errors.Is(err, ErrKeyReused):
		httpserver.WriteProblem(c, http.StatusUnprocessableEntity, "idempotency_key_reused", "this key was used for a different request")
	default:
		h.logger.Error("collection: unexpected error", "error", err, "route", c.FullPath())
		httpserver.WriteProblem(c, http.StatusInternalServerError, "internal_error", "")
	}
}
