package catalog

import (
	"genericmatch/engine"
	"strings"
	"testing"
)

func TestParseBrand(t *testing.T) {
	tests := []struct{ name, pack, key string }{
		{"Example Tablet", "strip of 10 tablets", "item:20mg|tablet|plain"},
		{"Example Tablet SR", "strip of 10 tablet sr", "item:20mg|tablet|sr"},
		{"Example Tablet SR", "strip of 10 tablets", ""},
		{"Example Capsule", "strip of 10 tablets", ""},
		{"Example Tablet DT", "strip of 10 tablet dt", ""},
		{"Example", "strip of 10 tablets", ""},
		{"Example Tablet", "", ""},
	}
	for _, test := range tests {
		t.Run(test.name+"/"+test.pack, func(t *testing.T) {
			product, err := parseBrand(brandRow{Name: test.name, Pack: test.pack, Composition: "Item (20mg)"})
			if (err != nil) != (test.key == "") || engine.Key(product) != test.key {
				t.Fatalf("key = %q, error = %v; want %q", engine.Key(product), err, test.key)
			}
			if err == nil && product.PackSize != 10 {
				t.Fatalf("pack size = %d, want 10", product.PackSize)
			}
		})
	}
}

func TestLoadBrands(t *testing.T) {
	cases := []string{"Example Tablet", "Missing Tablet"}
	first := `{"name":"Example Tablet","pack_size_label":"strip of 10 tablets","composition":"Item (20mg)","price":100}`
	tests := []struct{ duplicate, issue string }{
		{`{"name":"Example Tablet","pack_size_label":"strip of 20 tablets","composition":"Item (20mg)"},`, ""},
		{`{"name":"Example Tablet","pack_size_label":"strip of 20 tablets","composition":"Item (40mg)"},`, "ambiguous brand catalogue entries"},
	}
	for _, test := range tests {
		rows, err := LoadBrands(strings.NewReader("["+first+","+test.duplicate+first+"]"), cases)
		if err != nil {
			t.Fatal(err)
		}
		got := rows["example tablet"]
		if got.Issue != test.issue || rows["missing tablet"].Issue != "brand absent from catalogue" {
			t.Fatalf("unexpected brand selection: %#v", rows)
		}
		if got.Issue == "" && (got.Product.PackSize != 10 || *got.Product.PricePaise != 100) {
			t.Fatalf("expected first pack and price, got %#v", got.Product)
		}
	}
}

func TestMeasuredBrandPacks(t *testing.T) {
	tests := []struct{ name, pack, composition, key string }{
		{"Example Syrup", "bottle of 60 ml syrup", "Item (20mg/5ml)", "item:20mg/5ml|syrup|plain"},
		{"Example Cream", "tube of 20gm Cream", "Item (1% w/w)", "item:1%w/w|cream|plain"},
	}
	for _, test := range tests {
		product, err := parseBrand(brandRow{Name: test.name, Pack: test.pack, Composition: test.composition})
		if err != nil || engine.Key(product) != test.key || product.PackSize != 0 {
			t.Errorf("parse %q = %#v, %v", test.pack, product, err)
		}
	}
}
