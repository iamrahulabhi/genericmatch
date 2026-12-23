package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	"genericmatch/engine"
	"genericmatch/internal/catalog"
)

const noMatch = "No exact generic, ask your pharmacist"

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
		fmt.Fprintln(diagnostics, "When the default local catalogue files are absent, brand lookups use the embedded fictional catalogue. Try \"Example 20 Tablet\".")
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

	useLocalCatalogue := false
	flags.Visit(func(option *flag.Flag) {
		switch option.Name {
		case "brands", "generics", "sources":
			useLocalCatalogue = true
		}
	})
	if !useLocalCatalogue && !catalogueFilesPresent(*brandsPath, *genericsPath, *sourcesPath) {
		index, err := catalog.LoadIndex(strings.NewReader(embeddedIndex))
		if err != nil {
			return fmt.Errorf("read embedded catalogue: %w", err)
		}
		sources := map[string]catalog.PriceSource{
			"brands": index.PriceSource("brands"), "janaushadhi": index.PriceSource("janaushadhi"),
		}
		fmt.Fprintln(out, "Offline demo catalogue (fictional entries and prices).")
		for _, name := range names {
			fmt.Fprintln(out)
			brand, match, matched := index.Lookup(name)
			printBrand(out, name, brand, match, matched, sources)
		}
		return nil
	}

	brandInput, err := os.Open(*brandsPath)
	if err != nil {
		return err
	}
	defer brandInput.Close()
	catalogueNames := make([]string, len(names))
	for i, name := range names {
		catalogueNames[i] = catalog.CatalogueName(name)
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
	var sources map[string]catalog.PriceSource
	if err := json.Unmarshal(sourcesJSON, &sources); err != nil {
		return fmt.Errorf("read price sources: %w", err)
	}
	for i, name := range names {
		if i > 0 {
			fmt.Fprintln(out)
		}
		brand := brands[catalog.BrandName(catalogueNames[i])]
		match, matched := matcher.Match(brand.Product)
		printBrand(out, name, brand, match, matched, sources)
	}
	return nil
}

func catalogueFilesPresent(paths ...string) bool {
	for _, path := range paths {
		info, err := os.Stat(path)
		if err != nil || !info.Mode().IsRegular() {
			return false
		}
	}
	return true
}

func printBrand(out io.Writer, name string, brand catalog.Brand, match engine.Result, matched bool, sources map[string]catalog.PriceSource) {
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
	if !matched {
		fmt.Fprintln(out, noMatch)
		return
	}
	fmt.Fprintf(out, "Generic: %s\nDrug code: %s\n", match.Generic, match.DrugCode)
	printPrice(out, "Generic pack price", match.GenericPackLabel, match.GenericPricePaise, sources["janaushadhi"])
	savings, ok := engine.SavingsPerPack(brand.Product, match)
	if !ok {
		fmt.Fprintln(out, "Savings per brand pack: unavailable (comparable quantities and prices required)")
		return
	}
	fmt.Fprintf(out, "Estimated savings per brand pack (%d units): %d paise\n", brand.Product.PackSize, savings)
}

func printPrice(out io.Writer, label, pack string, price *int64, source catalog.PriceSource) {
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
