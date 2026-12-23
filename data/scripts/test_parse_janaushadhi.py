import json
import unittest
from unittest.mock import MagicMock, patch

from parse_janaushadhi import INPUT, OUTPUT, parse_input, parse_mrp, parse_pdf, parse_rows, summarize


def test_official_csv_export(tmp_path):
    source = tmp_path / "pmbi.csv"
    source.write_text(
        "Sr No,Drug Code,Generic Name,Unit Size,MRP,Group Name\n"
        '1,001,"Example, 5 mg",10,12.50,Example group\n',
        encoding="utf-8",
    )
    assert parse_input(source) == [{
        "drug_code": "001", "generic_name": "Example, 5 mg",
        "unit_size": "10", "mrp": 1250, "group": "Example group",
    }]


HEADER = ["S.No.", "Drug Code", "Name of the Product", "Unit\nSize", "MRP", "Therapeutic Group"]
REORDERED_HEADER = ["Sr. No.", "Drug Code", "Generic Name", "Pack Size", "Group Name", "MRP (Rs.)"]
PAGE_ONE = [
    ["Price list"],
    HEADER,
    ["1", "001", "Example\nTablet", "10", None, None],
]
PAGE_TWO = [
    REORDERED_HEADER,
    [None, None, "5 mg", None, "Example group", "₹12.50"],
    ["2", "002", "Another\nExample", "5", "Example group", "7.2"],
]


class ParseTests(unittest.TestCase):
    def test_mrp_conversion(self):
        cases = [
            ("₹12.50", 1250), ("Rs. 7.2", 720), ("INR 2", 200),
            ("1,234.56", 123456), ("1,23,456.00", 12345600),
            ("0.00", 0), ("", None), ("-2", None), ("1.234", None),
            ("1,23.50", None), ("12 50", None),
        ]
        for value, expected in cases:
            with self.subTest(value=value):
                self.assertEqual(parse_mrp(value), expected)

    def test_pages_and_repeated_headers(self):
        document = MagicMock()
        pages = document.__enter__.return_value.pages = [MagicMock(), MagicMock()]
        pages[0].extract_tables.return_value = [PAGE_ONE]
        pages[1].extract_tables.return_value = [PAGE_TWO]
        with patch("pdfplumber.open", return_value=document) as open_pdf:
            rows = parse_pdf(INPUT)
        open_pdf.assert_called_once_with(INPUT)
        self.assertEqual(rows, [
            {
                "drug_code": "001", "generic_name": "Example Tablet 5 mg",
                "unit_size": "10", "mrp": 1250, "group": "Example group",
            },
            {
                "drug_code": "002", "generic_name": "Another Example",
                "unit_size": "5", "mrp": 720, "group": "Example group",
            },
        ])

    def test_summary_reports_anomalies(self):
        cases = [
            ([], (0, 0, [])),
            ([HEADER, ["1", "101", "Example", "10", "0", "Group"]], (1, 0, [])),
            ([HEADER, ["1", "101", "Example", "10", "bad", "Group"],
              ["2", "101", "Example", "", "10.00", ""],
              ["3", "", "Example", "1", "2", "Group"]], (3, 3, ["101"])),
        ]
        for cells, expected in cases:
            with self.subTest(expected=expected):
                self.assertEqual(summarize(parse_rows(cells)), expected)


class CatalogueQualityTests(unittest.TestCase):
    @classmethod
    def setUpClass(cls):
        cls.rows = parse_rows(PAGE_ONE + PAGE_TWO)
        if OUTPUT.is_file():
            cls.rows = json.loads(OUTPUT.read_text(encoding="utf-8"))

    def test_unique_drug_codes(self):
        self.assertTrue(self.rows)
        codes = [row["drug_code"] for row in self.rows]
        self.assertEqual(len(codes), len(set(codes)))

    def test_positive_mrp(self):
        for row in self.rows:
            with self.subTest(drug_code=row["drug_code"]):
                self.assertIs(type(row["mrp"]), int)
                self.assertGreater(row["mrp"], 0)

    def test_nonempty_generic_names(self):
        for row in self.rows:
            with self.subTest(drug_code=row["drug_code"]):
                self.assertTrue(row["generic_name"].strip())


if __name__ == "__main__":
    unittest.main()
