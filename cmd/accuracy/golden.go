package main

import (
	"bufio"
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"os"
	"slices"
	"strings"
)

const goldenPath = "testdata/golden_matches.csv"

type goldenMatch struct {
	Brand            string
	ExpectedDrugCode string // Empty means no exact generic match.
	Notes            string
}

func loadGolden(path string) ([]goldenMatch, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	matches, err := readGolden(file)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return matches, nil
}

func readGolden(input io.Reader) ([]goldenMatch, error) {
	buffer := bufio.NewReader(input)
	if prefix, _ := buffer.Peek(3); string(prefix) == "\uFEFF" {
		buffer.Discard(3)
	}
	reader := csv.NewReader(buffer)
	reader.FieldsPerRecord = 3
	header, err := reader.Read()
	if err != nil {
		return nil, fmt.Errorf("read header: %w", err)
	}
	if !slices.Equal(header, []string{"brand", "expected_drug_code", "notes"}) {
		return nil, errors.New("expected header brand,expected_drug_code,notes")
	}

	var matches []goldenMatch
	for {
		record, err := reader.Read()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, err
		}
		line, _ := reader.FieldPos(0)
		brand := strings.TrimSpace(record[0])
		if brand == "" {
			return nil, fmt.Errorf("line %d: brand is required", line)
		}
		code := strings.TrimSpace(record[1])
		if strings.Trim(code, "0123456789") != "" {
			return nil, fmt.Errorf("line %d: expected_drug_code must contain only digits or be empty", line)
		}
		matches = append(matches, goldenMatch{Brand: brand, ExpectedDrugCode: code, Notes: record[2]})
	}
	if len(matches) == 0 {
		return nil, errors.New("no golden matches")
	}
	return matches, nil
}

func main() {
	matches, err := loadGolden(goldenPath)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Printf("Loaded %d golden match cases\n", len(matches))
}
