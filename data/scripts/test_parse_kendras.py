import json
from pathlib import Path
import subprocess
import sys
from tempfile import TemporaryDirectory
import unittest

from parse_kendras import coordinates, read_centroids, read_kendras


class KendraParserTests(unittest.TestCase):
    def test_valid_coordinates(self):
        for lat, lon, expected in [
            ("28.6", "77.2", (28.6, 77.2)),
            ("0", "0", None),
            ("77.2", "28.6", None),
            ("NaN", "77.2", None),
            ("28.6", "", None),
        ]:
            with self.subTest(lat=lat, lon=lon):
                self.assertEqual(coordinates(lat, lon), expected)

    def test_pincode_directory_centroids(self):
        rows = [
            ["Office Name", "PIN Code", "Latitude", "Longitude"],
            ["A", "110001", "28", "77"],
            ["B", "110001", "29", "78"],
            ["Duplicate B", "110001", "29", "78"],
            ["Invalid", "110001", "77", "28"],
            ["Other", "400001", "19", "73"],
            ["Missing", "300001", "", ""],
        ]
        self.assertEqual(read_centroids(rows), {"110001": [28.5, 77.5], "400001": [19, 73]})
        with self.assertRaisesRegex(ValueError, "must contain"):
            read_centroids([["PIN Code", "Office Name"], ["110001", "A"]])

    def test_kendra_coordinates_and_page_continuation(self):
        header = ["Sr.No", "Store Code", "Kendra Name", "Address", "Pin\nCode", "State", "Lat", "Lon"]
        rows = [
            ["Report title"],
            header,
            ["1", "PMBJK1", "Example Kendra", "First line", "110001", "Delhi", "28.1", "77.1"],
            header,
            ["", "", "", "Second\nline", "", "", "", ""],
            ["2", "PMBJK2", "", "Example road, 110001", "", "Delhi", "", ""],
            ["3", "PMBJK3", "", "Unknown address", "399999", "Example", "0", "0"],
        ]
        result = read_kendras(rows, {"110001": [28.5, 77.5]})
        expected = [
            ("Example Kendra", "First line Second line", "110001", 28.1, 77.1, "kendra_listing"),
            ("Jan Aushadhi Kendra PMBJK2", "Example road, 110001", "110001", 28.5, 77.5, "pincode_centroid"),
            ("Jan Aushadhi Kendra PMBJK3", "Unknown address", "399999", None, None, None),
        ]
        fields = ("name", "address", "pincode", "latitude", "longitude", "coordinate_source")
        self.assertEqual([tuple(row[key] for key in fields) for row in result], expected)
        self.assertEqual(result[0]["state"], "Delhi")

    def test_cli_outputs_both_catalogues_and_counts(self):
        with TemporaryDirectory() as directory:
            root = Path(directory)
            kendras, pincodes = root / "k.csv", root / "p.csv"
            kendras.write_text(
                'Store Code,Address,Pin Code,State\nPMBJK1,"Market, Main Road",110001,Delhi\n'
                'PMBJK2,Unknown road,200001,Example\n', encoding="utf-8",
            )
            pincodes.write_text("Pincode,Latitude,Longitude\n110001,28.6,77.2\n", encoding="utf-8")
            output = root / "processed"
            script = Path(__file__).with_name("parse_kendras.py")
            completed = subprocess.run(
                [sys.executable, str(script), "--kendras", str(kendras), "--pincodes", str(pincodes),
                 "--out-dir", str(output)], text=True, capture_output=True, check=True,
            )
            self.assertIn("Total Kendra rows: 2", completed.stdout)
            self.assertIn("Rows without coordinates: 1", completed.stdout)
            self.assertIn("Coordinate coverage: 50.0%", completed.stdout)
            self.assertIn("Jan Aushadhi Kendra PMBJK2 | Example | 200001", completed.stdout)
            self.assertEqual(json.loads((output / "pincodes.json").read_text()), {"110001": [28.6, 77.2]})
            self.assertEqual(len(json.loads((output / "kendras.json").read_text())), 2)
