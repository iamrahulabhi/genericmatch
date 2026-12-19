// Package engine contains the pure calculations shared by the CLI and browser.
package engine

import (
	"fmt"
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

// SavingsPerPack estimates the price difference for one branded pack.
func SavingsPerPack(brand Product, match Result) (int64, bool) {
	if brand.Form != "tablet" && brand.Form != "capsule" ||
		brand.PackSize <= 0 || match.BrandPricePaise == nil || match.GenericPricePaise == nil ||
		*match.BrandPricePaise <= 0 || *match.GenericPricePaise <= 0 {
		return 0, false
	}
	pack := genericCount.FindStringSubmatch(strings.TrimSpace(match.GenericPackLabel))
	if pack == nil {
		return 0, false
	}
	count, err := strconv.ParseInt(pack[1], 10, 64)
	if err != nil || match.GenericProduct.PackSize != 0 && int64(match.GenericProduct.PackSize) != count {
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
