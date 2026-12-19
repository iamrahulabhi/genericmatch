package engine

import (
	"reflect"
	"testing"
)

func TestParse(t *testing.T) {
	amox := Ingredient{"amoxycillin", 500, "mg"}
	clav := Ingredient{"clavulanic acid", 125, "mg"}
	third := Ingredient{"paracetamol", 250, "mg"}
	tests := []struct {
		label string
		want  Product
	}{
		{"Paracetamol Tablets IP 500 mg", Product{[]Ingredient{{"paracetamol", 500, "mg"}}, "tablet", "plain", 0, nil}},
		{"Paracetamol 650mg Tablet", Product{[]Ingredient{{"paracetamol", 650, "mg"}}, "tablet", "plain", 0, nil}},
		{"  Amlodipine\t2.5 MG \n Tablets 10's  ", Product{[]Ingredient{{"amlodipine", 2.5, "mg"}}, "tablet", "plain", 10, nil}},
		{"Pregabalin Capsules I.P. 75 mg", Product{[]Ingredient{{"pregabalin", 75, "mg"}}, "capsule", "plain", 0, nil}},
		{"Cephalexin 250 mg Capsules 15’s", Product{[]Ingredient{{"cephalexin", 250, "mg"}}, "capsule", "plain", 15, nil}},
		{"Fluconazole 150 mg Tablet 1 count", Product{[]Ingredient{{"fluconazole", 150, "mg"}}, "tablet", "plain", 1, nil}},
		{"Amoxycillin + Clavulanic acid (500 mg + 125 mg) Tablets IP 10's", Product{[]Ingredient{amox, clav}, "tablet", "plain", 10, nil}},
		{"Amoxycillin (500mg) + Clavulanic Acid (125mg)", Product{[]Ingredient{amox, clav}, "", "", 0, nil}},
		{"Amoxycillin 500mg and Clavulanic Acid 125mg Tablets", Product{[]Ingredient{amox, clav}, "tablet", "plain", 0, nil}},
		{"Amoxycillin(500mg) & Clavulanic Acid(125mg) Capsules", Product{[]Ingredient{amox, clav}, "capsule", "plain", 0, nil}},
		{"Amoxycillin 500mg, Clavulanic Acid 125mg and Paracetamol 250mg Tablets", Product{[]Ingredient{amox, clav, third}, "tablet", "plain", 0, nil}},
		{"Amoxycillin + Clavulanic acid + Paracetamol (500 mg + 125 mg + 250 mg) Tablets", Product{[]Ingredient{amox, clav, third}, "tablet", "plain", 0, nil}},
		{"Amoxycillin (500mg) + Clavulanic acid (125mg) + Paracetamol (250mg)", Product{[]Ingredient{amox, clav, third}, "", "", 0, nil}},
		{"Thyroxine Sodium Tablets IP 25mcg", Product{[]Ingredient{{"thyroxine sodium", 25, "mcg"}}, "tablet", "plain", 0, nil}},
		{"Thyroxine Sodium 50 µg Tablet", Product{[]Ingredient{{"thyroxine sodium", 50, "mcg"}}, "tablet", "plain", 0, nil}},
		{"Vitamin B12 (500 μg)", Product{[]Ingredient{{"vitamin b12", 500, "mcg"}}, "", "", 0, nil}},
		{"Cefotaxime Injection 1 g", Product{[]Ingredient{{"cefotaxime", 1, "g"}}, "injection", "plain", 0, nil}},
		{"Example Oil Drops 1 ml", Product{[]Ingredient{{"example oil", 1, "ml"}}, "drops", "plain", 0, nil}},
		{"Cholecalciferol 60000 IU Capsule", Product{[]Ingredient{{"cholecalciferol", 60000, "IU"}}, "capsule", "plain", 0, nil}},
		{"Heparin 5000 iu/ml Injection", Product{[]Ingredient{{"heparin", 5000, "IU/ml"}}, "injection", "plain", 0, nil}},
		{"Paracetamol Syrup IP 120mg/5ml", Product{[]Ingredient{{"paracetamol", 120, "mg/5ml"}}, "syrup", "plain", 0, nil}},
		{"Paracetamol 120 mg per 5 mL Syrup", Product{[]Ingredient{{"paracetamol", 120, "mg/5ml"}}, "syrup", "plain", 0, nil}},
		{"Cetirizine (5 mg per 5.0 ml) Oral Syrup", Product{[]Ingredient{{"cetirizine", 5, "mg/5ml"}}, "syrup", "plain", 0, nil}},
		{"Cefixime Oral Suspension IP 50mg per 5ml", Product{[]Ingredient{{"cefixime", 50, "mg/5ml"}}, "suspension", "plain", 0, nil}},
		{"Diclofenac Sodium Injection IP 25mg per ml", Product{[]Ingredient{{"diclofenac sodium", 25, "mg/ml"}}, "injection", "plain", 0, nil}},
		{"Ondansetron Injection 2 mg/1 ml", Product{[]Ingredient{{"ondansetron", 2, "mg/ml"}}, "injection", "plain", 0, nil}},
		{"Ingredient A 5 mg/5ml + Ingredient B 2 mg/5ml Syrup", Product{[]Ingredient{{"ingredient a", 5, "mg/5ml"}, {"ingredient b", 2, "mg/5ml"}}, "syrup", "plain", 0, nil}},
		{"Example Oral Drops 10 mg/ml", Product{[]Ingredient{{"example", 10, "mg/ml"}}, "drops", "plain", 0, nil}},
		{"Example 10 mg Cream", Product{[]Ingredient{{"example", 10, "mg"}}, "cream", "plain", 0, nil}},
		{"Example 10 mg Gel", Product{[]Ingredient{{"example", 10, "mg"}}, "other", "", 0, nil}},
		{"Metformin 500mg Tablet SR", Product{[]Ingredient{{"metformin", 500, "mg"}}, "tablet", "SR", 0, nil}},
		{"Metformin Hydrochloride (Sustained-Release) Tablets IP 1000 mg", Product{[]Ingredient{{"metformin hydrochloride", 1000, "mg"}}, "tablet", "SR", 0, nil}},
		{"Metoprolol 50 mg ER Tablet", Product{[]Ingredient{{"metoprolol", 50, "mg"}}, "tablet", "ER", 0, nil}},
		{"Metoprolol Extended Release Tablets 25mg", Product{[]Ingredient{{"metoprolol", 25, "mg"}}, "tablet", "ER", 0, nil}},
		{"Gliclazide 30mg Tablet MR", Product{[]Ingredient{{"gliclazide", 30, "mg"}}, "tablet", "MR", 0, nil}},
		{"Gliclazide Modified Release Tablet 60mg", Product{[]Ingredient{{"gliclazide", 60, "mg"}}, "tablet", "MR", 0, nil}},
		{"Carbamazepine 200mg Tablets CR", Product{[]Ingredient{{"carbamazepine", 200, "mg"}}, "tablet", "CR", 0, nil}},
		{"Carbamazepine Controlled Release Tablets 200mg", Product{[]Ingredient{{"carbamazepine", 200, "mg"}}, "tablet", "CR", 0, nil}},
		{"Paracetamol 500mg Immediate Release Tablet", Product{[]Ingredient{{"paracetamol", 500, "mg"}}, "tablet", "plain", 0, nil}},
		{"Amoxycillin 500 mg + Clavulanic Acid 125 mg Tablets ER", Product{[]Ingredient{amox, clav}, "tablet", "ER", 0, nil}},
		{"5-Fluorouracil (50mg/ml)", Product{[]Ingredient{{"5-fluorouracil", 50, "mg/ml"}}, "", "", 0, nil}},
		{"Clotrimazole Cream IP 1% w/w", Product{[]Ingredient{{"clotrimazole", 1, "%w/w"}}, "cream", "plain", 0, nil}},
		{"Clobetasol Propionate Cream IP 0.05 % w/w", Product{[]Ingredient{{"clobetasol propionate", 0.05, "%w/w"}}, "cream", "plain", 0, nil}},
		{"Clotrimazole 1% w/v and Selenium Sulfide 2.5% w/v Suspension", Product{[]Ingredient{{"clotrimazole", 1, "%w/v"}, {"selenium sulfide", 2.5, "%w/v"}}, "suspension", "plain", 0, nil}},
		{"Clindamycin 1%w/w and Nicotinamide 4%w/w Gel", Product{[]Ingredient{{"clindamycin", 1, "%w/w"}, {"nicotinamide", 4, "%w/w"}}, "other", "", 0, nil}},
		{"Ketoconazole Lotion 2% w/v", Product{[]Ingredient{{"ketoconazole", 2, "%w/v"}}, "other", "", 0, nil}},
		{"Bimatoprost Ophthalmic Solution 0.03% w/v", Product{[]Ingredient{{"bimatoprost", 0.03, "%w/v"}}, "other", "", 0, nil}},
		{"Cisplatin Injection IP 10 mg per10ml", Product{[]Ingredient{{"cisplatin", 10, "mg/10ml"}}, "injection", "plain", 0, nil}},
		{"Colistimethate Sodium for Injection IP 4.5 Million IU", Product{[]Ingredient{{"colistimethate sodium", 4500000, "IU"}}, "other", "", 0, nil}},
		{"Example 5mg/g Cream", Product{[]Ingredient{{"example", 5, "mg/g"}}, "cream", "plain", 0, nil}},
		{"Example 2 % v / v Solution", Product{[]Ingredient{{"example", 2, "%v/v"}}, "other", "", 0, nil}},
	}
	for _, test := range tests {
		t.Run(test.label, func(t *testing.T) {
			got, err := Parse(test.label)
			if err != nil || !reflect.DeepEqual(got, test.want) {
				t.Fatalf("Parse(%q) = %#v, %v; want %#v", test.label, got, err, test.want)
			}
		})
	}
}

