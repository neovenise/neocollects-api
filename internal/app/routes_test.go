package app

import (
	"sort"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestTheRouteTableIsTheAPIOfDocsAPIMD(t *testing.T) {
	engine := gin.New()
	Routes(newDocs(engine, false), describedHandlers())

	var got []string
	for _, r := range engine.Routes() {
		got = append(got, r.Method+" "+r.Path)
	}
	sort.Strings(got)
	want := []string{
		"DELETE /v1/me", "DELETE /v1/me/collection/entries/:entryID", "DELETE /v1/me/lists/:listID",
		"DELETE /v1/me/lists/:listID/cards/:catalog/:set/:card",
		"GET /healthz", "GET /v1/cards", "GET /v1/cards/:catalog/:set/:card", "GET /v1/cards/facets",
		"GET /v1/catalog/snapshot", "GET /v1/eras", "GET /v1/me",
		"GET /v1/me/collection/entries", "GET /v1/me/collection/ranking", "GET /v1/me/collection/summary", "GET /v1/me/lists", "GET /v1/regions", "GET /v1/sets",
		"GET /v1/sets/:catalog/:set", "GET /v1/sets/:catalog/:set/cards", "GET /v1/vocabulary",
		"PATCH /v1/me/collection/entries/:entryID", "PATCH /v1/me/lists/:listID",
		"POST /v1/auth/login", "POST /v1/auth/logout", "POST /v1/auth/refresh", "POST /v1/auth/register",
		"POST /v1/me/collection/entries", "POST /v1/me/lists",
		"PUT /v1/me/collection/ranking", "PUT /v1/me/lists/:listID/cards/:catalog/:set/:card", "PUT /v1/me/password",
	}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("routes:\n%s\n\nwant:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}
