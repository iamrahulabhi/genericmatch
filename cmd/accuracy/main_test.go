package main

import (
	"bytes"
	"strings"
	"testing"

	"genericmatch/engine"
	"genericmatch/internal/catalog"
)

func TestEvaluate(t *testing.T) {
	base := engine.Product{Ingredients: []engine.Ingredient{{Name: "item", Strength: 20, Unit: "mg"}}, Form: "tablet", Release: "plain"}
	differentStrength := base
	differentStrength.Ingredients = []engine.Ingredient{{Name: "item", Strength: 40, Unit: "mg"}}
	differentForm := base
	differentForm.Form = "capsule"
	tests := []struct {
		name, expected, code, summary string
		product                       engine.Product
		unsafe                        int
	}{
		{"exact", "39", "39", "Correct: 1 | Wrong: 0 | Missed: 0", base, 0},
		{"abstention", "", "", "Correct: 1 | Wrong: 0 | Missed: 0", base, 0},
		{"miss", "39", "", "Correct: 0 | Wrong: 0 | Missed: 1", base, 0},
		{"wrong code", "39", "40", "Correct: 0 | Wrong: 1 | Missed: 0", base, 0},
		{"unexpected match", "", "40", "Correct: 0 | Wrong: 1 | Missed: 0", base, 0},
		{"unsafe strength", "39", "39", "Correct: 0 | Wrong: 1 | Missed: 0", differentStrength, 1},
		{"unsafe form", "39", "39", "Correct: 0 | Wrong: 1 | Missed: 0", differentForm, 1},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			var out bytes.Buffer
			cases := []goldenMatch{{Brand: "Brand A", ExpectedDrugCode: test.expected}}
			brands := map[string]catalog.Brand{"brand a": {Product: base}}
			match := func(engine.Product) (engine.Result, bool) {
				return engine.Result{DrugCode: test.code, GenericProduct: test.product}, test.code != ""
			}
			count := evaluate(&out, cases, brands, match)
			if count.unsafe != test.unsafe || !strings.Contains(out.String(), test.summary) {
				t.Fatalf("unsafe = %d, output = %q; want %d and %q", count.unsafe, out.String(), test.unsafe, test.summary)
			}
			if strings.Contains(test.summary, "Wrong: 1") && !strings.Contains(out.String(), `"Brand A"`) {
				t.Fatal("wrong row missing from report")
			}
		})
	}
}