func TestParseRejectsUnparseableLabels(t *testing.T) {
	tests := []string{
		"", "   ", "Paracetamol Tablets", "500 mg Tablets", "Paracetamol 500 Tablets",
		"Paracetamol 0mg Tablets", "Paracetamol -500mg Tablets", "Paracetamol 5.1.2mg Tablets",
		"Example 10 xyz Cream", "Example 2% Cream", "Example 5 mg/0 ml Syrup",
		"Example 5 mg/5 Syrup", "Example 2% w/w per 5 ml Syrup",
		"Amoxycillin + Clavulanic Acid (500 mg)", "Amoxycillin (500mg) +",
		"Amoxycillin (500mg + 125mg)", "Paracetamol (500mg", "Paracetamol 500mg)",
		"Example 5mg 10mg Tablets", "Example 5 mg 10 mg Tablets",
		"Example 10mg Tablets Capsules", "Example 10mg Tablet SR ER",
		"Example 10mg Tablet 0's", "Example 10mg Tablet 999999999999999999999's",
		"Example Gastro-resistant 10mg Tablet", "Example 10mg Enteric Coated Tablet",
		"Example 10mg Prolonged Release Tablet", "Example Eye Drops 10mg/ml",
		"Example 10mg SR + Other 2mg Tablets", "Example 10mg and Other 2mg (SR) Tablets",
		"123-45 10mg", "Example 10mg Dispersible Tablet",
		"Calamine Lotion IP", "Tramadol HCl Injection 50mg 1 ml",
		"Co-trimoxazole (Sulphamethoxazole 200mg and Trimethoprim 40mg per 5ml) Oral Suspension IP",
	}
	for _, label := range tests {
		t.Run(label, func(t *testing.T) {
			if got, err := Parse(label); err == nil || !reflect.DeepEqual(got, Product{}) {
				t.Fatalf("Parse(%q) = %#v, %v; want zero product and an error", label, got, err)
			}
		})
	}
}
