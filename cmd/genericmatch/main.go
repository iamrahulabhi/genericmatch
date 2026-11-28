package main

import (
	"flag"
	"fmt"
	"os"

	"genericmatch/engine"
)

func main() {
	brand := flag.Int64("brand-paise", 12000, "price of the example branded pack in paise")
	generic := flag.Int64("generic-paise", 8000, "price of an equal-size generic pack in paise")
	flag.Parse()
	difference, err := engine.PackPriceDifference(*brand, *generic)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Printf("Equal-size pack price difference: %d paise\n", difference)
}
