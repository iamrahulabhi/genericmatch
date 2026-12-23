package catalog

import (
	"bytes"
	"strings"
	"testing"
)

func TestBrowserIndex(t *testing.T) {
	brands := `[
		{"name":"Augmentin 625 Duo Tablet","composition":"Amoxycillin (500mg) + Clavulanic Acid (125mg)","pack_size_label":"strip of 10 tablets","price":22342,"manufacturer":"omit this field"},
		{"name":"Example Tablet","composition":"Amoxycillin (500mg) + Clavulanic Acid (125mg)","pack_size_label":"strip of 10 tablets"},
		{"name":"Example Tablet","composition":"Amoxycillin (250mg)","pack_size_label":"strip of 10 tablets"}
	]`
	generics := `[{"drug_code":"39","generic_name":"Amoxycillin 500mg and Potassium Clavulanate 125mg Tablets IP","unit_size":"6's","mrp":5785,"group":"omit this field"}]`
	sources := `{"brands":{"publisher":"test publisher","download_date":"2020-01-01"},"janaushadhi":{"publisher":"test catalogue","download_date":null}}`
	var out bytes.Buffer
	if err := BuildIndex(&out, strings.NewReader(brands), strings.NewReader(generics), strings.NewReader(sources)); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(out.String(), "omit this field") {
		t.Fatal("unused fields present in browser index")
	}
	index, err := LoadIndex(bytes.NewReader(out.Bytes()))
	if err != nil {
		t.Fatal(err)
	}
	hits := index.Search("augmntin 625", 3)
	if len(hits) != 1 || hits[0].Name != "Augmentin 625 Duo Tablet" || index.Match("augmntin 625").Matched {
		t.Fatalf("search should suggest a brand without matching the mistyped input: %v", hits)
	}
	estimate, err := index.EstimatePrescription([]PrescriptionItem{
		{Brand: "Augmentin 625", TabletsPerDay: "1"},
		{Brand: "Augmentin 625"},
		{Brand: "augmntin 625", TabletsPerDay: "1"},
	})
	if err != nil || estimate.ExactMatches != 2 || estimate.EstimatedRows != 1 ||
		estimate.Monthly.SavingsPaise != 38101 || estimate.Rows[1].Costs != nil || estimate.Rows[2].Matched {
		t.Fatalf("unexpected prescription estimate: %#v, %v", estimate, err)
	}
	pharmacist := estimate.Rows[1].Pharmacist
	if pharmacist == nil || pharmacist.DrugCode != "39" || pharmacist.Form != "tablet" ||
		len(pharmacist.Ingredients) != 2 || pharmacist.Ingredients[0].Strength != 500 ||
		pharmacist.Ingredients[1].Strength != 125 || index.Match("Augmentin 625").Pharmacist == nil ||
		estimate.Rows[2].Pharmacist != nil {
		t.Fatalf("unexpected pharmacist details: %+v", pharmacist)
	}
	tests := []struct{ name, code string }{
		{"Augmentin 625", "39"}, {"augmentin 625 duo tablet", "39"}, {"Augmentin 62", ""}, {"Example Tablet", ""},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got := index.Match(test.name)
			if got.Matched != (test.code != "") || got.DrugCode != test.code || got.Reason == "" {
				t.Fatalf("unexpected match result: %#v", got)
			}
			if got.Matched && (got.SavingsPaise == nil || *got.SavingsPaise != 12700 ||
				got.BrandPriceSource == nil || got.BrandPriceSource.DownloadDate != "2020-01-01") {
				t.Fatalf("missing or incorrect savings and provenance: %#v", got)
			}
		})
	}
}

func TestLoadIndexRejectsInvalidInput(t *testing.T) {
	for _, input := range []string{
		`null`, `{`, `{"version":2,"brands":[],"generics":[]}`,
		`{"version":1,"brands":[]}`, `{"version":1,"brands":[],"generics":[]} {}`,
		`{"version":1,"brands":[],"generics":[{"drug_code":"1","mrp":-1}]}`,
	} {
		if _, err := LoadIndex(strings.NewReader(input)); err == nil {
			t.Errorf("accepted %s", input)
		}
	}
}

func TestFamilyCatalogueDetails(t *testing.T) {
	var out bytes.Buffer
	const brands = `[
		{"name":"Alias 20 Tablet","composition":"Amoxycillin (20mg)","pack_size_label":"strip of 10 tablets"},
		{"name":"Several Packs Tablet","composition":"Amoxicillin (20mg)","pack_size_label":"strip of 10 tablets"},
		{"name":"Several Packs Tablet","composition":"Amoxicillin (20mg)","pack_size_label":"strip of 15 tablets"}
	]`
	if err := BuildIndex(&out, strings.NewReader(brands), strings.NewReader("[]"), strings.NewReader("{}")); err != nil {
		t.Fatal(err)
	}
	index, err := LoadIndex(&out)
	if err != nil {
		t.Fatal(err)
	}
	estimate, err := index.EstimatePrescription([]PrescriptionItem{
		{Brand: "Alias 20 Tablet"}, {Brand: "Several Packs Tablet"}, {Brand: "Unknown Tablet"},
	})
	if err != nil {
		t.Fatal(err)
	}
	for i, want := range []struct {
		ingredients string
		pack        int
	}{{"amoxicillin", 10}, {"amoxicillin", 0}, {"", 0}} {
		row := estimate.Rows[i]
		if row.Matched || strings.Join(row.Ingredients, ",") != want.ingredients || row.TabletsInPack != want.pack {
			t.Errorf("row %d = %+v, want verified ingredients %q and pack %d", i, row, want.ingredients, want.pack)
		}
	}
}
