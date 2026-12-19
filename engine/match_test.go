package engine

import (
	"fmt"
	"slices"
	"strings"
	"testing"
	"testing/quick"
)

func TestMatch(t *testing.T) {
	matcher, err := NewMatcher(strings.NewReader(`[
		{"drug_code":"1","generic_name":"Amoxicillin 500mg Tablets","mrp":1200,"unit_size":"10's"},
		{"drug_code":"2","generic_name":"Amoxicillin 500mg Tablets","mrp":1300},
		{"drug_code":"3","generic_name":"Amoxicillin Tablets"},
		{"drug_code":"4","generic_name":"Example 20mg Syrup","mrp":null}
	]`))
	if err != nil {
		t.Fatal(err)
	}
	tests := []struct{ label, code string }{
		{"Amoxycillin 0.5g Tablet", "1"},
		{"Amoxicillin 500mg Tablet 6's", "1"},
		{"Amoxicillin 450mg Tablet", ""},
		{"Amoxicillin 500mg Capsule", ""},
		{"Amoxicillin 500mg Tablet SR", ""},
		{"Other 500mg Tablet", ""},
		{"Amoxicillin (500mg)", ""},
		{"Example 20mg Syrup", "4"},
	}
	for _, test := range tests {
		t.Run(test.label, func(t *testing.T) {
			brand, err := Parse(test.label)
			if err != nil {
				t.Fatal(err)
			}
			price := int64(2500)
			brand.PricePaise = &price
			got, ok := matcher.Match(brand)
			if ok != (test.code != "") || got.DrugCode != test.code {
				t.Fatalf("Match = %#v, %t; want code %q", got, ok, test.code)
			}
			if !ok {
				return
			}
			if got.BrandPricePaise == nil || *got.BrandPricePaise != price || got.Reason == "" || got.Generic == "" {
				t.Fatalf("incomplete match: %#v", got)
			}
			if test.code == "1" && (got.GenericPricePaise == nil || *got.GenericPricePaise != 1200 || got.GenericPackLabel != "10's") ||
				test.code == "4" && got.GenericPricePaise != nil {
				t.Fatalf("incorrect generic pack price or unit: %#v", got)
			}
			got.GenericProduct.Ingredients[0].Strength = 1
			*got.BrandPricePaise = 1
			if got.GenericPricePaise != nil {
				*got.GenericPricePaise = 1
			}
			again, ok := matcher.Match(brand)
			if !ok || Key(again.GenericProduct) != Key(brand) || *again.BrandPricePaise != 2500 ||
				test.code == "1" && *again.GenericPricePaise != 1200 {
				t.Fatal("mutating the result changed the brand or the index")
			}
		})
	}
}

func TestExactMatchProperty(t *testing.T) {
	property := func(a, b uint16, formIndex, releaseIndex uint8, reverse bool) bool {
		forms := []string{"tablet", "capsule", "syrup", "suspension", "injection", "cream", "drops"}
		releases := []string{"plain", "SR", "ER", "MR", "CR"}
		form, release := forms[int(formIndex)%len(forms)], releases[int(releaseIndex)%len(releases)]
		first, second := int(a)+1, int(b)+1
		label := fmt.Sprintf("Example Alpha %dmg and Example Beta %dmg %s %s", first, second, form, release)
		input := fmt.Sprintf(`[{"drug_code":"7","generic_name":%q}]`, label)
		matcher, err := NewMatcher(strings.NewReader(input))
		if err != nil {
			return false
		}
		ingredients := []Ingredient{{"example alpha", float64(first), "mg"}, {"example beta", float64(second), "mg"}}
		brand := Product{Ingredients: slices.Clone(ingredients), Form: form, Release: release}
		if reverse {
			slices.Reverse(brand.Ingredients)
		}
		got, ok := matcher.Match(brand)
		if !ok || got.GenericProduct.Form != brand.Form || got.GenericProduct.Release != brand.Release ||
			!slices.Equal(got.GenericProduct.Ingredients, ingredients) {
			return false
		}
		wrongForm, wrongRelease, wrongStrength, wrongIngredient := brand, brand, brand, brand
		wrongForm.Form = forms[(int(formIndex)+1)%len(forms)]
		wrongRelease.Release = releases[(int(releaseIndex)+1)%len(releases)]
		wrongStrength.Ingredients = slices.Clone(brand.Ingredients)
		wrongStrength.Ingredients[0].Strength++
		wrongIngredient.Ingredients = slices.Clone(brand.Ingredients)
		wrongIngredient.Ingredients[0].Name = "example gamma"
		for _, altered := range []Product{wrongForm, wrongRelease, wrongStrength, wrongIngredient} {
			if _, ok := matcher.Match(altered); ok {
				return false
			}
		}
		return true
	}
	if err := quick.Check(property, &quick.Config{MaxCount: 500}); err != nil {
		t.Fatal(err)
	}
}

func TestNewMatcherRejectsInvalidInput(t *testing.T) {
	for _, input := range []string{`null`, `{}`, `[`, `[{"drug_code":"1","mrp":-1}]`} {
		if _, err := NewMatcher(strings.NewReader(input)); err == nil {
			t.Errorf("NewMatcher(%s) accepted invalid input", input)
		}
	}
}

func TestVerifiedClavulanateStrengthBasis(t *testing.T) {
	brand, err := Parse("Amoxycillin (500mg) + Clavulanic Acid (125mg) Tablet")
	if err != nil {
		t.Fatal(err)
	}
	for _, test := range []struct{ code, label, want string }{
		{"39", "Amoxycillin 500mg and Potassium Clavulanate 125mg Tablets IP", "39"},
		{"38", "Amoxycillin 500mg and Potassium Clavulanate 125mg Tablets IP", ""},
		{"39", "Amoxycillin 875mg and Potassium Clavulanate 125mg Tablets IP", ""},
	} {
		input := fmt.Sprintf(`[{"drug_code":%q,"generic_name":%q}]`, test.code, test.label)
		matcher, err := NewMatcher(strings.NewReader(input))
		if err != nil {
			t.Fatal(err)
		}
		got, ok := matcher.Match(brand)
		if got.DrugCode != test.want || ok != (test.want != "") {
			t.Errorf("code %s, %q: Match = %q, %t", test.code, test.label, got.DrugCode, ok)
		}
	}
}
