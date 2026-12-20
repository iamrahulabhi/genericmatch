package engine

import (
	"encoding/json"
	"fmt"
	"io"
	"slices"
	"strings"
)

// CatalogueRow contains the fields used to index a Jan Aushadhi listing.
type CatalogueRow struct {
	DrugCode string `json:"drug_code"`
	Name     string `json:"generic_name"`
	UnitSize string `json:"unit_size"`
	MRP      *int64 `json:"mrp"`
}

// Result identifies the exact catalogue entry and its parsed product.
// Prices are for the listed packs, in paise. A nil price means unavailable.
type Result struct {
	Generic           string
	DrugCode          string
	GenericProduct    Product
	GenericPackLabel  string
	BrandPricePaise   *int64
	GenericPricePaise *int64
	Reason            string
}

// Matcher is an immutable index of generic products.
type Matcher struct {
	byKey map[string]Result
}

// NewMatcher loads janaushadhi.json. Rows without a complete key or drug
// code are omitted. If several rows share a key, the first listed row wins.
func NewMatcher(input io.Reader) (*Matcher, error) {
	var rows []CatalogueRow
	decoder := json.NewDecoder(input)
	if err := decoder.Decode(&rows); err != nil {
		return nil, fmt.Errorf("read Jan Aushadhi catalogue: %w", err)
	}
	if rows == nil {
		return nil, fmt.Errorf("Jan Aushadhi catalogue must be a JSON array")
	}
	if _, err := decoder.Token(); err != io.EOF {
		return nil, fmt.Errorf("unexpected content after Jan Aushadhi catalogue")
	}
	return NewMatcherFromRows(rows)
}

// NewMatcherFromRows indexes listings that were decoded as part of a larger dataset.
func NewMatcherFromRows(rows []CatalogueRow) (*Matcher, error) {
	matcher := &Matcher{byKey: make(map[string]Result)}
	for _, row := range rows {
		if row.MRP != nil && *row.MRP < 0 {
			return nil, fmt.Errorf("negative pack price for Jan Aushadhi code %q", row.DrugCode)
		}
		code := strings.TrimSpace(row.DrugCode)
		label := row.Name
		// PMBI tender RC-212/2023, annexure XIII, specifies the acid
		// equivalent for code 39. Restrict the correction to the exact row.
		if code == "39" && normalizeText(label) == "amoxycillin 500mg and potassium clavulanate 125mg tablets ip" {
			label = "Amoxycillin 500mg and Clavulanic Acid 125mg Tablets IP"
		}
		product, err := Parse(label)
		if err != nil {
			continue
		}
		key := Key(product)
		if code == "" || key == "" {
			continue
		}
		if _, exists := matcher.byKey[key]; exists {
			continue
		}
		matcher.byKey[key] = Result{
			Generic: row.Name, DrugCode: code, GenericProduct: product, GenericPackLabel: row.UnitSize,
			GenericPricePaise: row.MRP,
			Reason:            "Exact catalogue match on active ingredients, strengths, dosage form and release type.",
		}
	}
	return matcher, nil
}

// Match looks up a complete exact key. The result is a catalogue comparison.
func (m *Matcher) Match(brand Product) (Result, bool) {
	result, ok := m.byKey[Key(brand)]
	if !ok {
		return Result{}, false
	}
	result.GenericProduct.Ingredients = slices.Clone(result.GenericProduct.Ingredients)
	result.GenericPricePaise = copyPrice(result.GenericPricePaise)
	result.BrandPricePaise = copyPrice(brand.PricePaise)
	return result, true
}

// SameFormulation checks the fields of two catalogue products without
// relying on the index or on the ordering of their ingredients.
func SameFormulation(a, b Product) bool {
	if normalizeText(a.Form) != normalizeText(b.Form) ||
		normalizeText(a.Release) != normalizeText(b.Release) ||
		len(a.Ingredients) != len(b.Ingredients) || Key(a) == "" || Key(b) == "" {
		return false
	}
	strengths := make(map[string]string, len(a.Ingredients))
	for _, ingredient := range a.Ingredients {
		strengths[NormalizeIngredientName(ingredient.Name)] = normalizeStrength(ingredient.Strength, ingredient.Unit)
	}
	for _, ingredient := range b.Ingredients {
		if strengths[NormalizeIngredientName(ingredient.Name)] != normalizeStrength(ingredient.Strength, ingredient.Unit) {
			return false
		}
	}
	return true
}

func copyPrice(price *int64) *int64 {
	if price == nil {
		return nil
	}
	value := *price
	return &value
}
