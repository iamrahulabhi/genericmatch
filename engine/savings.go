// Package engine contains the pure calculations shared by the CLI and browser.
package engine

import "fmt"

// PackPriceDifference returns the signed price difference in paise for two
// equal-size packs. The caller must establish the same pack size and unit.
func PackPriceDifference(brandPaise, genericPaise int64) (int64, error) {
	if brandPaise < 0 || genericPaise < 0 {
		return 0, fmt.Errorf("pack prices must be non-negative")
	}
	return brandPaise - genericPaise, nil
}
