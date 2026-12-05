package catalog

type SnapshotSet struct {
	ID, Catalog, Code, PrintedCode string
	Name, EraName                  string
	PrintedTotal                   *int
	CardCount                      int
}

type SnapshotCard struct {
	SetID, ID, Number, Name, EnglishName, Rarity string
}
