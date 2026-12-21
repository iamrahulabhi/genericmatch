// Package catalog reads the local brand catalogue for command-line tools.
package catalog

import (
	"encoding/json"
	"fmt"
	"io"
	"regexp"
	"strings"

	"genericmatch/engine"
)

type BrandRow struct {
	Name        string `json:"name"`
	Composition string `json:"composition"`
	Pack        string `json:"pack_size_label"`
	Price       *int64 `json:"price"`
}

var packLabel = regexp.MustCompile(`(?i)^(?:strip|bottle|packet|pack|box|blister|vial|ampoule|tube) of ([1-9][0-9]*)(?:\s*(ml|gm|g)\b)? (.+)$`)
var nameDosage = regexp.MustCompile(`(?i)\b(?:tablets?|capsules?|syrups?|suspensions?|injections?|creams?|drops?|sr|er|mr|cr|pr|xr|xl|dr|ec|dt|md|odt|delayed|prolonged|extended|sustained|modified|controlled|enteric|gastro|dispersible|chewable|mouth|orally|effervescent|dry|eye|ear|nasal)\b.*$`)

func parseBrand(row BrandRow) (engine.Product, error) {
	pack := packLabel.FindStringSubmatch(strings.Join(strings.Fields(row.Pack), " "))
	dosage := nameDosage.FindString(row.Name)
	if pack == nil || dosage == "" {
		return engine.Product{}, fmt.Errorf("brand dosage or pack label is unsupported")
	}
	product, err := engine.Parse(row.Composition + " " + dosage)
	if err != nil {
		return engine.Product{}, err
	}
	packDosage := pack[3]
	if pack[2] == "" {
		packDosage += " " + pack[1] + "'s"
	}
	packed, err := engine.Parse(row.Composition + " " + packDosage)
	if err != nil || engine.Key(product) == "" || engine.Key(product) != engine.Key(packed) {
		return engine.Product{}, fmt.Errorf("brand name and pack do not agree on formulation")
	}
	normalizeVerifiedBrand(row.Name, &packed)
	packed.PricePaise = row.Price
	return packed, nil
}

type Brand struct {
	Name        string
	Composition string
	Pack        string
	Product     engine.Product
	Issue       string
}

func LoadBrands(input io.Reader, names []string) (map[string]Brand, error) {
	selected := make(map[string]Brand, len(names))
	for _, name := range names {
		selected[BrandName(name)] = Brand{Issue: "brand absent from catalogue"}
	}
	decoder := json.NewDecoder(input)
	start, err := decoder.Token()
	if err != nil || start != json.Delim('[') {
		return nil, fmt.Errorf("brands catalogue must be a JSON array")
	}
	seen := make(map[string]bool, len(selected))
	for decoder.More() {
		var row BrandRow
		if err := decoder.Decode(&row); err != nil {
			return nil, err
		}
		name := BrandName(row.Name)
		previous, wanted := selected[name]
		if !wanted {
			continue
		}
		selected[name] = selectBrand(previous, row, seen[name])
		seen[name] = true
	}
	if _, err := decoder.Token(); err != nil {
		return nil, err
	}
	if _, err := decoder.Token(); err != io.EOF {
		return nil, fmt.Errorf("unexpected content after brands catalogue")
	}
	return selected, nil
}

func BrandName(value string) string {
	return strings.ToLower(value)
}

// CatalogueName resolves the explicit shorthand shared by the CLI and browser.
func CatalogueName(name string) string {
	if strings.EqualFold(name, "Augmentin 625") {
		return "Augmentin 625 Duo Tablet"
	}
	return name
}

func selectBrand(previous Brand, row BrandRow, seen bool) Brand {
	product, err := parseBrand(row)
	if seen {
		if previous.Issue != "" || err != nil || engine.Key(previous.Product) != engine.Key(product) {
			return Brand{Name: previous.Name, Issue: "ambiguous brand catalogue entries"}
		}
		// Keep the first pack when duplicate rows agree on formulation.
		return previous
	}
	brand := Brand{Name: row.Name, Composition: row.Composition, Pack: row.Pack, Product: product}
	if err != nil {
		brand.Issue = err.Error()
	}
	return brand
}
