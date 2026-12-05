package api

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/neovenise/neocollects-api/internal/catalog"
	"github.com/neovenise/neocollects-api/internal/platform/httpserver"
)

const snapshotTTL = 10 * time.Minute

type SnapshotSet struct {
	ID           string `json:"id"`
	Catalog      string `json:"catalog"`
	Code         string `json:"code,omitempty"`
	PrintedCode  string `json:"printedCode,omitempty"`
	Name         string `json:"name"`
	EraName      string `json:"eraName,omitempty"`
	PrintedTotal *int   `json:"printedTotal,omitempty"`
	CardCount    int    `json:"cardCount"`
}

type Snapshot struct {
	Sets     []SnapshotSet `json:"sets"`
	Rarities []string      `json:"rarities"`
	Cards    [][6]any      `json:"cards" description:"One array per card: [index into sets, id, number, name, englishName (empty when the same), index into rarities]."`
}

type builtSnapshot struct {
	plain, gzipped []byte
	etag           string
	builtAt        time.Time
}

// One snapshot per region and catalog asked for.
type snapshotCache struct {
	mu    sync.Mutex
	built map[catalog.View]*builtSnapshot
}

func buildSnapshot(sets []catalog.SnapshotSet, cards []catalog.SnapshotCard, now time.Time) (*builtSnapshot, error) {
	out := Snapshot{Sets: make([]SnapshotSet, 0, len(sets)), Rarities: []string{}, Cards: make([][6]any, 0, len(cards))}
	setIndex := make(map[string]int, len(sets))
	for i, s := range sets {
		setIndex[s.ID] = i
		out.Sets = append(out.Sets, SnapshotSet{ID: s.ID, Catalog: s.Catalog, Code: s.Code, PrintedCode: s.PrintedCode,
			Name: s.Name, EraName: s.EraName, PrintedTotal: s.PrintedTotal, CardCount: s.CardCount})
	}
	rarityIndex := map[string]int{}
	for _, c := range cards {
		idx, ok := setIndex[c.SetID]
		if !ok {
			continue
		}
		r, seen := rarityIndex[c.Rarity]
		if !seen {
			r = len(out.Rarities)
			rarityIndex[c.Rarity] = r
			out.Rarities = append(out.Rarities, c.Rarity)
		}
		out.Cards = append(out.Cards, [6]any{idx, c.ID, c.Number, c.Name, c.EnglishName, r})
	}

	plain, err := json.Marshal(out)
	if err != nil {
		return nil, err
	}
	var zipped bytes.Buffer
	zw := gzip.NewWriter(&zipped)
	if _, err := zw.Write(plain); err != nil {
		return nil, err
	}
	if err := zw.Close(); err != nil {
		return nil, err
	}
	sum := sha256.Sum256(plain)
	return &builtSnapshot{plain: plain, gzipped: zipped.Bytes(), etag: `"` + hex.EncodeToString(sum[:16]) + `"`, builtAt: now}, nil
}

// Snapshot returns a region's sets and cards for offline search and the scanner.
func (h *Handler) Snapshot(c *gin.Context) {
	built, err := h.currentSnapshot(c)
	if err != nil {
		h.fail(c, err)
		return
	}

	c.Header("ETag", built.etag)
	c.Header("Cache-Control", "public, max-age=600")
	c.Header("Vary", "Accept-Encoding")
	if httpserver.ETagMatches(c.GetHeader("If-None-Match"), built.etag) {
		c.Status(http.StatusNotModified)
		return
	}
	if acceptsGzip(c.GetHeader("Accept-Encoding")) {
		c.Header("Content-Encoding", "gzip")
		c.Data(http.StatusOK, "application/json; charset=utf-8", built.gzipped)
		return
	}
	c.Data(http.StatusOK, "application/json; charset=utf-8", built.plain)
}

func (h *Handler) currentSnapshot(c *gin.Context) (*builtSnapshot, error) {
	h.snapshots.mu.Lock()
	defer h.snapshots.mu.Unlock()

	v := viewOf(c)
	v.Region = v.ListedRegion()
	if b := h.snapshots.built[v]; b != nil && h.now().Sub(b.builtAt) < snapshotTTL {
		return b, nil
	}
	sets, cards, err := h.reader.Snapshot(c.Request.Context(), v)
	if err != nil {
		return nil, err
	}
	built, err := buildSnapshot(sets, cards, h.now())
	if err != nil {
		return nil, err
	}
	if h.snapshots.built == nil {
		h.snapshots.built = map[catalog.View]*builtSnapshot{}
	}
	h.snapshots.built[v] = built
	return built, nil
}

func acceptsGzip(header string) bool {
	for _, part := range strings.Split(header, ",") {
		coding := strings.TrimSpace(strings.SplitN(part, ";", 2)[0])
		if strings.EqualFold(coding, "gzip") && !strings.Contains(part, "q=0") {
			return true
		}
	}
	return false
}
