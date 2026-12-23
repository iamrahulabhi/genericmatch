package catalog

import (
	"strings"

	"genericmatch/engine"
)

type PrescriptionItem struct {
	Brand         string `json:"brand"`
	TabletsPerDay string `json:"tablets_per_day"`
}

type PrescriptionRow struct {
	Brand         string              `json:"brand"`
	Matched       bool                `json:"matched"`
	Costs         *engine.TabletCosts `json:"costs,omitempty"`
	Status        string              `json:"status"`
	Ingredients   []string            `json:"ingredients,omitempty"`
	TabletsInPack int                 `json:"tablets_in_pack,omitempty"`
	Pharmacist    *PharmacistMedicine `json:"pharmacist,omitempty"`
}

type PrescriptionEstimate struct {
	Rows          []PrescriptionRow      `json:"rows"`
	ExactMatches  int                    `json:"exact_matches"`
	EstimatedRows int                    `json:"estimated_rows"`
	Monthly       engine.PeriodCost      `json:"monthly"`
	Yearly        engine.PeriodCost      `json:"yearly"`
	Sources       map[string]PriceSource `json:"sources"`
}

// EstimatePrescription matches each exact brand and excludes incomplete costs
// from the totals. An empty consumption rate never supplies a default dose.
func (index *BrowserIndex) EstimatePrescription(items []PrescriptionItem) (PrescriptionEstimate, error) {
	result := PrescriptionEstimate{
		Rows: make([]PrescriptionRow, 0, len(items)),
		Sources: map[string]PriceSource{
			"brands": index.sources["brands"], "janaushadhi": index.sources["janaushadhi"],
		},
	}
	var monthly, yearly []engine.PeriodCost
	for _, item := range items {
		row := PrescriptionRow{Brand: item.Brand, Status: "No exact generic, ask your pharmacist"}
		brand := index.findBrand(item.Brand)
		if brand.Issue == "" && engine.Key(brand.Product) != "" {
			for _, ingredient := range brand.Product.Ingredients {
				row.Ingredients = append(row.Ingredients, engine.NormalizeIngredientName(ingredient.Name))
			}
			if brand.Product.Form == "tablet" && brand.Product.PackSize > 0 {
				row.TabletsInPack = brand.Product.PackSize
				// A brand may be sold in several packs. Require an explicit
				// tablet count if its catalogue listings disagree.
				for _, listing := range index.brands[BrandName(brand.Name)] {
					product, err := parseBrand(listing)
					if err != nil || product.PackSize != row.TabletsInPack {
						row.TabletsInPack = 0
						break
					}
				}
			}
		}
		if match, ok := index.matcher.Match(brand.Product); brand.Issue == "" && ok {
			row.Brand = brand.Name
			row.Matched = true
			row.Pharmacist = pharmacistMedicine(match)
			row.Status = "Exact catalogue match. Enter tablets per day to estimate costs."
			result.ExactMatches++
			if strings.TrimSpace(item.TabletsPerDay) != "" {
				costs, err := engine.EstimateTabletCosts(brand.Product, match, item.TabletsPerDay)
				if err != nil {
					row.Status = err.Error()
				} else {
					row.Costs = &costs
					row.Status = "Exact catalogue match"
					result.EstimatedRows++
					monthly = append(monthly, costs.Monthly)
					yearly = append(yearly, costs.Yearly)
				}
			}
		}
		result.Rows = append(result.Rows, row)
	}
	var err error
	result.Monthly, err = engine.SumPeriodCosts(monthly)
	if err != nil {
		return PrescriptionEstimate{}, err
	}
	result.Yearly, err = engine.SumPeriodCosts(yearly)
	if err != nil {
		return PrescriptionEstimate{}, err
	}
	return result, nil
}
