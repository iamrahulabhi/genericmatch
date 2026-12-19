package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"math/big"
	"os"
	"regexp"
	"strconv"
	"strings"

	"genericmatch/engine"
	"genericmatch/internal/catalog"
)

const noMatch = "No exact generic, ask your pharmacist"

type priceSource struct {
	Publisher    string `json:"publisher"`
	URL          string `json:"source_url"`
	DownloadDate string `json:"download_date"`
}

func main() {
	if err := run(os.Args[1:], os.Stdout, os.Stderr); err != nil && !errors.Is(err, flag.ErrHelp) {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(args []string, out, diagnostics io.Writer) error {
	flags := flag.NewFlagSet("genericmatch", flag.ContinueOnError)
	flags.SetOutput(diagnostics)
	brandsPath := flags.String("brands", "data/processed/brands.json", "brand catalogue JSON")
	genericsPath := flags.String("generics", "data/processed/janaushadhi.json", "Jan Aushadhi catalogue JSON")
	sourcesPath := flags.String("sources", "data/sources.json", "catalogue provenance JSON")
	exampleBrand := flags.Int64("brand-paise", 12000, "branded price in the equal-pack example")
	exampleGeneric := flags.Int64("generic-paise", 8000, "generic price in the equal-pack example")
	flags.Usage = func() {
		fmt.Fprintln(diagnostics, `Usage: genericmatch [options] "Augmentin 625" "Pan 40"`)
		flags.PrintDefaults()
	}
	if err := flags.Parse(args); err != nil {
		return err
	}
	names := flags.Args()
	if len(names) == 0 {
		difference, err := engine.PackPriceDifference(*exampleBrand, *exampleGeneric)
		if err != nil {
			return err
		}
		fmt.Fprintf(out, "Equal-size pack price difference: %d paise\n", difference)
		return nil
	}

	brandInput, err := os.Open(*brandsPath)
	if err != nil {
		return err
	}
	defer brandInput.Close()
	catalogueNames := make([]string, len(names))
	for i, name := range names {
		catalogueNames[i] = catalogueName(name)
	}
	brands, err := catalog.LoadBrands(brandInput, catalogueNames)
	if err != nil {
		return fmt.Errorf("read brand catalogue: %w", err)
	}
	genericInput, err := os.Open(*genericsPath)
	if err != nil {
		return err
	}
	defer genericInput.Close()
	matcher, err := engine.NewMatcher(genericInput)
	if err != nil {
		return err
	}
	sourcesJSON, err := os.ReadFile(*sourcesPath)
	if err != nil {
		return err
	}
	var sources map[string]priceSource
	if err := json.Unmarshal(sourcesJSON, &sources); err != nil {
		return fmt.Errorf("read price sources: %w", err)
	}
	for i, name := range names {
		if i > 0 {
			fmt.Fprintln(out)
		}
		printBrand(out, name, brands[catalog.BrandName(catalogueNames[i])], matcher, sources)
	}
	return nil
}

func catalogueName(name string) string {
	if strings.EqualFold(name, "Augmentin 625") {
		return "Augmentin 625 Duo Tablet"
	}
	return name
}

func printBrand(out io.Writer, name string, brand catalog.Brand, matcher *engine.Matcher, sources map[string]priceSource) {
	if brand.Name != "" {
		name = brand.Name
	}
	fmt.Fprintf(out, "Brand: %s\n", name)
	if brand.Composition != "" {
		fmt.Fprintf(out, "Composition: %s\n", brand.Composition)
	}
	if brand.Issue != "" {
		fmt.Fprintln(out, noMatch)
		return
	}
	printPrice(out, "Brand pack price", brand.Pack, brand.Product.PricePaise, sources["brands"])
	match, ok := matcher.Match(brand.Product)
	if !ok {
		fmt.Fprintln(out, noMatch)
		return
	}
	fmt.Fprintf(out, "Generic: %s\nDrug code: %s\n", match.Generic, match.DrugCode)
	printPrice(out, "Generic pack price", match.GenericPackLabel, match.GenericPricePaise, sources["janaushadhi"])
	savings, ok := savingsPerPack(brand.Product, match)
	if !ok {
		fmt.Fprintln(out, "Savings per brand pack: unavailable (comparable quantities and prices required)")
		return
	}
	fmt.Fprintf(out, "Estimated savings per brand pack (%d units): %d paise\n", brand.Product.PackSize, savings)
}

func printPrice(out io.Writer, label, pack string, price *int64, source priceSource) {
	if price == nil || *price <= 0 {
		fmt.Fprintf(out, "%s: unavailable\n", label)
		return
	}
	publisher := source.Publisher
	if publisher == "" {
		publisher = source.URL
	}
	if publisher == "" {
		publisher = "source unavailable"
	}
	date := source.DownloadDate
	if date == "" {
		date = "unavailable"
	}
	fmt.Fprintf(out, "%s: %d paise (%s, %s, retrieval date %s)\n", label, *price, pack, publisher, date)
}

var genericCount = regexp.MustCompile(`^([1-9][0-9]*)(?:['’]s|['’])?$`)

func savingsPerPack(brand engine.Product, match engine.Result) (int64, bool) {
	if brand.Form != "tablet" && brand.Form != "capsule" ||
		brand.PackSize <= 0 || match.BrandPricePaise == nil || match.GenericPricePaise == nil ||
		*match.BrandPricePaise <= 0 || *match.GenericPricePaise <= 0 {
		return 0, false
	}
	pack := genericCount.FindStringSubmatch(strings.TrimSpace(match.GenericPackLabel))
	if pack == nil {
		return 0, false
	}
	count, err := strconv.ParseInt(pack[1], 10, 64)
	if err != nil || match.GenericProduct.PackSize != 0 && int64(match.GenericProduct.PackSize) != count {
		return 0, false
	}
	// Scale the generic pack price to the brand pack quantity and round once.
	price := new(big.Rat).SetInt64(*match.GenericPricePaise)
	price.Mul(price, big.NewRat(int64(brand.PackSize), count))
	comparable, err := strconv.ParseInt(price.FloatString(0), 10, 64)
	if err != nil {
		return 0, false
	}
	savings, err := engine.PackPriceDifference(*match.BrandPricePaise, comparable)
	return savings, err == nil
}
