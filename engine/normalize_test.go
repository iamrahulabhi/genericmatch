package engine

import (
	"math"
	"strings"
	"testing"
)

func TestNormalizeIngredientSynonyms(t *testing.T) {
	tests := []struct{ variant, canonical string }{
		{"acetaminophen", "paracetamol"},
		{"adrenaline", "epinephrine"},
		{"albuterol", "salbutamol"},
		{"amoxycillin", "amoxicillin"},
		{"cefalexin", "cephalexin"},
		{"cefazoline", "cefazolin"},
		{"cefradine", "cephradine"},
		{"ciclosporin", "cyclosporine"},
		{"clavulanate potassium", "clavulanic acid"},
		{"dothiepin", "dosulepin"},
		{"frusemide", "furosemide"},
		{"glyburide", "glibenclamide"},
		{"hydroxycarbamide", "hydroxyurea"},
		{"lignocaine", "lidocaine"},
		{"mesalazine", "mesalamine"},
		{"methyl ergometrine", "methylergometrine"},
		{"noradrenaline", "norepinephrine"},
		{"phenobarbitone", "phenobarbital"},
		{"potassium clavulanate", "clavulanic acid"},
		{"rifampicin", "rifampin"},
		{"simeticone", "simethicone"},
		{"sulphacetamide", "sulfacetamide"},
		{"sulphadiazine", "sulfadiazine"},
		{"sulphadimidine", "sulfamethazine"},
		{"sulphadoxine", "sulfadoxine"},
		{"sulphaguanidine", "sulfaguanidine"},
		{"sulphamerazine", "sulfamerazine"},
		{"sulphamethizole", "sulfamethizole"},
		{"sulphamethoxazole", "sulfamethoxazole"},
		{"sulphasalazine", "sulfasalazine"},
		{"thiopentone", "thiopental"},
		{"torsemide", "torasemide"},
	}
	if len(tests) != len(ingredientSynonyms) {
		t.Fatalf("%d cases for %d aliases", len(tests), len(ingredientSynonyms))
	}
	for _, test := range tests {
		t.Run(test.variant, func(t *testing.T) {
			label := " \t" + strings.ReplaceAll(strings.ToUpper(test.variant), " ", "  \n") + " "
			if got := NormalizeIngredientName(label); got != test.canonical {
				t.Fatalf("normalized name = %q, want %q", got, test.canonical)
			}
			if got := NormalizeIngredientName(test.canonical); got != test.canonical {
				t.Fatalf("canonical name changed to %q", got)
			}
			wantKey := strings.ReplaceAll(test.canonical, " ", "_") + ":125mg|tablet|plain"
			if test.canonical == "clavulanic acid" {
				wantKey = ""
			}
			product := Product{Ingredients: []Ingredient{{label, 125, "mg"}}, Form: "tablet", Release: "plain"}
			if got := Key(product); got != wantKey {
				t.Fatalf("key = %q, want %q", got, wantKey)
			}
		})
	}
}

func TestNormalizeStrength(t *testing.T) {
	tests := []struct {
		unit   string
		value  float64
		wanted string
	}{
		{"g", 0.5, "500mg"}, {"g", 2, "2000mg"}, {"g", 0.000003, "0.003mg"},
		{"mcg", 25, "0.025mg"}, {"mcg", 500, "0.5mg"}, {"mcg", 2500, "2.5mg"},
		{"µg", 1, "0.001mg"}, {"μg", 1000, "1mg"}, {"mg", 0.025, "0.025mg"},
		{"MG", 0.3, "0.3mg"}, {"IU", 5000, "5000iu"}, {"ml", 2, "2ml"},
		{"mg/5ml", 120, "120mg/5ml"}, {"mg/ml", 24, "24mg/ml"},
		{"g / 05.00 ML", 0.12, "120mg/5ml"}, {"mcg/0.50ml", 50, "0.05mg/0.5ml"},
		{"mg/1.0ml", 2, "2mg/ml"}, {"mg/02.50g", 2, "2mg/2.5g"},
		{"mg/g", 5, "5mg/g"}, {"iu/ml", 40, "40iu/ml"},
		{"% W / W", 0.05, "0.05%w/w"}, {"%w/v", 1, "1%w/v"}, {"%v/v", 2, "2%v/v"},
		{"", 1, ""}, {"unknown", 1, ""}, {"mg/0.0ml", 1, ""}, {"mg/-5ml", 1, ""},
		{"%", 1, ""}, {"%v/w", 1, ""}, {"mg", 0, ""}, {"mg", -1, ""},
		{"mg", math.NaN(), ""}, {"mg", math.Inf(1), ""},
	}
	for _, test := range tests {
		if got := normalizeStrength(test.value, test.unit); got != test.wanted {
			t.Errorf("normalizeStrength(%v, %q) = %q, want %q", test.value, test.unit, got, test.wanted)
		}
	}
}

