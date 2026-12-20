package engine

import (
	"math"
	"testing"
)

func TestEstimateTabletCosts(t *testing.T) {
	ingredient := []Ingredient{{Name: "example", Strength: 20, Unit: "mg"}}
	tests := []struct {
		name, genericPack, daily string
		brandPack                int
		brandPrice, genericPrice int64
		want                     TabletCosts
	}{
		{"10 and 30 tablets", "30's", "2", 10, 1000, 1500,
			TabletCosts{PeriodCost{100, 50, 50}, PeriodCost{6000, 3000, 3000}, PeriodCost{73000, 36500, 36500}}},
		{"15 and 10 tablets with fractional rate", "10", ".5", 15, 1001, 500,
			TabletCosts{PeriodCost{67, 50, 17}, PeriodCost{1001, 750, 251}, PeriodCost{12179, 9125, 3054}}},
		{"30 and 15 tablets with higher generic price", "15’s", " 1 ", 30, 1500, 1200,
			TabletCosts{PeriodCost{50, 80, -30}, PeriodCost{1500, 2400, -900}, PeriodCost{18250, 29200, -10950}}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			brand := Product{Ingredients: ingredient, Form: "tablet", Release: "plain", PackSize: test.brandPack}
			generic := Product{Ingredients: ingredient, Form: "tablet", Release: "plain"}
			match := Result{GenericProduct: generic, GenericPackLabel: test.genericPack,
				BrandPricePaise: &test.brandPrice, GenericPricePaise: &test.genericPrice}
			if got, err := EstimateTabletCosts(brand, match, test.daily); err != nil || got != test.want {
				t.Fatalf("got (%+v, %v), want %+v", got, err, test.want)
			}
		})
	}
}

func TestEstimateTabletCostsRejectsIncompleteInputs(t *testing.T) {
	brand := Product{Ingredients: []Ingredient{{Name: "example", Strength: 20, Unit: "mg"}}, Form: "tablet", Release: "plain", PackSize: 10}
	generic := brand
	generic.PackSize = 0
	price := int64(1000)
	match := Result{GenericProduct: generic, GenericPackLabel: "15's", BrandPricePaise: &price, GenericPricePaise: &price}
	for _, daily := range []string{"", "0", "-1", "1/2", "1e2", "99999999999999999999"} {
		if _, err := EstimateTabletCosts(brand, match, daily); err == nil {
			t.Errorf("accepted tablets per day %q", daily)
		}
	}
	for _, change := range []func(*Result){
		func(result *Result) { result.GenericProduct.Form = "capsule" },
		func(result *Result) { result.GenericProduct.PackSize = 30 },
		func(result *Result) { result.GenericPackLabel = "15 ml" },
		func(result *Result) { result.GenericPricePaise = nil },
	} {
		bad := match
		change(&bad)
		if _, err := EstimateTabletCosts(brand, bad, "1"); err == nil {
			t.Errorf("accepted unsupported result %+v", bad)
		}
	}
}

func TestSumPeriodCosts(t *testing.T) {
	for _, test := range []struct {
		costs []PeriodCost
		want  PeriodCost
		bad   bool
	}{
		{nil, PeriodCost{}, false},
		{[]PeriodCost{{6000, 3000, 3000}, {1500, 2400, -900}}, PeriodCost{7500, 5400, 2100}, false},
		{[]PeriodCost{{BrandPaise: math.MaxInt64}, {BrandPaise: 1}}, PeriodCost{}, true},
		{[]PeriodCost{{GenericPaise: math.MaxInt64}, {GenericPaise: 1}}, PeriodCost{}, true},
	} {
		if got, err := SumPeriodCosts(test.costs); got != test.want || (err != nil) != test.bad {
			t.Errorf("got (%+v, %v), want %+v, error=%t", got, err, test.want, test.bad)
		}
	}
}

func TestPackPriceDifference(t *testing.T) {
	tests := []struct {
		name                 string
		brand, generic, want int64
		wantError            bool
	}{
		{"lower generic price", 12000, 8000, 4000, false},
		{"equal prices", 8000, 8000, 0, false},
		{"higher generic price", 7000, 8000, -1000, false},
		{"zero prices", 0, 0, 0, false},
		{"invalid brand price", -1, 0, 0, true},
		{"invalid generic price", 0, -1, 0, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := PackPriceDifference(tt.brand, tt.generic)
			if got != tt.want || (err != nil) != tt.wantError {
				t.Fatalf("got (%d, %v), want (%d, error=%v)", got, err, tt.want, tt.wantError)
			}
		})
	}
}
