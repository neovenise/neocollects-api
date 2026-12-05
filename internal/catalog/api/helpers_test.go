package api

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/neovenise/neocollects-api/internal/catalog"
)

type fakeReader struct {
	regions   []catalog.RegionRow
	eras      []catalog.EraRow
	sets      []catalog.SetRow
	set       catalog.SetDetailRow
	cards     []catalog.CardRow
	detail    catalog.CardDetailRow
	hasMore   bool
	facets    catalog.Facets
	words     []catalog.WordRow
	snapSets  []catalog.SnapshotSet
	snapCards []catalog.SnapshotCard
	snapCalls int
	notFound  bool

	view       catalog.View
	setFilter  catalog.SetFilter
	cardFilter catalog.CardFilter
	setID      string
	key        catalog.CardKey
}

func (f *fakeReader) result() error {
	if f.notFound {
		return catalog.ErrNotFound
	}
	return nil
}

func (f *fakeReader) Regions(context.Context) ([]catalog.RegionRow, error) { return f.regions, nil }

func (f *fakeReader) Eras(_ context.Context, v catalog.View) ([]catalog.EraRow, error) {
	f.view = v
	return f.eras, nil
}

func (f *fakeReader) Sets(_ context.Context, sf catalog.SetFilter) ([]catalog.SetRow, error) {
	f.setFilter = sf
	return f.sets, nil
}

func (f *fakeReader) Set(_ context.Context, id string) (catalog.SetDetailRow, error) {
	f.setID = id
	return f.set, f.result()
}

func (f *fakeReader) SetCards(_ context.Context, id string) ([]catalog.CardRow, error) {
	f.setID = id
	return f.cards, f.result()
}

func (f *fakeReader) Card(_ context.Context, key catalog.CardKey) (catalog.CardDetailRow, error) {
	f.key = key
	return f.detail, f.result()
}

func (f *fakeReader) SearchCards(_ context.Context, cf catalog.CardFilter) ([]catalog.CardRow, bool, error) {
	f.cardFilter = cf
	return f.cards, f.hasMore, nil
}

func (f *fakeReader) Facets(_ context.Context, v catalog.View) (catalog.Facets, error) {
	f.view = v
	return f.facets, nil
}

func (f *fakeReader) Vocabulary(context.Context) ([]catalog.WordRow, error) { return f.words, nil }

func (f *fakeReader) Snapshot(_ context.Context, v catalog.View) ([]catalog.SnapshotSet, []catalog.SnapshotCard, error) {
	f.view = v
	f.snapCalls++
	return f.snapSets, f.snapCards, nil
}

// serve routes one request through the catalog's routes, as the app wires them.
func serve(t *testing.T, reader *fakeReader, method, target string, header ...string) *httptest.ResponseRecorder {
	t.Helper()
	gin.SetMode(gin.TestMode)
	h := NewHandler(reader, NewImageURLs("https://img.test"), slog.New(slog.NewTextHandler(io.Discard, nil)))
	r := gin.New()
	g := r.Group("/v1", CheckView)
	g.GET("/regions", h.Regions)
	g.GET("/eras", h.Eras)
	g.GET("/sets", h.Sets)
	g.GET("/sets/:catalog/:set", h.Set)
	g.GET("/sets/:catalog/:set/cards", h.SetCards)
	g.GET("/cards", h.SearchCards)
	g.GET("/cards/facets", h.Facets)
	g.GET("/cards/:catalog/:set/:card", h.Card)
	g.GET("/vocabulary", h.Vocabulary)
	g.GET("/catalog/snapshot", h.Snapshot)
	req := httptest.NewRequest(method, target, nil)
	for i := 0; i+1 < len(header); i += 2 {
		req.Header.Set(header[i], header[i+1])
	}
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	return rec
}

func decode[T any](t *testing.T, rec *httptest.ResponseRecorder) T {
	t.Helper()
	var v T
	if err := json.Unmarshal(rec.Body.Bytes(), &v); err != nil {
		t.Fatalf("decode %q: %v", rec.Body.String(), err)
	}
	return v
}

func problemCode(t *testing.T, rec *httptest.ResponseRecorder, status int) string {
	t.Helper()
	if rec.Code != status {
		t.Fatalf("status %d, want %d: %s", rec.Code, status, rec.Body.String())
	}
	return decode[struct {
		Code string `json:"code"`
	}](t, rec).Code
}

func ptr[T any](v T) *T { return &v }
