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
	Region string `query:"region" enum:"intl,asia,cn" description:"Print region. International when omitted."`
	Lang   string `query:"lang" description:"Language code listed by /v1/regions."`
}

type pageQuery struct {
	Limit  int    `query:"limit" minimum:"1" maximum:"200" default:"50"`
	Cursor string `query:"cursor" description:"Opaque cursor from a previous page's nextCursor."`
}

type setsQuery struct {
	viewQuery
	BlockID       string `query:"blockId"`
	OfficialCount int    `query:"officialCount" minimum:"0"`
}

type setRequest struct {
	viewQuery
	SetID string `uri:"setId" required:"true"`
}

type cardRequest struct {
	viewQuery
	CardID string `uri:"cardId" required:"true"`
}

type snapshotRequest struct {
	viewQuery
	IfNoneMatch string `header:"If-None-Match"`
}

type priceHistoryRequest struct {
	viewQuery
	CardID string `uri:"cardId" required:"true"`
	From   string `query:"from" format:"date"`
	To     string `query:"to" format:"date"`
}

type searchQuery struct {
	viewQuery
	pageQuery
	Name            string   `query:"name" maxLength:"100" description:"Part of the name."`
	ExactName       string   `query:"exactName" maxLength:"100"`
	Query           string   `query:"q" maxLength:"100"`
	Illustrator     string   `query:"illustrator" maxLength:"100"`
	Number          int      `query:"number" minimum:"0"`
	SetSize         int      `query:"setSize" minimum:"0"`
	IDs             string   `query:"ids" description:"Comma-separated card ids, at most 100."`
	SetIDs          []string `query:"setId"`
	Rarities        []string `query:"rarity"`
	Categories      []string `query:"category"`
	Types           []string `query:"type"`
	Stages          []string `query:"stage"`
	TrainerTypes    []string `query:"trainerType"`
	RegulationMarks []string `query:"regulationMark"`
}

type entriesQuery struct {
	pageQuery
	SetID string `query:"setId" description:"Only the entries of this set."`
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
	CardID string `uri:"cardID" required:"true"`
}
