package engine

import (
	"encoding/json"
	"math"
	"math/big"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"genericmatch/data"
)

var ingredientSynonyms = loadIngredientSynonyms()

var concentrationUnit = regexp.MustCompile(`^(mcg|µg|μg|mg|g|ml|iu)(?:\s*/\s*(` + number + `)?\s*(ml|g))?$`)
var percentageUnit = regexp.MustCompile(`^%\s*(w\s*/\s*[wv]|v\s*/\s*v)$`)

func loadIngredientSynonyms() map[string]string {
	var synonyms map[string]string
	if err := json.Unmarshal([]byte(data.IngredientSynonymsJSON()), &synonyms); err != nil {
		panic("invalid embedded ingredient synonyms: " + err.Error())
	}
	return synonyms
}

func normalizeText(value string) string {
	return strings.Join(strings.Fields(strings.ToLower(value)), " ")
}

// NormalizeIngredientName returns the canonical spelling of an ingredient.
// Name aliases alone provide no information about the basis of a strength.
func NormalizeIngredientName(name string) string {
	name = normalizeText(name)
	if canonical, ok := ingredientSynonyms[name]; ok {
		return canonical
	}
	return name
}

// Key returns a stable catalogue key, or an empty string if required fields
// are missing or ambiguous. Pack size is compared separately.
func Key(p Product) string {
	form := normalizeText(p.Form)
	switch form {
	case "tablet", "capsule", "syrup", "suspension", "injection", "cream", "drops":
	default:
		return ""
	}
	release := normalizeText(p.Release)
	switch release {
	case "plain", "sr", "er", "mr", "cr":
	default:
		return ""
	}
	if len(p.Ingredients) == 0 {
		return ""
	}
	names := make([]string, 0, len(p.Ingredients))
	amounts := make(map[string]string, len(p.Ingredients))
	for _, ingredient := range p.Ingredients {
		name := normalizeText(ingredient.Name)
		// Labels can express this salt's amount as either salt mass or
		// equivalent acid mass. The name alone cannot establish the basis.
		if name == "potassium clavulanate" || name == "clavulanate potassium" {
			return ""
		}
		name = NormalizeIngredientName(name)
		amount := normalizeStrength(ingredient.Strength, ingredient.Unit)
		if !namePattern.MatchString(name) || !letterPattern.MatchString(name) || amount == "" || amounts[name] != "" {
			return ""
		}
		names = append(names, name)
		amounts[name] = amount
	}
	slices.Sort(names)
	for index, name := range names {
		names[index] = strings.ReplaceAll(name, " ", "_") + ":" + amounts[name]
	}
	return strings.Join(names, "+") + "|" + form + "|" + release
}

func normalizeStrength(value float64, unit string) string {
	if value <= 0 || math.IsNaN(value) || math.IsInf(value, 0) {
		return ""
	}
	amount := strconv.FormatFloat(value, 'f', -1, 64)
	unit = normalizeText(unit)
	if percentageUnit.MatchString(unit) {
		return amount + strings.ReplaceAll(unit, " ", "")
	}
	match := concentrationUnit.FindStringSubmatch(unit)
	if match == nil {
		return ""
	}
	unit = match[1]
	switch unit {
	case "g":
		amount = scaleDecimal(amount, 1000, 1, -3)
		unit = "mg"
	case "mcg", "µg", "μg":
		amount = scaleDecimal(amount, 1, 1000, 3)
		unit = "mg"
	}
	if match[3] != "" {
		denominator := ""
		if match[2] != "" {
			whole, fraction, _ := strings.Cut(match[2], ".")
			whole = strings.TrimLeft(whole, "0")
			if whole == "" {
				whole = "0"
			}
			denominator = whole
			if fraction = strings.TrimRight(fraction, "0"); fraction != "" {
				denominator += "." + fraction
			}
			switch denominator {
			case "0":
				return ""
			case "1":
				denominator = ""
			}
		}
		unit += "/" + denominator + match[3]
	}
	return amount + unit
}

// Scale the decimal representation without introducing floating-point noise.
func scaleDecimal(amount string, numerator, denominator int64, places int) string {
	_, fraction, _ := strings.Cut(amount, ".")
	precision := max(0, len(fraction)+places)
	value, _ := new(big.Rat).SetString(amount)
	scaled := value.Mul(value, big.NewRat(numerator, denominator)).FloatString(precision)
	if precision > 0 {
		scaled = strings.TrimRight(strings.TrimRight(scaled, "0"), ".")
	}
	return scaled
}
