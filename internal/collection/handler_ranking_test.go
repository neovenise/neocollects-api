package collection

import (
	"net/http"
	"strings"
	"testing"
)

const rankingPath = "/v1/me/collection/ranking"

func ranking(cards ...cardKey) string {
	items := make([]string, len(cards))
	for i, c := range cards {
		items[i] = `{"setId":"` + c.set + `","cardId":"` + c.id + `"}`
	}
	return `{"items":[` + strings.Join(items, ",") + `]}`
}

func (a *api) savedRanking(token string) string {
	a.t.Helper()
	rec := a.call(token, "GET", rankingPath, "")
	if rec.Code != http.StatusOK {
		a.t.Fatalf("GET ranking = %d %s", rec.Code, rec.Body.String())
	}
	return rec.Body.String()
}

func TestTheOrderIsSavedAndReplacedAsAWhole(t *testing.T) {
	a := newAPI(t)
	if got := a.savedRanking(a.ann); got != `{"items":[]}` {
		t.Errorf("before anything = %s", got)
	}
	for _, order := range []string{ranking(gamma, alpha, delta), ranking(delta, gamma), ranking()} {
		if rec := a.call(a.ann, "PUT", rankingPath, order); rec.Code != http.StatusNoContent {
			t.Fatalf("PUT %s = %d %s", order, rec.Code, rec.Body.String())
		}
		if got := a.savedRanking(a.ann); got != order {
			t.Errorf("saved %s, read %s", order, got)
		}
	}
}

func TestEachAccountHasItsOwnOrder(t *testing.T) {
	a := newAPI(t)
	a.call(a.ann, "PUT", rankingPath, ranking(alpha, beta))
	a.call(a.bob, "PUT", rankingPath, ranking(gamma))

	if ann, bob := a.savedRanking(a.ann), a.savedRanking(a.bob); ann != ranking(alpha, beta) || bob != ranking(gamma) {
		t.Errorf("ann reads %s, bob reads %s", ann, bob)
	}
}

func TestARefusedOrderKeepsTheSavedOne(t *testing.T) {
	a := newAPI(t)
	a.call(a.ann, "PUT", rankingPath, ranking(alpha, beta))
	cases := []struct {
		body, code string
		status     int
	}{
		{ranking(gamma, cardKey{"zzfr/one", "404"}), "unknown_card", http.StatusUnprocessableEntity},
		{ranking(gamma, gamma), "invalid_ranking", http.StatusUnprocessableEntity},
		{`{}`, "invalid_body", http.StatusBadRequest},
	}
	for _, c := range cases {
		rec := a.call(a.ann, "PUT", rankingPath, c.body)
		if rec.Code != c.status || decodeObject(t, rec)["code"] != c.code {
			t.Errorf("PUT %s = %d %s, want %d %s", c.body, rec.Code, rec.Body.String(), c.status, c.code)
		}
		if got := a.savedRanking(a.ann); got != ranking(alpha, beta) {
			t.Errorf("after %s the order is %s", c.body, got)
		}
	}
}
