package main

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"

	"genericmatch/engine"
	"genericmatch/internal/catalog"
)

func TestCLI(t *testing.T) {
	base := filepath.Join("..", "..", "testdata", "ci")
	args := []string{
		"-brands", filepath.Join(base, "brands.json"),
		"-generics", filepath.Join(base, "janaushadhi.json"),
		"-sources", filepath.Join(base, "sources.json"),
		"eXaMpLe 20 TABLET", "Example 40 Tablet", "Example 20",
	}
	var out bytes.Buffer
	if err := run(args, &out, &out); err != nil {
		t.Fatal(err)
	}
	for _, line := range []string{
		"Brand: Example 20 Tablet", "Composition: Example ingredient (20mg)",
		"Generic: Example ingredient 20mg Tablet", "Drug code: 1",
		"Brand pack price: 2000 paise", "Generic pack price: 1000 paise",
		"Estimated savings per brand pack (15 units): 500 paise",
		"Synthetic brand fixture, retrieval date 2020-01-01", "Synthetic generic fixture, retrieval date unavailable",
	} {
		if !strings.Contains(out.String(), line) {
			t.Errorf("output missing %q:\n%s", line, out.String())
		}
	}
	if strings.Count(out.String(), noMatch) != 2 {
		t.Fatalf("expected two unmatched rows:\n%s", out.String())
	}
}

func TestCLIEmbeddedCatalogue(t *testing.T) {
	var out bytes.Buffer
	if err := run([]string{"Example 20 Tablet", "Example 20 Tablet SR", "Unknown Tablet"}, &out, &out); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"Offline demo catalogue (fictional entries and prices).",
		"Generic: Example ingredient 20mg Tablet",
		"Drug code: 1",
		"Estimated savings per brand pack (15 units): 500 paise",
		"Synthetic brand fixture, retrieval date 2020-01-01",
	} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("output missing %q:\n%s", want, out.String())
		}
	}
	if strings.Count(out.String(), noMatch) != 2 {
		t.Fatalf("expected two unmatched brands:\n%s", out.String())
	}
}

func TestSavingsPerPack(t *testing.T) {
	price := int64(20)
	zero := int64(0)
	tests := []struct {
		name, form, genericPack string
		brandCount, parsedCount int
		genericPrice            *int64
		want                    int64
		ok                      bool
	}{
		{"equal pack", "tablet", "10's", 10, 10, &price, 0, true},
		{"generic pack larger", "tablet", "20", 10, 0, &price, 10, true},
		{"generic pack smaller", "capsule", "5’s", 10, 0, &price, -20, true},
		{"round once", "capsule", "3", 1, 0, &price, 13, true},
		{"volume label", "tablet", "60 ml", 10, 0, &price, 0, false},
		{"pack conflict", "tablet", "10", 10, 5, &price, 0, false},
		{"unknown brand count", "tablet", "10", 0, 0, &price, 0, false},
		{"unknown generic price", "tablet", "10", 10, 0, nil, 0, false},
		{"zero generic price", "tablet", "10", 10, 0, &zero, 0, false},
		{"non-countable form", "syrup", "10", 10, 0, &price, 0, false},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			match := engine.Result{
				GenericPackLabel: test.genericPack, BrandPricePaise: &price, GenericPricePaise: test.genericPrice,
				GenericProduct: engine.Product{PackSize: test.parsedCount},
			}
			got, ok := engine.SavingsPerPack(engine.Product{Form: test.form, PackSize: test.brandCount}, match)
			if got != test.want || ok != test.ok {
				t.Fatalf("savings = %d, %t; want %d, %t", got, ok, test.want, test.ok)
			}
		})
	}
}

func TestCatalogueName(t *testing.T) {
	for input, want := range map[string]string{
		"Augmentin 625": "Augmentin 625 Duo Tablet",
		"augmentin 625": "Augmentin 625 Duo Tablet",
		"Augmentin 62":  "Augmentin 62",
		"Pan 40":        "Pan 40",
	} {
		if got := catalog.CatalogueName(input); got != want {
			t.Errorf("catalogueName(%q) = %q, want %q", input, got, want)
		}
	}
}
