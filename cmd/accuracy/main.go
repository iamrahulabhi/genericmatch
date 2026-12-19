package main

import (
	"flag"
	"fmt"
	"io"
	"os"

	"genericmatch/engine"
	"genericmatch/internal/catalog"
)

type totals struct{ correct, wrong, missed, unsafe int }

func evaluate(out io.Writer, cases []goldenMatch, brands map[string]catalog.Brand, match func(engine.Product) (engine.Result, bool)) totals {
	var count totals
	for _, row := range cases {
		brand := brands[catalog.BrandName(row.Brand)]
		result, matched := match(brand.Product)
		isUnsafe := matched && !engine.SameFormulation(brand.Product, result.GenericProduct)
		switch {
		case isUnsafe:
			count.unsafe++
			count.wrong++
			fmt.Fprintf(out, "WRONG (unsafe) %q: expected %s, got %s (%s)\n", row.Brand, codeLabel(row.ExpectedDrugCode), result.DrugCode, result.Generic)
		case matched && result.DrugCode != row.ExpectedDrugCode:
			count.wrong++
			fmt.Fprintf(out, "WRONG %q: expected %s, got %s (%s)\n", row.Brand, codeLabel(row.ExpectedDrugCode), result.DrugCode, result.Generic)
		case !matched && row.ExpectedDrugCode != "":
			count.missed++
			reason := brand.Issue
			if reason == "" {
				reason = "no exact catalogue key"
			}
			fmt.Fprintf(out, "MISSED %q: expected %s (%s)\n", row.Brand, row.ExpectedDrugCode, reason)
		default:
			count.correct++
		}
	}
	fmt.Fprintf(out, "Correct: %d | Wrong: %d | Missed: %d | Unsafe: %d\n", count.correct, count.wrong, count.missed, count.unsafe)
	return count
}

func codeLabel(code string) string {
	if code == "" {
		return "no match"
	}
	return code
}

func run(out io.Writer, golden, generics, brands string, strict bool) error {
	cases, err := loadGolden(golden)
	if err != nil {
		return err
	}
	genericInput, err := os.Open(generics)
	if err != nil {
		return err
	}
	defer genericInput.Close()
	matcher, err := engine.NewMatcher(genericInput)
	if err != nil {
		return err
	}
	brandInput, err := os.Open(brands)
	if err != nil {
		return err
	}
	defer brandInput.Close()
	names := make([]string, 0, len(cases))
	for _, row := range cases {
		names = append(names, row.Brand)
	}
	selected, err := catalog.LoadBrands(brandInput, names)
	if err != nil {
		return fmt.Errorf("read brands catalogue: %w", err)
	}
	count := evaluate(out, cases, selected, matcher.Match)
	if count.unsafe > 0 {
		return fmt.Errorf("%d unsafe catalogue match(es)", count.unsafe)
	}
	if strict && count.wrong+count.missed > 0 {
		return fmt.Errorf("%d incorrect golden decision(s)", count.wrong+count.missed)
	}
	return nil
}

func main() {
	golden := flag.String("golden", goldenPath, "golden CSV path")
	generics := flag.String("generics", "data/processed/janaushadhi.json", "Jan Aushadhi JSON path")
	brands := flag.String("brands", "data/processed/brands.json", "brand JSON path")
	strict := flag.Bool("strict", false, "fail on any wrong or missed golden decision")
	flag.Parse()
	if err := run(os.Stdout, *golden, *generics, *brands, *strict); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
