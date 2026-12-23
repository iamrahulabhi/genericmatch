package main

import (
	"bytes"
	"strings"
	"testing"
	"time"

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
			count := evaluate(&out, cases, brands, match, nil)
			if count.unsafe != test.unsafe || !strings.Contains(out.String(), test.summary) {
				t.Fatalf("unsafe = %d, output = %q; want %d and %q", count.unsafe, out.String(), test.unsafe, test.summary)
			}
			if strings.Contains(test.summary, "Wrong: 1") && !strings.Contains(out.String(), `"Brand A"`) {
				t.Fatal("wrong row missing from report")
			}
		})
	}
}

func TestMarkdownAccuracyByExpectedTherapyGroup(t *testing.T) {
	rows, groups, err := readTherapyGroups(strings.NewReader(`[
		{"drug_code":"1","generic_name":"Example 20mg Tablet","group":"Group | A"},
		{"drug_code":"2","generic_name":"Other 20mg Tablet","group":"Group B"}
	]`))
	if err != nil || len(rows) != 2 {
		t.Fatalf("catalogue = %v, %v", rows, err)
	}
	base, err := engine.Parse("Example 20mg Tablet")
	if err != nil {
		t.Fatal(err)
	}
	cases := []goldenMatch{
		{Brand: "Found", ExpectedDrugCode: "1"},
		{Brand: "Wrong group prediction", ExpectedDrugCode: "2"},
		{Brand: "Missed", ExpectedDrugCode: "2"},
		{Brand: "Unknown group", ExpectedDrugCode: "3"},
		{Brand: "Abstention"},
	}
	brands := map[string]catalog.Brand{"found": {Product: base}, "wrong group prediction": {Product: base}}
	match := func(product engine.Product) (engine.Result, bool) {
		return engine.Result{DrugCode: "1", GenericProduct: base}, len(product.Ingredients) > 0
	}
	report := evaluate(&bytes.Buffer{}, cases, brands, match, groups).
		markdown(time.Date(2026, time.December, 23, 0, 0, 0, 0, time.UTC), "Fixture")
	for _, row := range []string{
		"# Catalogue matching accuracy — 2026-12-23 (UTC)",
		"| 5 | 2 | 1 | 2 | 0 | 40.00% |",
		"| Group B | 2 | 0 | 1 | 1 | 0 | 0.00% |",
		"| Group &#124; A | 1 | 1 | 0 | 0 | 0 | 100.00% |",
		"| No expected generic | 1 | 1 | 0 | 0 | 0 | 100.00% |",
		"| Unclassified | 1 | 0 | 0 | 1 | 0 | 0.00% |",
	} {
		if !strings.Contains(report, row) {
			t.Errorf("missing %q in report:\n%s", row, report)
		}
	}
}
