// Package engine contains the pure calculations shared by the CLI and browser.
package engine

import (
	"fmt"
	"math"
	"math/big"
	"regexp"
	"strconv"
	"strings"
)

// PackPriceDifference returns the signed price difference in paise for two
// equal-size packs. The caller must establish the same pack size and unit.
func PackPriceDifference(brandPaise, genericPaise int64) (int64, error) {
	if brandPaise < 0 || genericPaise < 0 {
		return 0, fmt.Errorf("pack prices must be non-negative")
	}
	return brandPaise - genericPaise, nil
}

var genericCount = regexp.MustCompile(`^([1-9][0-9]*)(?:['’]s|['’])?$`)
var dailyCount = regexp.MustCompile(`^(?:[0-9]+(?:\.[0-9]*)?|\.[0-9]+)$`)

// SavingsPerPack estimates the price difference for one branded pack.
func SavingsPerPack(brand Product, match Result) (int64, bool) {
	if brand.Form != "tablet" && brand.Form != "capsule" ||
		brand.PackSize <= 0 || match.BrandPricePaise == nil || match.GenericPricePaise == nil ||
		*match.BrandPricePaise <= 0 || *match.GenericPricePaise <= 0 {
		return 0, false
	}
	count, ok := genericPackSize(match)
	if !ok {
		return 0, false
	}
	// Scale the generic pack price to the brand pack quantity and round once.
	price := new(big.Rat).SetInt64(*match.GenericPricePaise)
	price.Mul(price, big.NewRat(int64(brand.PackSize), count))
	comparable, err := strconv.ParseInt(price.FloatString(0), 10, 64)
	if err != nil {
		return 0, false
	}
	savings, err := PackPriceDifference(*match.BrandPricePaise, comparable)
	return savings, err == nil
}

func genericPackSize(match Result) (int64, bool) {
	pack := genericCount.FindStringSubmatch(strings.TrimSpace(match.GenericPackLabel))
	if pack == nil {
		return 0, false
	}
	count, err := strconv.ParseInt(pack[1], 10, 64)
	return count, err == nil && (match.GenericProduct.PackSize == 0 || int64(match.GenericProduct.PackSize) == count)
}

// PeriodCost gives comparable costs in paise for the same number of tablets.
type PeriodCost struct {
	BrandPaise   int64 `json:"brand_paise"`
	GenericPaise int64 `json:"generic_paise"`
	SavingsPaise int64 `json:"savings_paise"`
}

// TabletCosts contains rounded estimates for one tablet, 30 days and 365 days.
type TabletCosts struct {
	Unit    PeriodCost `json:"unit"`
	Monthly PeriodCost `json:"monthly"`
	Yearly  PeriodCost `json:"yearly"`
}

// EstimateTabletCosts uses the supplied consumption rate and the exact pack
// prices. It rounds each estimate once, after scaling the per-tablet price.
func EstimateTabletCosts(brand Product, match Result, tabletsPerDay string) (TabletCosts, error) {
	if brand.Form != "tablet" || !SameFormulation(brand, match.GenericProduct) {
		return TabletCosts{}, fmt.Errorf("an exact tablet match is required for this estimate")
	}
	genericSize, ok := genericPackSize(match)
	if !ok || brand.PackSize <= 0 || match.BrandPricePaise == nil || match.GenericPricePaise == nil ||
		*match.BrandPricePaise <= 0 || *match.GenericPricePaise <= 0 {
		return TabletCosts{}, fmt.Errorf("both tablet pack quantities and prices are required")
	}
	tabletsPerDay = strings.TrimSpace(tabletsPerDay)
	if !dailyCount.MatchString(tabletsPerDay) {
		return TabletCosts{}, fmt.Errorf("enter a positive number of tablets per day")
	}
	daily, ok := new(big.Rat).SetString(tabletsPerDay)
	if !ok || daily.Sign() <= 0 {
		return TabletCosts{}, fmt.Errorf("enter a positive number of tablets per day")
	}
	brandUnit := big.NewRat(*match.BrandPricePaise, int64(brand.PackSize))
	genericUnit := big.NewRat(*match.GenericPricePaise, genericSize)
	var costs TabletCosts
	periods := []struct {
		cost     *PeriodCost
		quantity *big.Rat
	}{
		{&costs.Unit, big.NewRat(1, 1)},
		{&costs.Monthly, new(big.Rat).Mul(daily, big.NewRat(30, 1))},
		{&costs.Yearly, new(big.Rat).Mul(daily, big.NewRat(365, 1))},
	}
	for _, period := range periods {
		brandPaise, brandErr := strconv.ParseInt(new(big.Rat).Mul(brandUnit, period.quantity).FloatString(0), 10, 64)
		genericPaise, genericErr := strconv.ParseInt(new(big.Rat).Mul(genericUnit, period.quantity).FloatString(0), 10, 64)
		if brandErr != nil || genericErr != nil {
			return TabletCosts{}, fmt.Errorf("estimated cost exceeds the supported amount")
		}
		*period.cost = PeriodCost{brandPaise, genericPaise, brandPaise - genericPaise}
	}
	return costs, nil
}

// SumPeriodCosts adds the rounded medicine estimates for a single period.
func SumPeriodCosts(costs []PeriodCost) (PeriodCost, error) {
	var total PeriodCost
	for _, cost := range costs {
		if cost.BrandPaise < 0 || cost.GenericPaise < 0 ||
			cost.BrandPaise > math.MaxInt64-total.BrandPaise || cost.GenericPaise > math.MaxInt64-total.GenericPaise {
			return PeriodCost{}, fmt.Errorf("total cost exceeds the supported amount")
		}
		total.BrandPaise += cost.BrandPaise
		total.GenericPaise += cost.GenericPaise
	}
	total.SavingsPaise = total.BrandPaise - total.GenericPaise
	return total, nil
}
