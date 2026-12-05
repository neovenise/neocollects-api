package app

import (
	"io"
	"log/slog"
	"net/http"
	"reflect"
	"slices"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/oaswrap/spec/adapter/ginopenapi"
	"github.com/oaswrap/spec/openapi"
	"github.com/oaswrap/spec/option"

	"github.com/neovenise/neocollects-api/internal/auth"
	catalogapi "github.com/neovenise/neocollects-api/internal/catalog/api"
	"github.com/neovenise/neocollects-api/internal/collection"
	"github.com/neovenise/neocollects-api/internal/lists"
	"github.com/neovenise/neocollects-api/internal/platform/httpserver"
)

const bearerAuth = "bearerAuth"

// newDocs wraps a router so that routes are described, and serves /docs when asked.
func newDocs(r gin.IRouter, serve bool) ginopenapi.Generator {
	return ginopenapi.NewRouter(r,
		option.WithOpenAPIVersion("3.1.2"),
		option.WithTitle("NeoCollects API"),
		option.WithVersion("1.0.0"),
		option.WithDescription("Server of the NeoCollects app: Pokémon card catalog, collection and lists. Errors are application/problem+json with a stable `code`."),
		option.WithSecurity(bearerAuth, option.SecurityHTTPBearer("Bearer"), option.SecurityDescription("Access token from /v1/auth/login")),
		option.WithReflectorConfig(option.InterceptDefName(schemaName), option.InterceptProp(requireAlwaysSent)),
		option.WithDisableDocs(!serve),
	)
}

// requireAlwaysSent marks a JSON field required when encoding always writes it:
// no omitempty, and not a pointer (a pointer in a body is an optional input).
func requireAlwaysSent(p openapi.InterceptPropParams) error {
	tag, ok := p.Field.Tag.Lookup("json")
	if !ok || !p.Processed || p.Field.Type.Kind() == reflect.Pointer {
		return nil
	}
	if _, opts, _ := strings.Cut(tag, ","); !slices.Contains(strings.Split(opts, ","), "omitempty") {
		p.ParentSchema.Required = append(p.ParentSchema.Required, p.Name)
	}
	return nil
}

// schemaName names a schema after its Go type: "Set", or "CardSummaryPage" for Page[CardSummary].
func schemaName(t reflect.Type, _ string) string {
	name := t.Name()
	base, args, generic := strings.Cut(name, "[")
	if !generic {
		return name
	}
	arg := strings.TrimSuffix(args, "]")
	arg = arg[strings.LastIndex(arg, ".")+1:]
	return arg + base
}

// WriteOpenAPI writes the OpenAPI document of the routes to a file.
func WriteOpenAPI(path string) error {
	doc := newDocs(gin.New(), false)
	Routes(doc, describedHandlers())
	if err := doc.Validate(); err != nil {
		return err
	}
	return doc.WriteSchemaTo(path)
}

// describedHandlers are handlers without dependencies: routes are only described, never served.
func describedHandlers() Handlers {
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	return Handlers{
		Health:     func(*gin.Context) {},
		Catalog:    catalogapi.NewHandler(nil, catalogapi.NewImageURLs(""), logger),
		Auth:       auth.NewHandler(nil, logger),
		Collection: collection.NewHandler(nil, logger),
		Lists:      lists.NewHandler(nil, logger),
	}
}

// problems describes error answers as problem+json.
func problems(statuses ...int) option.OperationOption {
	return func(cfg *option.OperationConfig) {
		for _, status := range statuses {
			option.Response(status, new(httpserver.Problem),
				option.ContentType("application/problem+json"),
				option.ContentDescription(http.StatusText(status)),
			)(cfg)
		}
	}
}

// Parameters are read by hand in the handlers: these types only describe them.

type viewQuery struct {
	Region  string `query:"region" enum:"intl,asia,id,cn" description:"Print region. International when omitted."`
	Catalog string `query:"catalog" description:"One catalog of the region, listed by /v1/regions: french, english."`
}

type pageQuery struct {
	Limit  int    `query:"limit" minimum:"1" maximum:"200" default:"50"`
	Cursor string `query:"cursor" description:"Opaque cursor from a previous page's nextCursor."`
}

type setsQuery struct {
	viewQuery
	EraID string `query:"eraId"`
}

type setPath struct {
	Catalog string `uri:"catalog" required:"true" description:"french"`
	Set     string `uri:"set" required:"true" description:"surging-sparks"`
}

type setRequest struct {
	setPath
}

type cardRequest struct {
	setPath
	Card string `uri:"card" required:"true" description:"Card id in its set: 001"`
}

type snapshotRequest struct {
	viewQuery
	IfNoneMatch string `header:"If-None-Match"`
}

type searchQuery struct {
	viewQuery
	pageQuery
	Name        string   `query:"name" maxLength:"100" description:"Start of a word of the name or of the English name."`
	ExactName   string   `query:"exactName" maxLength:"100"`
	Query       string   `query:"q" maxLength:"100"`
	Artist      string   `query:"artist" maxLength:"100" description:"Artist id or name."`
	Number      int      `query:"number" minimum:"0"`
	SetSize     int      `query:"setSize" minimum:"0" description:"Printed total, the number after the slash."`
	PrintedCode string   `query:"printedCode" maxLength:"100" description:"The set code printed on the card: SSP FR."`
	Species     int      `query:"species" minimum:"0" description:"National Pokédex number."`
	IDs         string   `query:"ids" description:"Comma-separated card keys like french/surging-sparks/001, at most 100."`
	SetIDs      []string `query:"setId"`
	Rarities    []string `query:"rarity"`
	CardTypes   []string `query:"cardType"`
	Types       []string `query:"type"`
	Stages      []string `query:"stage"`
	Subtypes    []string `query:"subtype"`
}

type vocabularyQuery struct {
	Kinds []string `query:"kind" description:"Only these kinds: rarity, finish, stamp…"`
}

type entriesQuery struct {
	pageQuery
	SetID  string `query:"setId" description:"Only the entries of this set: french/surging-sparks."`
	CardID string `query:"cardId" description:"Only the entries of this card of setId."`
}

type entryRequest struct {
	EntryID string `uri:"entryID" required:"true" format:"uuid"`
}

type idempotencyHeader struct {
	IdempotencyKey string `header:"Idempotency-Key" minLength:"1" maxLength:"128"`
}

type listsQuery struct {
	Include string `query:"include" enum:"cards" description:"Add the cards of each list."`
}

type listRequest struct {
	ListID string `uri:"listID" required:"true" format:"uuid"`
}

type listCardRequest struct {
	listRequest
	cardRequest
}
