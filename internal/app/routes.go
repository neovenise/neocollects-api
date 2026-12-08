package app

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/oaswrap/spec/adapter/ginopenapi"
	"github.com/oaswrap/spec/option"

	"github.com/neovenise/neocollects-api/internal/auth"
	"github.com/neovenise/neocollects-api/internal/catalog"
	catalogapi "github.com/neovenise/neocollects-api/internal/catalog/api"
	"github.com/neovenise/neocollects-api/internal/collection"
	"github.com/neovenise/neocollects-api/internal/lists"
	"github.com/neovenise/neocollects-api/internal/platform/httpserver"
)

type Handlers struct {
	Health     gin.HandlerFunc
	Catalog    *catalogapi.Handler
	Auth       *auth.Handler
	Collection *collection.Handler
	Lists      *lists.Handler
}

// Routes declares every route of the API and describes it for OpenAPI.
func Routes(r ginopenapi.Router, h Handlers) {
	r.GET("/healthz", h.Health).With(
		option.OperationID("getHealth"), option.Summary("Health check"),
		option.Description("Checks that the API and its database answer."),
		option.Tags("system"),
		option.Response(http.StatusOK, new(httpserver.HealthResponse)), problems(http.StatusServiceUnavailable),
	)
	v1 := r.Group("/v1")

	catalogRoutes := v1.Group("", catalogapi.CheckView).With(option.GroupTags("catalog"))
	catalogRoutes.GET("/regions", h.Catalog.Regions).With(
		option.OperationID("listRegions"), option.Summary("List regions"),
		option.Description("Print regions and the CardCorpus catalogs of each."),
		option.Response(http.StatusOK, new(catalogapi.List[catalogapi.Region])), problems(http.StatusInternalServerError),
	)
	catalogRoutes.GET("/eras", h.Catalog.Eras).With(
		option.OperationID("listEras"), option.Summary("List eras"),
		option.Description("Eras of a region, catalog by catalog, newest first."),
		option.Request(new(viewQuery)),
		option.Response(http.StatusOK, new(catalogapi.List[catalogapi.Era])), problems(http.StatusBadRequest, http.StatusInternalServerError),
	)
	catalogRoutes.GET("/sets", h.Catalog.Sets).With(
		option.OperationID("listSets"), option.Summary("List sets"),
		option.Description("Sets of a region, catalog by catalog, newest first."),
		option.Request(new(setsQuery)),
		option.Response(http.StatusOK, new(catalogapi.List[catalogapi.Set])), problems(http.StatusBadRequest, http.StatusInternalServerError),
	)
	catalogRoutes.GET("/sets/:catalog/:set", h.Catalog.Set).With(
		option.OperationID("getSet"), option.Summary("Get a set"),
		option.Description("One set and its links to other sets."),
		option.Request(new(setRequest)),
		option.Response(http.StatusOK, new(catalogapi.SetDetail)), problems(http.StatusBadRequest, http.StatusNotFound, http.StatusInternalServerError),
	)
	catalogRoutes.GET("/sets/:catalog/:set/cards", h.Catalog.SetCards).With(
		option.OperationID("listSetCards"), option.Summary("List set cards"),
		option.Description("Cards of a set, in printed order."),
		option.Request(new(setRequest)),
		option.Response(http.StatusOK, new(catalogapi.List[catalogapi.CardSummary])), problems(http.StatusBadRequest, http.StatusNotFound, http.StatusInternalServerError),
	)
	catalogRoutes.GET("/cards", h.Catalog.SearchCards).With(
		option.OperationID("searchCards"), option.Summary("Search cards"),
		option.Description("Filtered search, one page at a time."),
		option.Request(new(searchQuery)),
		option.Response(http.StatusOK, new(catalogapi.Page[catalogapi.CardSummary])), problems(http.StatusBadRequest, http.StatusInternalServerError),
	)
	catalogRoutes.GET("/cards/facets", h.Catalog.Facets).With(
		option.OperationID("getCardFacets"), option.Summary("Card facets"),
		option.Description("Number of cards per filter value."),
		option.Request(new(viewQuery)),
		option.Response(http.StatusOK, new(catalog.Facets)), problems(http.StatusBadRequest, http.StatusInternalServerError),
	)
	catalogRoutes.GET("/cards/:catalog/:set/:card", h.Catalog.Card).With(
		option.OperationID("getCard"), option.Summary("Get a card"),
		option.Description("One card: its set, variants, printed text, people, other prints and foil."),
		option.Request(new(cardRequest)),
		option.Response(http.StatusOK, new(catalogapi.Card)), problems(http.StatusBadRequest, http.StatusNotFound, http.StatusInternalServerError),
	)
	catalogRoutes.GET("/vocabulary", h.Catalog.Vocabulary).With(
		option.OperationID("listVocabulary"), option.Summary("List vocabulary"),
		option.Description("CardCorpus's words: English labels, rarity tiers and ranks."),
		option.Request(new(vocabularyQuery)),
		option.Response(http.StatusOK, new(catalogapi.List[catalogapi.Word])), problems(http.StatusInternalServerError),
	)
	catalogRoutes.GET("/catalog/snapshot", h.Catalog.Snapshot).With(
		option.OperationID("getCatalogSnapshot"), option.Summary("Get catalog snapshot"),
		option.Description("A region's sets and cards for offline search and the scanner. Compact and gzip-friendly. Answers 304 when If-None-Match is current."),
		option.Request(new(snapshotRequest)),
		option.Response(http.StatusOK, new(catalogapi.Snapshot)), option.Response(http.StatusNotModified, nil),
		problems(http.StatusBadRequest, http.StatusInternalServerError),
	)

	account := v1.Group("/auth").With(option.GroupTags("auth"))
	account.POST("/register", h.Auth.Register).With(
		option.OperationID("register"), option.Summary("Register"),
		option.Description("Create an account with an invite code."),
		option.Request(new(auth.RegisterRequest), option.ContentRequired()),
		option.Response(http.StatusCreated, new(auth.SessionResponse)),
		problems(http.StatusBadRequest, http.StatusForbidden, http.StatusConflict, http.StatusTooManyRequests, http.StatusInternalServerError),
	)
	account.POST("/login", h.Auth.Login).With(
		option.OperationID("login"), option.Summary("Log in"),
		option.Description("Sign in with a username and password."),
		option.Request(new(auth.LoginRequest), option.ContentRequired()),
		option.Response(http.StatusOK, new(auth.SessionResponse)),
		problems(http.StatusBadRequest, http.StatusUnauthorized, http.StatusTooManyRequests, http.StatusInternalServerError),
	)
	account.POST("/refresh", h.Auth.Refresh).With(
		option.OperationID("refreshSession"), option.Summary("Refresh session"),
		option.Description("Swap a refresh token for a new pair."),
		option.Request(new(auth.RefreshTokenRequest), option.ContentRequired()),
		option.Response(http.StatusOK, new(auth.SessionResponse)),
		problems(http.StatusBadRequest, http.StatusUnauthorized, http.StatusInternalServerError),
	)
	account.POST("/logout", h.Auth.Logout).With(
		option.OperationID("logout"), option.Summary("Log out"),
		option.Description("End the session of a refresh token."),
		option.Request(new(auth.RefreshTokenRequest), option.ContentRequired()),
		option.Response(http.StatusNoContent, nil), problems(http.StatusBadRequest, http.StatusInternalServerError),
	)

	me := v1.Group("/me", h.Auth.Required()).With(option.GroupSecurity(bearerAuth))
	me.GET("", h.Auth.Me).With(
		option.OperationID("getMe"), option.Summary("Get my account"), option.Tags("auth"),
		option.Description("The signed-in account."),
		option.Response(http.StatusOK, new(auth.UserResponse)), problems(http.StatusUnauthorized, http.StatusInternalServerError),
	)
	me.PUT("/password", h.Auth.ChangePassword).With(
		option.OperationID("changePassword"), option.Summary("Change password"), option.Tags("auth"),
		option.Description("Set a new password and sign other devices out."),
		option.Request(new(auth.ChangePasswordRequest), option.ContentRequired()),
		option.Response(http.StatusNoContent, nil),
		problems(http.StatusBadRequest, http.StatusUnauthorized, http.StatusForbidden, http.StatusInternalServerError),
	)
	me.DELETE("", h.Auth.DeleteAccount).With(
		option.OperationID("deleteAccount"), option.Summary("Delete account"), option.Tags("auth"),
		option.Description("Delete the account after checking its password."),
		option.Request(new(auth.DeleteAccountRequest), option.ContentRequired()),
		option.Response(http.StatusNoContent, nil),
		problems(http.StatusBadRequest, http.StatusUnauthorized, http.StatusForbidden, http.StatusInternalServerError),
	)

	me.GET("/collection/entries", h.Collection.List).With(
		option.OperationID("listCollectionEntries"), option.Summary("List entries"), option.Tags("collection"),
		option.Description("A page of the collection."),
		option.Request(new(entriesQuery)),
		option.Response(http.StatusOK, new(collection.EntryPage)),
		problems(http.StatusBadRequest, http.StatusUnauthorized, http.StatusInternalServerError),
	)
	me.POST("/collection/entries", h.Collection.Add).With(
		option.OperationID("addCollectionEntry"), option.Summary("Add an entry"), option.Tags("collection"),
		option.Description("Add copies of one variant of a card, in one condition and in a language of its region (by default the card's own variant and language), merging with an identical entry. Answers 201 for a new entry and 200 when merged or replayed. Send an Idempotency-Key to make a retry safe."),
		option.Request(new(idempotencyHeader)), option.Request(new(collection.AddEntryRequest), option.ContentRequired()),
		option.Response(http.StatusCreated, new(collection.Entry)), option.Response(http.StatusOK, new(collection.Entry)),
		problems(http.StatusBadRequest, http.StatusUnauthorized, http.StatusUnprocessableEntity, http.StatusInternalServerError),
	)
	me.PATCH("/collection/entries/:entryID", h.Collection.Update).With(
		option.OperationID("updateCollectionEntry"), option.Summary("Update an entry"), option.Tags("collection"),
		option.Description("Change an entry's quantity, condition, language or variant, merging with an identical entry: the answer then has another id."),
		option.Request(new(entryRequest)), option.Request(new(collection.UpdateEntryRequest), option.ContentRequired()),
		option.Response(http.StatusOK, new(collection.Entry)),
		problems(http.StatusBadRequest, http.StatusUnauthorized, http.StatusNotFound, http.StatusUnprocessableEntity, http.StatusInternalServerError),
	)
	me.DELETE("/collection/entries/:entryID", h.Collection.Remove).With(
		option.OperationID("deleteCollectionEntry"), option.Summary("Delete an entry"), option.Tags("collection"),
		option.Request(new(entryRequest)),
		option.Response(http.StatusNoContent, nil),
		problems(http.StatusUnauthorized, http.StatusNotFound, http.StatusInternalServerError),
	)
	me.GET("/collection/summary", h.Collection.Summary).With(
		option.OperationID("getCollectionSummary"), option.Summary("Get summary"), option.Tags("collection"),
		option.Description("The number of copies, of distinct cards, and of cards owned per set."),
		option.Response(http.StatusOK, new(collection.Summary)), problems(http.StatusUnauthorized, http.StatusInternalServerError),
	)

	me.GET("/collection/ranking", h.Collection.Ranking).With(
		option.OperationID("getCollectionRanking"), option.Summary("Get my card order"), option.Tags("collection"),
		option.Description("The cards the user put in order."),
		option.Response(http.StatusOK, new(collection.Ranking)), problems(http.StatusUnauthorized, http.StatusInternalServerError),
	)
	me.PUT("/collection/ranking", h.Collection.SetRanking).With(
		option.OperationID("setCollectionRanking"), option.Summary("Set my card order"), option.Tags("collection"),
		option.Description("Replace the whole order."),
		option.Request(new(collection.Ranking), option.ContentRequired()),
		option.Response(http.StatusNoContent, nil),
		problems(http.StatusBadRequest, http.StatusUnauthorized, http.StatusUnprocessableEntity, http.StatusInternalServerError),
	)

	me.GET("/lists", h.Lists.List).With(
		option.OperationID("listLists"), option.Summary("List lists"), option.Tags("lists"),
		option.Description("The user's lists."),
		option.Request(new(listsQuery)),
		option.Response(http.StatusOK, new(lists.ListsResponse)), problems(http.StatusUnauthorized, http.StatusInternalServerError),
	)
	me.POST("/lists", h.Lists.Create).With(
		option.OperationID("createList"), option.Summary("Create a list"), option.Tags("lists"),
		option.Request(new(lists.NameRequest), option.ContentRequired()),
		option.Response(http.StatusCreated, new(lists.List)),
		problems(http.StatusBadRequest, http.StatusUnauthorized, http.StatusUnprocessableEntity, http.StatusInternalServerError),
	)
	me.PATCH("/lists/:listID", h.Lists.Rename).With(
		option.OperationID("renameList"), option.Summary("Rename a list"), option.Tags("lists"),
		option.Request(new(listRequest)), option.Request(new(lists.NameRequest), option.ContentRequired()),
		option.Response(http.StatusOK, new(lists.List)),
		problems(http.StatusBadRequest, http.StatusUnauthorized, http.StatusForbidden, http.StatusNotFound, http.StatusUnprocessableEntity, http.StatusInternalServerError),
	)
	me.DELETE("/lists/:listID", h.Lists.Remove).With(
		option.OperationID("deleteList"), option.Summary("Delete a list"), option.Tags("lists"),
		option.Request(new(listRequest)),
		option.Response(http.StatusNoContent, nil),
		problems(http.StatusUnauthorized, http.StatusForbidden, http.StatusNotFound, http.StatusInternalServerError),
	)
	me.PUT("/lists/:listID/cards/:catalog/:set/:card", h.Lists.PutCard).With(
		option.OperationID("putListCard"), option.Summary("Put a card in a list"), option.Tags("lists"),
		option.Description("Without a body, adds the card and leaves an existing quantity alone. With a quantity, sets it."),
		option.Request(new(listCardRequest)), option.Request(new(lists.PutCardRequest)),
		option.Response(http.StatusNoContent, nil),
		problems(http.StatusBadRequest, http.StatusUnauthorized, http.StatusNotFound, http.StatusUnprocessableEntity, http.StatusInternalServerError),
	)
	me.DELETE("/lists/:listID/cards/:catalog/:set/:card", h.Lists.RemoveCard).With(
		option.OperationID("removeListCard"), option.Summary("Remove a card from a list"), option.Tags("lists"),
		option.Request(new(listCardRequest)),
		option.Response(http.StatusNoContent, nil),
		problems(http.StatusUnauthorized, http.StatusNotFound, http.StatusInternalServerError),
	)
}
