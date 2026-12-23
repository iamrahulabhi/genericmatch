package catalog

import "genericmatch/engine"

// PharmacistMedicine describes the exact matched generic as written and parsed.
type PharmacistMedicine struct {
	Name        string                 `json:"name"`
	DrugCode    string                 `json:"drug_code"`
	Form        string                 `json:"form"`
	Release     string                 `json:"release"`
	Ingredients []PharmacistIngredient `json:"ingredients"`
}

type PharmacistIngredient struct {
	Name     string  `json:"name"`
	Strength float64 `json:"strength"`
	Unit     string  `json:"unit"`
}

func pharmacistMedicine(match engine.Result) *PharmacistMedicine {
	product := match.GenericProduct
	ingredients := make([]PharmacistIngredient, 0, len(product.Ingredients))
	for _, ingredient := range product.Ingredients {
		ingredients = append(ingredients, PharmacistIngredient{
			Name: ingredient.Name, Strength: ingredient.Strength, Unit: ingredient.Unit,
		})
	}
	return &PharmacistMedicine{
		Name: match.Generic, DrugCode: match.DrugCode, Form: product.Form,
		Release: product.Release, Ingredients: ingredients,
	}
}
