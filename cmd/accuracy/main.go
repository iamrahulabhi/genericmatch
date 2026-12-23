package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"time"

	"genericmatch/engine"
	"genericmatch/internal/catalog"
)

type totals struct{ correct, wrong, missed, unsafe int }

type evaluation struct {
	totals
	groups map[string]totals
}

func evaluate(out io.Writer, cases []goldenMatch, brands map[string]catalog.Brand, match func(engine.Product) (engine.Result, bool), groups map[string]string) evaluation {
	count := evaluation{groups: make(map[string]totals)}
	for _, row := range cases {
		brand := brands[catalog.BrandName(row.Brand)]
		result, matched := match(brand.Product)
		isUnsafe := matched && !engine.SameFormulation(brand.Product, result.GenericProduct)
		var outcome totals
		switch {
		case isUnsafe:
			outcome.unsafe++
			outcome.wrong++
			fmt.Fprintf(out, "WRONG (unsafe) %q: expected %s, got %s (%s)\n", row.Brand, codeLabel(row.ExpectedDrugCode), result.DrugCode, result.Generic)
		case matched && result.DrugCode != row.ExpectedDrugCode:
			outcome.wrong++
			fmt.Fprintf(out, "WRONG %q: expected %s, got %s (%s)\n", row.Brand, codeLabel(row.ExpectedDrugCode), result.DrugCode, result.Generic)
		case !matched && row.ExpectedDrugCode != "":
			outcome.missed++
			reason := brand.Issue
			if reason == "" {
				reason = "no exact catalogue key"
			}
			fmt.Fprintf(out, "MISSED %q: expected %s (%s)\n", row.Brand, row.ExpectedDrugCode, reason)
		default:
			outcome.correct++
		}
		group := therapyGroup(row.ExpectedDrugCode, groups)
		groupCount := count.groups[group]
		groupCount.add(outcome)
		count.groups[group] = groupCount
		count.totals.add(outcome)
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

func run(out io.Writer, golden, generics, brands string, strict bool, reportPath, reportLabel string) error {
	cases, err := loadGolden(golden)
	if err != nil {
		return err
	}
	genericInput, err := os.Open(generics)
	if err != nil {
		return err
	}
	defer genericInput.Close()
	rows, groups, err := readTherapyGroups(genericInput)
	if err != nil {
		return err
	}
	matcher, err := engine.NewMatcherFromRows(rows)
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
	count := evaluate(out, cases, selected, matcher.Match, groups)
	if reportPath != "" {
		if err := os.WriteFile(reportPath, []byte(count.markdown(time.Now(), reportLabel)), 0644); err != nil {
			return fmt.Errorf("write accuracy report: %w", err)
		}
	}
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
	report := flag.String("report", "docs/accuracy.md", "Markdown report path (empty disables writing)")
	label := flag.String("report-label", "Golden catalogue", "describe the input set in the report")
	flag.Parse()
	if err := run(os.Stdout, *golden, *generics, *brands, *strict, *report, *label); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
