package catalog

type FacetValue struct {
	Value string `json:"value"`
	Count int    `json:"count"`
}

type Facets struct {
	Rarities  []FacetValue `json:"rarities"`
	CardTypes []FacetValue `json:"cardTypes"`
	Types     []FacetValue `json:"types"`
	Stages    []FacetValue `json:"stages"`
	Subtypes  []FacetValue `json:"subtypes"`
}
