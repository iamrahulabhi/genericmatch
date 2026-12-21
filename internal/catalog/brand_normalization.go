package catalog

import "genericmatch/engine"

type verifiedSalt struct {
	reported string
	strength float64
	salt     string
}

// These records omit the salt in the source composition. Product references
// and the strength basis for each replacement are in docs/accuracy-report.md.
var verifiedBrandSalts = map[string]verifiedSalt{
	"glyciphage tablet":     {"metformin", 500, "metformin hydrochloride"},
	"glyciphage 250 tablet": {"metformin", 250, "metformin hydrochloride"},
	"concor cor 2.5 tablet": {"bisoprolol", 2.5, "bisoprolol fumarate"},
	"envas 2.5 tablet":      {"enalapril", 2.5, "enalapril maleate"},
}

func normalizeVerifiedBrand(name string, product *engine.Product) {
	correction, verified := verifiedBrandSalts[BrandName(name)]
	if !verified || product.Form != "tablet" || product.Release != "plain" || len(product.Ingredients) != 1 {
		return
	}
	ingredient := &product.Ingredients[0]
	if ingredient.Name == correction.reported && ingredient.Strength == correction.strength && ingredient.Unit == "mg" {
		ingredient.Name = correction.salt
	}
}
