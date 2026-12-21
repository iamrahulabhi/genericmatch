package catalog

import (
	"testing"

	"genericmatch/engine"
)

func TestVerifiedBrandNormalizations(t *testing.T) {
	tests := []struct{ name, composition, pack, key string }{
		{"Glyciphage Tablet", "Metformin (500mg)", "strip of 20 tablets", "metformin_hydrochloride:500mg|tablet|plain"},
		{"Glyciphage 250 Tablet", "Metformin (250mg)", "strip of 10 tablets", "metformin_hydrochloride:250mg|tablet|plain"},
		{"Concor COR 2.5 Tablet", "Bisoprolol (2.5mg)", "strip of 10 tablets", "bisoprolol_fumarate:2.5mg|tablet|plain"},
		{"Envas 2.5 Tablet", "Enalapril (2.5mg)", "strip of 15 tablets", "enalapril_maleate:2.5mg|tablet|plain"},
		{"Other Metformin Tablet", "Metformin (500mg)", "strip of 20 tablets", "metformin:500mg|tablet|plain"},
		{"Glyciphage Tablet", "Metformin (250mg)", "strip of 20 tablets", "metformin:250mg|tablet|plain"},
		{"Glyciphage Tablet", "Metformin (500mcg)", "strip of 20 tablets", "metformin:0.5mg|tablet|plain"},
		{"Glyciphage Tablet SR", "Metformin (500mg)", "strip of 20 tablet sr", "metformin:500mg|tablet|sr"},
		{"Glyciphage Tablet", "Metformin (500mg) + Glimepiride (2mg)", "strip of 20 tablets", "glimepiride:2mg+metformin:500mg|tablet|plain"},
	}
	for _, test := range tests {
		t.Run(test.name+"/"+test.composition, func(t *testing.T) {
			product, err := parseBrand(BrandRow{Name: test.name, Composition: test.composition, Pack: test.pack})
			if err != nil {
				t.Fatal(err)
			}
			if key := engine.Key(product); key != test.key {
				t.Errorf("key = %q, want %q", key, test.key)
			}
		})
	}
}
