package engine

import (
	"encoding/json"
	"os"
	"slices"
	"testing"
)

var brandQueries = []struct{ query, name string }{
	{"augmntin 625", "Augmentin 625 Duo Tablet"},
	{"pan40", "PAN 40 Tablet"},
	{"dolo650", "Dolo 650 Tablet"},
	{"telma 40", "Telma 40 Tablet"},
	{"aug mentin 625", "Augmentin 625 Duo Tablet"},
	{"dolo65o", "Dolo 650 Tablet"},
}

func TestSearchWithoutSharedTrigrams(t *testing.T) {
	index := NewSearchIndex([]string{"PAN 40 Tablet", "Example Capsule"})
	if got := index.Search("oan", 3); !slices.Equal(got, []Hit{{"PAN 40 Tablet", 1}}) {
		t.Fatalf("Search(oan) = %v, want the one-edit prefix", got)
	}
}

func TestSearchTopThree(t *testing.T) {
	index := NewSearchIndex([]string{
		"Augmentin 625 Duo Tablet", "Augmentin 1g Duo Tablet",
		"PAN 40 Tablet", "PAN 20 Tablet", "Pan D Capsule SR",
		"Dolo 650 Tablet", "Dolo 500 Tablet", "Dolo Drops",
		"Telma 40 Tablet", "Telma 20 Tablet", "Telma H Tablet",
	})
	for _, test := range brandQueries {
		t.Run(test.query, func(t *testing.T) {
			hits := index.Search(test.query, 3)
			if !hasName(hits, test.name) {
				t.Fatalf("Search(%q) = %v, want %q in the top three", test.query, hits, test.name)
			}
		})
	}
}

func TestSearchRanking(t *testing.T) {
	index := NewSearchIndex([]string{"PAN 40 Long Tablet", "Pan 40 Tablet", "pan 40 tablet", "Pam 40", "Pan 41 Tablet"})
	tests := []struct {
		query string
		limit int
		want  []Hit
	}{
		{"  PaN  40  ", 4, []Hit{{"Pan 40 Tablet", 0}, {"PAN 40 Long Tablet", 0}, {"Pam 40", 1}, {"Pan 41 Tablet", 1}}},
		{"pan40", 1, []Hit{{"Pan 40 Tablet", 0}}},
		{"pan40", 0, []Hit{}},
		{"pan40", -1, []Hit{}},
		{"zzzz", 3, []Hit{}},
		{"  ", 3, []Hit{}},
	}
	for _, test := range tests {
		if got := index.Search(test.query, test.limit); !slices.Equal(got, test.want) {
			t.Errorf("Search(%q, %d) = %v, want %v", test.query, test.limit, got, test.want)
		}
	}
}

func TestNormalizeSearch(t *testing.T) {
	for input, want := range map[string]string{
		"  PAN40  ":  "pan 40",
		"pan   40":   "pan 40",
		"Dolo650mg":  "dolo 650 mg",
		"Éxample2.5": "éxample 2.5",
		" 	 ":        "",
	} {
		if got := string(normalizeSearch(input)); got != want {
			t.Errorf("normalizeSearch(%q) = %q, want %q", input, got, want)
		}
	}
}

func BenchmarkSearch(b *testing.B) {
	file, err := os.Open("../data/processed/brands.json")
	if err != nil {
		if os.IsNotExist(err) {
			b.Skip("full brand catalogue is unavailable")
		}
		b.Fatal(err)
	}
	defer file.Close()
	var rows []struct {
		Name string `json:"name"`
	}
	if err := json.NewDecoder(file).Decode(&rows); err != nil {
		b.Fatal(err)
	}
	names := make([]string, 0, len(rows))
	for _, row := range rows {
		names = append(names, row.Name)
	}
	index := NewSearchIndex(names)
	b.Logf("indexed %d distinct names from %d catalogue rows", len(index.names), len(rows))
	for _, test := range brandQueries {
		b.Run(test.query, func(b *testing.B) {
			if got := index.Search(test.query, 3); !hasName(got, test.name) {
				b.Fatalf("Search(%q) = %v, want %q in the top three", test.query, got, test.name)
			}
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				index.Search(test.query, 3)
			}
		})
	}
}

func hasName(hits []Hit, name string) bool {
	for _, hit := range hits {
		if hit.Name == name {
			return true
		}
	}
	return false
}
