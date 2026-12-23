package catalog

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
)

func TestNPPAComparison(t *testing.T) {
	// S.O. 1575(E), rows 569, 573, 705, 733 and 766.
	entries := `{"source_date":"2026-03-25","source_url":"https://nppa.gov.in/order","entries":[
		{"formulation":"Paracetamol","strength":"Tablet 650mg","unit":"1 Tablet","ceiling_price_paise":205},
		{"formulation":"Paracetamol","strength":"Tablet 500mg","unit":"1 Tablet","ceiling_price_paise":93},
		{"formulation":"Telmisartan","strength":"Tablet 40mg","unit":"1 Tablet","ceiling_price_paise":692},
		{"formulation":"Tramadol","strength":"Capsule 50mg","unit":"1 Capsule","ceiling_price_paise":493},
		{"formulation":"Zolpidem","strength":"Tablet 5mg","unit":"1 Tablet","ceiling_price_paise":636},
		{"formulation":"Zolpidem","strength":"Tablet 10mg","unit":"10 Tablets","ceiling_price_paise":8720},
		{"formulation":"Tramadol","strength":"Tablet 50mg","unit":"1 Tablet","ceiling_price_paise":993},
		{"formulation":"Tramadol","strength":"Tablet 50mg","unit":"1 Tablet","ceiling_price_paise":992}
	]}`
	tests := []struct {
		name, composition, pack string
		price, want             int64
	}{
		{"Example 650 Tablet", "Paracetamol (650mg)", "strip of 10 tablets", 2051, 205},
		{"Example 500 Tablet", "Paracetamol (0.5g)", "strip of 15 tablets", 1396, 93},
		{"Example 40 Tablet", "Telmisartan (40mg)", "strip of 30 tablets", 20761, 692},
		{"Example 50 Capsule", "Tramadol (50mg)", "strip of 10 capsules", 4931, 493},
		{"Example 5 Tablet", "Zolpidem (5mg)", "strip of 10 tablets", 6361, 636},
		{"Equal Tablet", "Paracetamol (650mg)", "strip of 10 tablets", 2050, 0},
		{"Below Tablet", "Paracetamol (650mg)", "strip of 10 tablets", 2049, 0},
		{"Other Strength Tablet", "Paracetamol (750mg)", "strip of 10 tablets", 8000, 0},
		{"Other Form Capsule", "Paracetamol (650mg)", "strip of 10 capsules", 8000, 0},
		{"Other Release Tablet SR", "Paracetamol (650mg)", "strip of 10 tablet sr", 8000, 0},
		{"No Price Tablet", "Paracetamol (650mg)", "strip of 10 tablets", 0, 0},
		{"Unknown Pack Tablet", "Paracetamol (650mg)", "box of tablets", 8000, 0},
		{"Pack Ceiling Tablet", "Zolpidem (10mg)", "strip of 10 tablets", 9000, 0},
		{"Conflicting Tablet", "Tramadol (50mg)", "strip of 10 tablets", 20000, 0},
	}
	rows := make([]BrandRow, 0, len(tests))
	for _, test := range tests {
		rows = append(rows, BrandRow{Name: test.name, Composition: test.composition, Pack: test.pack, Price: &test.price})
	}
	brands, err := json.Marshal(rows)
	if err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	err = BuildIndexWithCeilings(&out, bytes.NewReader(brands), strings.NewReader("[]"),
		strings.NewReader(`{"brands":{"publisher":"Fixture brands","download_date":"2026-04-01"}}`), strings.NewReader(entries))
	if err != nil {
		t.Fatal(err)
	}
	index, err := LoadIndex(&out)
	if err != nil {
		t.Fatal(err)
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			result := index.Match(test.name)
			if result.Matched {
				t.Fatal("ceiling lookup created a generic match")
			}
			alert := result.Ceiling
			if test.want == 0 && alert != nil ||
				test.want != 0 && (alert == nil || alert.Paise != test.want || alert.SourceDate != "2026-03-25") {
				t.Fatalf("ceiling alert = %+v, expected %d paise", alert, test.want)
			}
			if alert != nil && (result.BrandPricePaise == nil || *result.BrandPricePaise != test.price ||
				result.BrandPack != test.pack || result.BrandPriceSource == nil || result.BrandPriceSource.DownloadDate != "2026-04-01") {
				t.Fatalf("ceiling comparison is missing the branded price basis: %+v", result)
			}
		})
	}
}
