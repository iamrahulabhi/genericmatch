package engine

import (
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"
)

// Ingredient describes a strength as written, without converting its units.
// Concentrations retain their denominator, for example mg/5ml.
type Ingredient struct {
	Name     string
	Strength float64
	Unit     string
}

// Product holds catalogue text parsed into fields. An empty Form or Release
// means that the corresponding field was absent. PackSize is a count, or zero
// when the text does not specify one.
type Product struct {
	Ingredients []Ingredient
	Form        string
	Release     string
	PackSize    int
	PricePaise  *int64 // Pack price, when available.
}

const number = `[0-9]+(?:\.[0-9]+)?`
const strength = `(` + number + `)\s*(mcg|µg|μg|mg|g|ml|iu|million\s+iu|%\s*(?:w\s*/\s*w|w\s*/\s*v|v\s*/\s*v))(?:\s*(?:/|per)\s*(` + number + `)?\s*(ml|g))?`

var (
	formPattern        = regexp.MustCompile(`(?i)\b(tablets?|capsules?|syrups?|suspensions?|(?:for )?injections?|creams?|drops?|gels?|ointments?|ophthalmic solutions?|intravenous infusions?|powder for inhalation|powders?|inhalers?|lotions?|mouthwash|mouth paint|solutions?|suppositor(?:y|ies)|patch(?:es)?|sprays?)\b`)
	releasePattern     = regexp.MustCompile(`(?i)\b(sustained[ -]+release|extended[ -]+release|modified[ -]+release|controlled[ -]+release|immediate[ -]+release|SR|ER|MR|CR|IR|plain)\b`)
	unsupportedPattern = regexp.MustCompile(`(?i)\b(gastro[ -]*(?:resistant|resistance)|enteric[ -]+coated|delayed[ -]+release|prolonged[ -]+release|slow[ -]+release|repeat[ -]+action|dual[ -]+release|mouth[ -]+dissolving|orally[ -]+disintegrating|dispersible|effervescent|chewable|sublingual|buccal|eye|ear|nasal|dry[ -]+syrup|PR|XR|XL|DR|EC|DT|MD|ODT)\b`)
	standardPattern    = regexp.MustCompile(`(?i)\b(?:I\.?P|B\.?P|U\.?S\.?P)\b\.?`)
	oralPattern        = regexp.MustCompile(`(?i)\boral\s+(syrups?|suspensions?|drops?)\b`)
	packPattern        = regexp.MustCompile(`(?i)(?:\s|^)([0-9]+)\s*(?:['’]s|['’]|\b(?:count|pcs))\s*$`)
	separatorPattern   = regexp.MustCompile(`(?i)\s*(?:\+|,|&|\band\b)\s*`)
	parallelPattern    = regexp.MustCompile(`^([^()]+)\(\s*([^()]+)\s*\)$`)
	ingredientPattern  = regexp.MustCompile(`(?i)^(.+?)(?:\s*\(\s*(` + strength + `)\s*\)|\s+(` + strength + `))$`)
	strengthPattern    = regexp.MustCompile(`(?i)^` + strength + `$`)
	emptyParens        = regexp.MustCompile(`\(\s*\)`)
	namePattern        = regexp.MustCompile(`^[\p{L}\p{N}][\p{L}\p{N}.'’ -]*$`)
	numericWord        = regexp.MustCompile(`^\p{N}+(?:\.\p{N}+)?$`)
	letterPattern      = regexp.MustCompile(`\p{L}`)
)

// Parse extracts catalogue fields from a label. Composition-only input can
// provide strengths without providing a dosage form or release type.
func Parse(name string) (Product, error) {
	label := strings.Join(strings.Fields(name), " ")
	var product Product
	if pack := packPattern.FindStringSubmatchIndex(label); pack != nil {
		count, err := strconv.Atoi(label[pack[2]:pack[3]])
		if err != nil || count <= 0 {
			return Product{}, fmt.Errorf("invalid pack count")
		}
		product.PackSize = count
		label = label[:pack[0]]
	}
	if unsupportedPattern.MatchString(label) {
		return Product{}, fmt.Errorf("unsupported dosage form or release modifier")
	}

	for _, position := range releasePattern.FindAllStringIndex(label, -1) {
		if separatorPattern.MatchString(label) &&
			(!formPattern.MatchString(label[:position[0]]) || separatorPattern.MatchString(label[position[1]:])) {
			return Product{}, fmt.Errorf("ambiguous scope of release type")
		}
		release := releaseType(label[position[0]:position[1]])
		if product.Release != "" && product.Release != release {
			return Product{}, fmt.Errorf("conflicting release types")
		}
		product.Release = release
	}
	label = releasePattern.ReplaceAllString(label, " ")
	label = oralPattern.ReplaceAllString(label, "$1")
	for _, value := range formPattern.FindAllString(label, -1) {
		form := dosageForm(value)
		if product.Form != "" && product.Form != form {
			return Product{}, fmt.Errorf("conflicting dosage forms")
		}
		product.Form = form
	}
	label = formPattern.ReplaceAllString(label, " ")
	label = standardPattern.ReplaceAllString(label, " ")
	label = strings.Join(strings.Fields(emptyParens.ReplaceAllString(label, " ")), " ")
	if product.Release == "" && product.Form != "" && product.Form != "other" {
		product.Release = "plain"
	}

	ingredients, err := parseIngredients(label)
	if err != nil {
		return Product{}, err
	}
	product.Ingredients = ingredients
	return product, nil
}