func TestCatalogueKey(t *testing.T) {
	amoxicillin := Ingredient{"amoxycillin", 0.5, "g"}
	clavulanic := Ingredient{"  Clavulanic  Acid ", 125, "mg"}
	tests := []struct {
		name string
		p    Product
		want string
	}{
		{"sorted combination", Product{[]Ingredient{clavulanic, amoxicillin}, " Tablet ", " Plain ", 10, nil}, "amoxicillin:500mg+clavulanic_acid:125mg|tablet|plain"},
		{"order and pack size independent", Product{[]Ingredient{amoxicillin, clavulanic}, "tablet", "plain", 15, nil}, "amoxicillin:500mg+clavulanic_acid:125mg|tablet|plain"},
		{"release in key", Product{[]Ingredient{amoxicillin}, "capsule", "ER", 0, nil}, "amoxicillin:500mg|capsule|er"},
		{"canonical name prefix", Product{[]Ingredient{{"Example-A", 1, "mg"}, {"Example", 2, "mg"}}, "tablet", "plain", 0, nil}, "example:2mg+example-a:1mg|tablet|plain"},
		{"concentration in key", Product{[]Ingredient{{"Example", 24, "mg/ml"}}, "syrup", "plain", 0, nil}, "example:24mg/ml|syrup|plain"},
		{"different concentration denominator retained", Product{[]Ingredient{{"Example", 120, "mg/5ml"}}, "syrup", "plain", 0, nil}, "example:120mg/5ml|syrup|plain"},
		{"missing ingredients", Product{Form: "tablet", Release: "plain"}, ""},
		{"missing form", Product{Ingredients: []Ingredient{amoxicillin}, Release: "plain"}, ""},
		{"generic other form", Product{[]Ingredient{amoxicillin}, "other", "plain", 0, nil}, ""},
		{"missing release", Product{Ingredients: []Ingredient{amoxicillin}, Form: "tablet"}, ""},
		{"unknown release", Product{[]Ingredient{amoxicillin}, "tablet", "delayed", 0, nil}, ""},
		{"canonical ingredient repeats", Product{[]Ingredient{amoxicillin, {"Amoxicillin", 500, "mg"}}, "tablet", "plain", 0, nil}, ""},
		{"name containing key delimiter", Product{[]Ingredient{{"Example+other", 1, "mg"}}, "tablet", "plain", 0, nil}, ""},
		{"name missing", Product{[]Ingredient{{"", 1, "mg"}}, "tablet", "plain", 0, nil}, ""},
		{"missing strength", Product{[]Ingredient{{"Example", 0, "mg"}}, "tablet", "plain", 0, nil}, ""},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := Key(test.p); got != test.want {
				t.Fatalf("key = %q, want %q", got, test.want)
			}
		})
	}
}

func TestCatalogueKeyAcceptance(t *testing.T) {
	tests := []struct {
		name, left, right, leftKey, rightKey string
	}{
		{
			"Augmentin 625 Duo and explicitly labelled PMBI composition",
			"Amoxycillin (500mg) + Clavulanic Acid (125mg) Tablet",
			"Amoxycillin + Clavulanic acid (500 mg + 125 mg) Tablets IP 6's",
			"amoxicillin:500mg+clavulanic_acid:125mg|tablet|plain",
			"amoxicillin:500mg+clavulanic_acid:125mg|tablet|plain",
		},
		{
			"raw PMBI code 39 leaves the strength basis unspecified",
			"Amoxycillin (500mg) + Clavulanic Acid (125mg) Tablet",
			"Amoxycillin 500mg and Potassium Clavulanate 125mg Tablets IP",
			"amoxicillin:500mg+clavulanic_acid:125mg|tablet|plain", "",
		},
		{
			"20 mg and 40 mg",
			"Atorvastatin Tablets IP 20mg", "Atorvastatin Tablets IP 40 mg",
			"atorvastatin:20mg|tablet|plain", "atorvastatin:40mg|tablet|plain",
		},
		{
			"SR and plain",
			"Metformin 500mg Tablet SR", "Metformin 500mg Tablet",
			"metformin:500mg|tablet|sr", "metformin:500mg|tablet|plain",
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			for _, input := range []struct{ label, want string }{
				{test.left, test.leftKey}, {test.right, test.rightKey},
			} {
				product, err := Parse(input.label)
				if err != nil {
					t.Fatalf("Parse(%q): %v", input.label, err)
				}
				if got := Key(product); got != input.want {
					t.Fatalf("Key from %q = %q, want %q", input.label, got, input.want)
				}
			}
		})
	}
}
