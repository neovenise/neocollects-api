package catalog

// DefaultRegion is listed when a request names none.
const DefaultRegion = "intl"

// Regions and Languages mirror the rows seeded by the migrations.
var (
	Regions   = map[string]bool{"intl": true, "asia": true, "cn": true}
	Languages = map[string]bool{
		"FR": true, "EN": true, "DE": true, "ES": true, "IT": true, "PT": true,
		"JA": true, "KO": true, "ZH-TW": true, "TH": true, "ID": true, "ZH-CN": true,
	}
)

// View chooses the region listed and the language of names.
type View struct {
	Region   string // empty: DefaultRegion
	Language string // empty: each card's reference language
}

// ListedRegion returns the region to list.
func (v View) ListedRegion() string {
	if v.Region == "" {
		return DefaultRegion
	}
	return v.Region
}

type RegionRow struct {
	Code      string
	Name      string
	Languages []LanguageRow
}

type LanguageRow struct {
	Code string
	Name string
}
