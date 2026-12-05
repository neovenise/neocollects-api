package catalog

import "regexp"

// DefaultRegion is listed when a request names none.
const DefaultRegion = "intl"

// Regions mirrors the rows seeded by the migration.
var Regions = map[string]bool{"intl": true, "asia": true, "id": true, "cn": true}

// CatalogID is the shape of a CardCorpus catalog id: french, zh-hans.
var CatalogID = regexp.MustCompile(`^[a-z]+(-[a-z]+)*$`)

// View chooses the region listed, and optionally one of its catalogs.
type View struct {
	Region  string // empty: DefaultRegion
	Catalog string // empty: every catalog of the region
}

// ListedRegion returns the region to list.
func (v View) ListedRegion() string {
	if v.Region == "" {
		return DefaultRegion
	}
	return v.Region
}
