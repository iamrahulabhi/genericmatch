package catalog

import (
	"fmt"
	"io"
	"net/url"
	"strings"
	"time"

	"genericmatch/engine"
)

type ceilingEntry struct {
	Formulation string `json:"formulation"`
	Strength    string `json:"strength"`
	Unit        string `json:"unit"`
	Paise       int64  `json:"ceiling_price_paise"`
}

type ceilingIndex struct {
	SourceDate string           `json:"source_date"`
	SourceURL  string           `json:"source_url"`
	Prices     map[string]int64 `json:"prices"`
}

type ceilingAlert struct {
	Paise      int64  `json:"ceiling_price_paise"`
	Unit       string `json:"unit"`
	SourceDate string `json:"source_date"`
}

func readCeilings(input io.Reader) (*ceilingIndex, error) {
	var data struct {
		SourceDate string         `json:"source_date"`
		SourceURL  string         `json:"source_url"`
		Entries    []ceilingEntry `json:"entries"`
	}
	if err := decodeJSON(input, &data); err != nil {
		return nil, fmt.Errorf("read NPPA ceiling prices: %w", err)
	}
	index := &ceilingIndex{SourceDate: data.SourceDate, SourceURL: data.SourceURL, Prices: make(map[string]int64)}
	if !index.validSource() || len(data.Entries) == 0 {
		return nil, fmt.Errorf("NPPA ceiling prices require a source date, HTTPS URL and entries")
	}
	conflicts := make(map[string]bool)
	for i, entry := range data.Entries {
		if entry.Paise <= 0 || strings.TrimSpace(entry.Formulation) == "" ||
			strings.TrimSpace(entry.Strength) == "" || strings.TrimSpace(entry.Unit) == "" {
			return nil, fmt.Errorf("invalid NPPA ceiling entry %d", i+1)
		}
		key := entry.key()
		if key == "" || conflicts[key] {
			continue
		}
		if previous := index.Prices[key]; previous != 0 && previous != entry.Paise {
			delete(index.Prices, key)
			conflicts[key] = true
			continue
		}
		index.Prices[key] = entry.Paise
	}
	return index, nil
}

func (entry ceilingEntry) key() string {
	// Strip only a typographical separator between the release and form.
	strength := strings.NewReplacer(" – ", " ", " — ", " ", " - ", " ").Replace(entry.Strength)
	product, err := engine.Parse(entry.Formulation + " " + strength)
	if err != nil || (product.Form != "tablet" && product.Form != "capsule") ||
		!strings.EqualFold(strings.Join(strings.Fields(entry.Unit), " "), "1 "+product.Form) {
		return ""
	}
	return engine.Key(product)
}

func (index *ceilingIndex) validSource() bool {
	source, err := url.Parse(index.SourceURL)
	_, dateErr := time.Parse(time.DateOnly, index.SourceDate)
	return err == nil && source.Scheme == "https" && source.Host != "" && dateErr == nil
}

func (index *ceilingIndex) aboveCeiling(product engine.Product) *ceilingAlert {
	if index == nil || product.PackSize <= 0 || product.PricePaise == nil ||
		*product.PricePaise <= 0 || (product.Form != "tablet" && product.Form != "capsule") {
		return nil
	}
	ceiling := index.Prices[engine.Key(product)]
	// Compare exactly without rounding the unit price or multiplying into overflow.
	if ceiling <= 0 || (*product.PricePaise-1)/int64(product.PackSize) < ceiling {
		return nil
	}
	return &ceilingAlert{Paise: ceiling, Unit: product.Form, SourceDate: index.SourceDate}
}
