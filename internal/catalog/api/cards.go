package api

import (
	"encoding/json"

	"github.com/gin-gonic/gin"
	"github.com/neovenise/neocollects-api/internal/catalog"
	"github.com/neovenise/neocollects-api/internal/platform/httpserver"
)

// Card returns one card: its set, variants, text, people and other prints.
func (h *Handler) Card(c *gin.Context) {
	d, err := h.reader.Card(c.Request.Context(), catalog.CardKey{SetID: setID(c), ID: c.Param("card")})
	if err != nil {
		h.notFoundOr(c, err, "card_not_found")
		return
	}
	out := Card{
		CardSummary: h.cardSummary(d.CardRow), Set: h.toSet(d.Set), Subtitle: d.Subtitle, EnglishSubtitle: d.EnglishSubtitle,
		Language: d.Language, Released: d.Released, Credit: d.Credit, DefaultVariant: d.DefaultVariant, HP: d.HP,
		Types: append([]string{}, d.Types...), Stage: d.Stage, Subtype: d.Subtype, EvolvesFrom: d.EvolvesFrom,
		Artists: make([]Artist, 0, len(d.Artists)), Species: make([]Species, 0, len(d.Species)),
		Variants: make([]Variant, 0, len(d.Variants)), Links: make([]CardLink, 0, len(d.Links)),
	}
	// The printed text goes out as CardCorpus wrote it.
	if len(d.Text) > 0 {
		if err := json.Unmarshal(d.Text, &out.Text); err != nil {
			h.fail(c, err)
			return
		}
	}
	for _, a := range d.Artists {
		out.Artists = append(out.Artists, Artist{ID: a.ID, Name: a.Name})
	}
	for _, s := range d.Species {
		out.Species = append(out.Species, Species{Dex: s.Dex, Name: s.Name, Forms: append([]string{}, s.Forms...)})
	}
	for _, v := range d.Variants {
		out.Variants = append(out.Variants, Variant{ID: v.ID, Name: v.Name, Role: v.Role, Finish: v.Finish, Material: v.Material,
			Edition: v.Edition, Stamp: v.Stamp, ErrorState: v.ErrorState, SerialCode: v.SerialCode,
			ImageURL: h.urls.Of(v.ImageKey), ThumbURL: h.urls.Of(v.ThumbKey)})
	}
	for _, l := range d.Links {
		link := CardLink{Kind: l.Kind, SetID: l.SetID, CardID: l.CardID, Catalog: l.Catalog, Differs: append([]string{}, l.Differs...)}
		if l.Card != nil {
			other := h.cardSummary(*l.Card)
			link.Card = &other
		}
		out.Links = append(out.Links, link)
	}
	// A foil needs both its pictures.
	if f := d.Foil; f != nil {
		front, mask := h.urls.Of(f.FrontKey), h.urls.Of(f.MaskKey)
		if front != nil && mask != nil {
			out.Foil = &Foil{Look: f.Look, FrontURL: *front, MaskURL: *mask, EtchURL: h.urls.Of(f.EtchKey)}
		}
	}
	httpserver.WriteCachedJSON(c, out, cacheAge)
}
