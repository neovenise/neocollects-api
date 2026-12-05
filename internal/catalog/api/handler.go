package api

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/neovenise/neocollects-api/internal/catalog"
	"github.com/neovenise/neocollects-api/internal/platform/httpserver"
)

const cacheAge = 5 * time.Minute

type Reader interface {
	Regions(ctx context.Context) ([]catalog.RegionRow, error)
	Eras(ctx context.Context, v catalog.View) ([]catalog.EraRow, error)
	Sets(ctx context.Context, f catalog.SetFilter) ([]catalog.SetRow, error)
	Set(ctx context.Context, id string) (catalog.SetDetailRow, error)
	SetCards(ctx context.Context, setID string) ([]catalog.CardRow, error)
	Card(ctx context.Context, key catalog.CardKey) (catalog.CardDetailRow, error)
	SearchCards(ctx context.Context, f catalog.CardFilter) ([]catalog.CardRow, bool, error)
	Facets(ctx context.Context, v catalog.View) (catalog.Facets, error)
	Vocabulary(ctx context.Context) ([]catalog.WordRow, error)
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

// CheckView rejects an unknown region or a malformed catalog.
func CheckView(c *gin.Context) {
	v := viewOf(c)
	if v.Region != "" && !catalog.Regions[v.Region] {
		httpserver.WriteProblem(c, http.StatusBadRequest, "unsupported_region", "region must be intl, asia, id or cn")
		c.Abort()
		return
	}
	if v.Catalog != "" && !catalog.CatalogID.MatchString(v.Catalog) {
		httpserver.WriteProblem(c, http.StatusBadRequest, "invalid_parameter", "catalog must be an id listed by /v1/regions")
		c.Abort()
	}
}

// viewOf reads the region and catalog of a request.
func viewOf(c *gin.Context) catalog.View {
	return catalog.View{Region: c.Query("region"), Catalog: c.Query("catalog")}
}

// setID joins the path's catalog and set: "french/surging-sparks".
func setID(c *gin.Context) string {
	return c.Param("catalog") + "/" + c.Param("set")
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
