package catalog

import "testing"

func TestSearchName(t *testing.T) {
	tests := []struct{ in, want string }{
		{"Dracaufeu-ex", "dracaufeu ex"},
		{"DRACAUFEU ex", "dracaufeu ex"},
		{"Ékaïser", "ekaiser"},
		{"Goupix d'Alola V", "goupix d alola v"},
		{"  Mew  ", "mew"},
		{"Florizarre et Vipélierre GX", "florizarre et vipelierre gx"},
		{"", ""},
		{"---", ""},
		{"ガブリアス", "ガブリアス"},
		{"피카츄", "피카츄"},
	}
	for _, tt := range tests {
		if got := SearchName(tt.in); got != tt.want {
			t.Errorf("SearchName(%q) = %q, want %q", tt.in, got, tt.want)
		}
	}
}
