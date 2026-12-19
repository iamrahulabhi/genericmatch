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

type brandRow struct {
	Name        string `json:"name"`
	Composition string `json:"composition"`
	Pack        string `json:"pack_size_label"`
	Price       *int64 `json:"price"`
}

var packLabel = regexp.MustCompile(`(?i)^(?:strip|bottle|packet|pack|box|blister|vial|ampoule|tube) of ([1-9][0-9]*)(?:\s*(ml|gm|g)\b)? (.+)$`)
var nameDosage = regexp.MustCompile(`(?i)\b(?:tablets?|capsules?|syrups?|suspensions?|injections?|creams?|drops?|sr|er|mr|cr|pr|xr|xl|dr|ec|dt|md|odt|delayed|prolonged|extended|sustained|modified|controlled|enteric|gastro|dispersible|chewable|mouth|orally|effervescent|dry|eye|ear|nasal)\b.*$`)

func parseBrand(row brandRow) (engine.Product, error) {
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
		var row brandRow
		if err := decoder.Decode(&row); err != nil {
			return nil, err
		}
		name := BrandName(row.Name)
		previous, wanted := selected[name]
		if !wanted {
			continue
		}
		product, err := parseBrand(row)
		brand := Brand{Name: row.Name, Composition: row.Composition, Pack: row.Pack, Product: product}
		switch {
		case seen[name] && (previous.Issue != "" || err != nil || engine.Key(previous.Product) != engine.Key(product)):
			selected[name] = Brand{Name: previous.Name, Issue: "ambiguous brand catalogue entries"}
		case seen[name]:
			// All observed rows have the same formulation. Keep the first pack.
		case err != nil:
			brand.Issue = err.Error()
			selected[name] = brand
		default:
			selected[name] = brand
		}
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
