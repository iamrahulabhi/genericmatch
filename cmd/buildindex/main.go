package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"genericmatch/internal/catalog"
)

func main() {
	brands := flag.String("brands", "data/processed/brands.json", "brand catalogue JSON")
	generics := flag.String("generics", "data/processed/janaushadhi.json", "Jan Aushadhi catalogue JSON")
	sources := flag.String("sources", "data/sources.json", "catalogue provenance JSON")
	output := flag.String("out", "data/processed/index.json", "combined index output")
	flag.Parse()
	if err := build(*output, *brands, *generics, *sources); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Printf("Wrote %s\n", *output)
}

func build(output, brands, generics, sources string) error {
	inputs := make([]*os.File, 0, 3)
	for _, path := range []string{brands, generics, sources} {
		file, err := os.Open(path)
		if err != nil {
			return err
		}
		defer file.Close()
		inputs = append(inputs, file)
	}
	dir := filepath.Dir(output)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}
	temp, err := os.CreateTemp(dir, ".index-*.json")
	if err != nil {
		return err
	}
	defer os.Remove(temp.Name())
	defer temp.Close()
	if err := catalog.BuildIndex(temp, inputs[0], inputs[1], inputs[2]); err != nil {
		return err
	}
	if err := temp.Close(); err != nil {
		return err
	}
	return os.Rename(temp.Name(), output)
}
