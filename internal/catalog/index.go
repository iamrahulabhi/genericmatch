package catalog

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"
	"sync"

	"genericmatch/engine"
)

const indexVersion = 1

// PriceSource describes the provenance of prices in a catalogue snapshot.
type PriceSource struct {
	Publisher    string `json:"publisher"`
	URL          string `json:"source_url"`
	DownloadDate string `json:"download_date"`
}

type indexFile struct {
	Version  int                    `json:"version"`
	Brands   []BrandRow             `json:"brands"`
	Generics []engine.CatalogueRow  `json:"generics"`
	Sources  map[string]PriceSource `json:"sources"`
	Ceilings *ceilingIndex          `json:"ceilings,omitempty"`
}

// BuildIndex writes the catalogue fields consumed by the browser.
func BuildIndex(out io.Writer, brands, generics, sources io.Reader) error {
	return BuildIndexWithCeilings(out, brands, generics, sources, nil)
}

// BuildIndexWithCeilings optionally adds compiled NPPA ceilings to the browser index.
func BuildIndexWithCeilings(out io.Writer, brands, generics, sources, ceilings io.Reader) error {
	data := indexFile{Version: indexVersion}
	if err := decodeJSON(brands, &data.Brands); err != nil {
		return fmt.Errorf("read brands JSON: %w", err)
	}
	if err := decodeJSON(generics, &data.Generics); err != nil {
		return fmt.Errorf("read Jan Aushadhi JSON: %w", err)
	}
	if data.Brands == nil || data.Generics == nil {
		return errors.New("both catalogues must be JSON arrays")
	}
	if err := decodeJSON(sources, &data.Sources); err != nil {
		return fmt.Errorf("read price sources: %w", err)
	}
	if _, err := engine.NewMatcherFromRows(data.Generics); err != nil {
		return err
	}
	if ceilings != nil {
		var err error
		data.Ceilings, err = readCeilings(ceilings)
		if err != nil {
			return err
		}
	}
	return json.NewEncoder(out).Encode(data)
}

// BrowserIndex holds the locally loaded catalogue and its exact-match index.
type BrowserIndex struct {
	brands     map[string][]BrandRow
	matcher    *engine.Matcher
	sources    map[string]PriceSource
	ceilings   *ceilingIndex
	searchOnce sync.Once
	search     *engine.SearchIndex
}

// Search suggests catalogue names. The search index is built on first use.
func (index *BrowserIndex) Search(query string, limit int) []engine.Hit {
	if limit <= 0 || strings.TrimSpace(query) == "" {
		return []engine.Hit{}
	}
	index.searchOnce.Do(func() {
		names := make([]string, 0, len(index.brands))
		for _, rows := range index.brands {
			names = append(names, rows[0].Name)
		}
		index.search = engine.NewSearchIndex(names)
	})
	return index.search.Search(query, limit)
}

// LoadIndex constructs an index from the combined browser JSON.
func LoadIndex(input io.Reader) (*BrowserIndex, error) {
	var data indexFile
	if err := decodeJSON(input, &data); err != nil {
		return nil, err
	}
	if data.Version != indexVersion || data.Brands == nil || data.Generics == nil {
		return nil, errors.New("unsupported or incomplete catalogue index")
	}
	matcher, err := engine.NewMatcherFromRows(data.Generics)
	if err != nil {
		return nil, err
	}
	brands := make(map[string][]BrandRow, len(data.Brands))
	for _, row := range data.Brands {
		name := BrandName(row.Name)
		brands[name] = append(brands[name], row)
	}
	if data.Ceilings != nil && !data.Ceilings.validSource() {
		return nil, errors.New("invalid ceiling price source")
	}
	return &BrowserIndex{brands: brands, matcher: matcher, sources: data.Sources, ceilings: data.Ceilings}, nil
}

// BrowserMatch contains the catalogue result and both price sources.
type BrowserMatch struct {
	Matched            bool                `json:"matched"`
	Brand              string              `json:"brand"`
	Composition        string              `json:"composition,omitempty"`
	Generic            string              `json:"generic,omitempty"`
	DrugCode           string              `json:"drug_code,omitempty"`
	BrandPack          string              `json:"brand_pack,omitempty"`
	GenericPack        string              `json:"generic_pack,omitempty"`
	BrandPricePaise    *int64              `json:"brand_price_paise,omitempty"`
	GenericPricePaise  *int64              `json:"generic_price_paise,omitempty"`
	SavingsPaise       *int64              `json:"savings_per_brand_pack_paise,omitempty"`
	BrandPriceSource   *PriceSource        `json:"brand_price_source,omitempty"`
	GenericPriceSource *PriceSource        `json:"generic_price_source,omitempty"`
	Reason             string              `json:"reason"`
	Ceiling            *ceilingAlert       `json:"ceiling,omitempty"`
	Pharmacist         *PharmacistMedicine `json:"pharmacist,omitempty"`
}

// Lookup returns the exact brand record and generic match, if present.
func (index *BrowserIndex) Lookup(name string) (Brand, engine.Result, bool) {
	brand := index.findBrand(name)
	if brand.Name == "" || brand.Issue != "" {
		return brand, engine.Result{}, false
	}
	match, ok := index.matcher.Match(brand.Product)
	return brand, match, ok
}

// PriceSource returns the provenance for a catalogue in the index.
func (index *BrowserIndex) PriceSource(key string) PriceSource {
	return index.sources[key]
}

func (index *BrowserIndex) Match(name string) BrowserMatch {
	result := BrowserMatch{Brand: name, Reason: "No exact generic, ask your pharmacist"}
	brand, match, ok := index.Lookup(name)
	if brand.Name == "" || brand.Issue != "" {
		return result
	}
	result.Brand, result.Composition = brand.Name, brand.Composition
	result.Ceiling = index.ceilings.aboveCeiling(brand.Product)
	if ok || result.Ceiling != nil {
		result.BrandPack = brand.Pack
		if price := brand.Product.PricePaise; price != nil && *price > 0 {
			source := index.sources["brands"]
			paise := *price
			result.BrandPricePaise, result.BrandPriceSource = &paise, &source
		}
	}
	if !ok {
		return result
	}
	result.Matched, result.Generic, result.DrugCode = true, match.Generic, match.DrugCode
	result.Pharmacist = pharmacistMedicine(match)
	result.GenericPack = match.GenericPackLabel
	result.Reason = match.Reason
	if match.GenericPricePaise != nil && *match.GenericPricePaise > 0 {
		source := index.sources["janaushadhi"]
		result.GenericPricePaise, result.GenericPriceSource = match.GenericPricePaise, &source
	}
	if savings, ok := engine.SavingsPerPack(brand.Product, match); ok {
		result.SavingsPaise = &savings
	}
	return result
}

func (index *BrowserIndex) findBrand(name string) Brand {
	var brand Brand
	for i, row := range index.brands[BrandName(CatalogueName(name))] {
		brand = selectBrand(brand, row, i > 0)
	}
	return brand
}

func decodeJSON(input io.Reader, value any) error {
	decoder := json.NewDecoder(input)
	if err := decoder.Decode(value); err != nil {
		return err
	}
	if _, err := decoder.Token(); err != io.EOF {
		return errors.New("unexpected content after JSON value")
	}
	return nil
}
