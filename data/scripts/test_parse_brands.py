import io
from pathlib import Path
from tempfile import TemporaryDirectory
import unittest

from parse_brands import find_input, parse_brands, parse_price


HEADER = (
    "name,price(₹),Is_discontinued,manufacturer_name,type,pack_size_label,"
    "short_composition1,short_composition2\n"
)


class BrandParserTests(unittest.TestCase):
    def test_filters_and_maps_rows(self):
        total, brands = parse_brands(io.StringIO(HEADER +
            '"Example, A",12.30,False,Manufacturer,allopathy,10 tablets,First 5 mg,Second 2 mg\n'
            "Example B,, FALSE , Other , ALLOPATHY ,15 tablets,Only ingredient,\n"
            "Discontinued,1,True,Other,allopathy,box,Ingredient,\n"
            "Other type,1,False,Other,ayurvedic,box,Ingredient,\n"
            "Unknown status,1,,Other,allopathy,box,Ingredient,\n"
            "Unknown type,1,False,Other,,box,Ingredient,\n"
        ))
        self.assertEqual(total, 6)
        self.assertEqual(brands, [
            {"name": "Example, A", "composition": "First 5 mg + Second 2 mg",
             "pack_size_label": "10 tablets", "price": 1230, "manufacturer": "Manufacturer"},
            {"name": "Example B", "composition": "Only ingredient",
             "pack_size_label": "15 tablets", "price": None, "manufacturer": "Other"},
        ])

    def test_price_formats(self):
        cases = [("12", 1200), ("12.3", 1230), ("0", 0), ("1.230", 123),
                 ("", None), ("N/A", None), ("NaN", None), ("-1", None), ("1.234", None)]
        for value, expected in cases:
            with self.subTest(value=value):
                self.assertEqual(parse_price(value), expected)

    def test_csv_validation(self):
        cases = [
            ("name,price\n", "Missing CSV columns"),
            (HEADER.replace("name,", "name,NAME,", 1), "Duplicate CSV column"),
            (HEADER + "Example,5", "CSV line 2"),
        ]
        for text, message in cases:
            with self.subTest(message=message), self.assertRaisesRegex(ValueError, message):
                parse_brands(io.StringIO(text))
        self.assertEqual(parse_brands(io.StringIO(HEADER.replace("price(₹)", "price"))), (0, []))

    def test_finds_only_unambiguous_a_to_z_input(self):
        with TemporaryDirectory() as temporary:
            directory = Path(temporary)
            (directory / "janaushadhi.csv").touch()
            with self.assertRaisesRegex(ValueError, "specify it with --input"):
                find_input(directory)
            expected = directory / "A_Z_medicines_dataset_of_India.csv"
            expected.touch()
            self.assertEqual(find_input(directory), expected)
            (directory / "Extensive_A_Z_medicines_dataset_of_India.csv").touch()
            with self.assertRaisesRegex(ValueError, "specify it with --input"):
                find_input(directory)
