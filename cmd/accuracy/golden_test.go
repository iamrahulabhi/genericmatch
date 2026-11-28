package main

import (
	"reflect"
	"strings"
	"testing"
)

func TestReadGolden(t *testing.T) {
	const header = "brand,expected_drug_code,notes\n"
	cases := []struct {
		name string
		csv  string
		want []goldenMatch
		err  string
	}{
		{"matches and abstentions", header + "\"Brand, A\",001,\"line one\nline two\"\r\n Brand B ,,\r\n",
			[]goldenMatch{{"Brand, A", "001", "line one\nline two"}, {"Brand B", "", ""}}, ""},
		{"BOM and quoted header", "\uFEFF\"brand\",expected_drug_code,notes\nBrand A,7,\n",
			[]goldenMatch{{"Brand A", "7", ""}}, ""},
		{"empty input", "", nil, "read header"},
		{"bad header", "brand,code,notes\n", nil, "expected header"},
		{"no cases", header, nil, "no golden matches"},
		{"short row", header + "Brand A,7\n", nil, "wrong number of fields"},
		{"long row", header + "Brand A,7,notes,extra\n", nil, "wrong number of fields"},
		{"malformed quotes", header + "Brand A,7,\"note\n", nil, "extraneous or missing"},
		{"empty brand", header + " ,7,notes\n", nil, "line 2: brand is required"},
		{"invalid code", header + "Brand A,7X,notes\n", nil, "line 2: expected_drug_code"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := readGolden(strings.NewReader(tc.csv))
			if tc.err != "" {
				if err == nil || !strings.Contains(err.Error(), tc.err) || got != nil {
					t.Fatalf("got %v, %v; want nil and error containing %q", got, err, tc.err)
				}
				return
			}
			if err != nil || !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("got %v, %v; want %v, nil", got, err, tc.want)
			}
		})
	}
}
