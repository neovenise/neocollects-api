package api

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/neovenise/neocollects-api/internal/catalog"
	"github.com/neovenise/neocollects-api/internal/platform/httpserver"
)

const cacheAge = 5 * time.Minute

type Reader interface {
	Regions(ctx context.Context) ([]catalog.RegionRow, error)
	Blocks(ctx context.Context, v catalog.View) ([]catalog.BlockRow, error)
	Sets(ctx context.Context, f catalog.SetFilter) ([]catalog.SetRow, error)
	Set(ctx context.Context, id string, v catalog.View) (catalog.SetRow, error)
	SetCards(ctx context.Context, setID string, v catalog.View) ([]catalog.CardRow, error)
	Card(ctx context.Context, id string, v catalog.View) (catalog.CardDetailRow, error)
	Foil(ctx context.Context, cardID string) (catalog.FoilRow, error)
	PriceHistory(ctx context.Context, cardID string, from, to *string) ([]catalog.PricePointRow, error)
	SearchCards(ctx context.Context, f catalog.CardFilter) ([]catalog.CardRow, bool, error)
	Facets(ctx context.Context, v catalog.View) (catalog.Facets, error)
	Snapshot(ctx context.Context, v catalog.View) ([]catalog.SnapshotSet, []catalog.SnapshotCard, error)
}

type Handler struct {
	reader    Reader
	urls      ImageURLs
	logger    *slog.Logger
	snapshots snapshotCache

	now func() time.Time
}

func NewHandler(reader Reader, urls ImageURLs, logger *slog.Logger) *Handler {
	return &Handler{reader: reader, urls: urls, logger: logger, now: time.Now}
}

// CheckView rejects an unknown region or language.
func CheckView(c *gin.Context) {
	v := viewOf(c)
	if v.Region != "" && !catalog.Regions[v.Region] {
		httpserver.WriteProblem(c, http.StatusBadRequest, "unsupported_region", "region must be intl, asia or cn")
		c.Abort()
		return
	}
	if v.Language != "" && !catalog.Languages[v.Language] {
		httpserver.WriteProblem(c, http.StatusBadRequest, "unsupported_language", "unknown language: see /v1/regions")
		c.Abort()
	}
}

// viewOf reads the region and language of a request.
func viewOf(c *gin.Context) catalog.View {
	return catalog.View{Region: c.Query("region"), Language: strings.ToUpper(c.Query("lang"))}
}

func (h *Handler) notFoundOr(c *gin.Context, err error, code string) {
	if errors.Is(err, catalog.ErrNotFound) {
		httpserver.WriteProblem(c, http.StatusNotFound, code, "")
		return
	}
	h.fail(c, err)
}

func (h *Handler) fail(c *gin.Context, err error) {
	if c.Request.Context().Err() != nil {
		return
	}
	h.logger.Error("catalog request failed", "route", c.FullPath(), "error", err)
	httpserver.WriteProblem(c, http.StatusInternalServerError, "internal_error", "")
}
