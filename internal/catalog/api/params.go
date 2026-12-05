package api

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/neovenise/neocollects-api/internal/catalog"
	"github.com/neovenise/neocollects-api/internal/platform/httpserver"
)

const (
	maxIDs       = 100
	maxTextParam = 100

	maxFilterValues = 30
)

func optionalInt(c *gin.Context, name string) (*int, bool) {
	raw := c.Query(name)
	if raw == "" {
		return nil, true
	}
	n, err := strconv.Atoi(raw)
	if err != nil || n < 0 {
		httpserver.WriteProblem(c, http.StatusBadRequest, "invalid_parameter", name+" must be a non-negative integer")
		return nil, false
	}
	return &n, true
}

func valuesParam(c *gin.Context, name string) ([]string, bool) {
	values := c.QueryArray(name)
	if len(values) > maxFilterValues {
		httpserver.WriteProblem(c, http.StatusBadRequest, "invalid_parameter", name+" has too many values")
		return nil, false
	}
	for _, v := range values {
		if v == "" || len(v) > maxTextParam {
			httpserver.WriteProblem(c, http.StatusBadRequest, "invalid_parameter", name+" must be 1 to 100 characters")
			return nil, false
		}
	}
	return values, true
}

// cardKeys reads ids: comma-separated "french/surging-sparks/001".
func cardKeys(c *gin.Context) ([]catalog.CardKey, bool) {
	raw := c.Query("ids")
	if raw == "" {
		return nil, true
	}
	var keys []catalog.CardKey
	for _, id := range strings.Split(raw, ",") {
		if id = strings.TrimSpace(id); id == "" {
			continue
		}
		set, card, ok := cutLast(id, "/")
		if !ok || !strings.Contains(set, "/") || card == "" {
			httpserver.WriteProblem(c, http.StatusBadRequest, "invalid_parameter", "ids must be like french/surging-sparks/001")
			return nil, false
		}
		keys = append(keys, catalog.CardKey{SetID: set, ID: card})
	}
	if len(keys) > maxIDs {
		httpserver.WriteProblem(c, http.StatusBadRequest, "too_many_ids", "at most "+strconv.Itoa(maxIDs)+" ids")
		return nil, false
	}
	if len(keys) == 0 {
		httpserver.WriteProblem(c, http.StatusBadRequest, "invalid_parameter", "ids is empty")
		return nil, false
	}
	return keys, true
}

func cutLast(s, sep string) (before, after string, found bool) {
	i := strings.LastIndex(s, sep)
	if i < 0 {
		return s, "", false
	}
	return s[:i], s[i+len(sep):], true
}