func releaseType(value string) string {
	switch strings.Fields(strings.ReplaceAll(strings.ToLower(value), "-", " "))[0] {
	case "sustained", "sr":
		return "SR"
	case "extended", "er":
		return "ER"
	case "modified", "mr":
		return "MR"
	case "controlled", "cr":
		return "CR"
	default:
		return "plain"
	}
}

func dosageForm(value string) string {
	switch form := strings.TrimSuffix(strings.ToLower(value), "s"); form {
	case "tablet", "capsule", "syrup", "suspension", "injection", "cream":
		return form
	case "drop":
		return "drops"
	default:
		return "other"
	}
}

func parseIngredients(label string) ([]Ingredient, error) {
	var ingredients []Ingredient
	var parts []string
	var amounts []string
	if group := parallelPattern.FindStringSubmatch(label); group != nil && separatorPattern.MatchString(group[2]) {
		parts = separatorPattern.Split(group[1], -1)
		amounts = separatorPattern.Split(group[2], -1)
		if len(parts) != len(amounts) {
			return nil, fmt.Errorf("ingredient and strength counts differ")
		}
	} else {
		for _, part := range separatorPattern.Split(label, -1) {
			fields := ingredientPattern.FindStringSubmatch(strings.TrimSpace(part))
			if fields == nil {
				return nil, fmt.Errorf("expected a name and strength for each ingredient")
			}
			parts = append(parts, fields[1])
			amounts = append(amounts, fields[2]+fields[7])
		}
	}

	for index, part := range parts {
		ingredient, err := parseIngredient(strings.TrimSpace(part), strings.TrimSpace(amounts[index]))
		if err != nil {
			return nil, err
		}
		ingredients = append(ingredients, ingredient)
	}
	return ingredients, nil
}

func parseIngredient(name, amount string) (Ingredient, error) {
	if !namePattern.MatchString(name) || !letterPattern.MatchString(name) {
		return Ingredient{}, fmt.Errorf("invalid ingredient name")
	}
	for _, word := range strings.Fields(name) {
		if numericWord.MatchString(word) || strengthPattern.MatchString(word) {
			return Ingredient{}, fmt.Errorf("ambiguous ingredient strength")
		}
	}
	fields := strengthPattern.FindStringSubmatch(amount)
	if fields == nil {
		return Ingredient{}, fmt.Errorf("invalid ingredient strength")
	}
	value, err := strconv.ParseFloat(fields[1], 64)
	if err != nil || value <= 0 || math.IsInf(value, 0) {
		return Ingredient{}, fmt.Errorf("invalid ingredient strength")
	}
	unit := strings.ToLower(strings.ReplaceAll(fields[2], " ", ""))
	switch unit {
	case "µg", "μg":
		unit = "mcg"
	case "iu":
		unit = "IU"
	case "millioniu":
		value *= 1_000_000
		if math.IsInf(value, 0) {
			return Ingredient{}, fmt.Errorf("invalid ingredient strength")
		}
		unit = "IU"
	}
	if fields[4] != "" {
		if strings.HasPrefix(unit, "%") {
			return Ingredient{}, fmt.Errorf("ambiguous percentage denominator")
		}
		unit += "/"
		// An omitted denominator means one unit.
		if fields[3] != "" {
			volume, err := strconv.ParseFloat(fields[3], 64)
			if err != nil || volume <= 0 {
				return Ingredient{}, fmt.Errorf("invalid concentration denominator")
			}
			if volume != 1 {
				unit += strconv.FormatFloat(volume, 'f', -1, 64)
			}
		}
		unit += strings.ToLower(fields[4])
	}
	return Ingredient{Name: strings.ToLower(name), Strength: value, Unit: unit}, nil
}
