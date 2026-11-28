"""Filter the A-Z medicine CSV and write catalogue prices in integer paise."""

import argparse
import csv
from decimal import Decimal, InvalidOperation, localcontext
import json
from pathlib import Path


DATA = Path(__file__).resolve().parents[1]
RAW = DATA / "raw"
OUTPUT = DATA / "processed" / "brands.json"
REQUIRED = {
    "name", "is_discontinued", "manufacturer_name", "type",
    "pack_size_label", "short_composition1", "short_composition2",
}


def find_input(directory):
    candidates = [
        path for path in directory.glob("*.csv")
        if "azmedicine" in "".join(char for char in path.stem.lower() if char.isalnum())
    ]
    if len(candidates) != 1:
        raise ValueError(f"Expected one A-Z medicine CSV in {directory}; specify it with --input.")
    return candidates[0]


def parse_price(value):
    try:
        rupees = Decimal(value)
    except InvalidOperation:
        return None
    if not rupees.is_finite() or rupees < 0:
        return None
    with localcontext() as context:
        context.prec = max(context.prec, len(rupees.as_tuple().digits))
        paise = rupees.scaleb(2)
        return int(paise) if paise == paise.to_integral_value() else None


def parse_brands(source):
    reader = csv.reader(source, strict=True)
    columns = [name.strip().casefold() for name in next(reader, [])]
    price_column = "price(₹)" if "price(₹)" in columns else "price"
    missing = (REQUIRED | {price_column}) - set(columns)
    if missing:
        raise ValueError(f"Missing CSV columns: {', '.join(sorted(missing))}")
    if len(set(columns)) != len(columns):
        raise ValueError("Duplicate CSV column names")

    total = 0
    brands = []
    for values in reader:
        if not values:
            continue
        if len(values) != len(columns):
            raise ValueError(f"CSV line {reader.line_num}: expected {len(columns)} fields, got {len(values)}")
        total += 1
        row = dict(zip(columns, (value.strip() for value in values)))
        if row["is_discontinued"].casefold() != "false" or row["type"].casefold() != "allopathy":
            continue
        composition = (row["short_composition1"], row["short_composition2"])
        brands.append({
            "name": row["name"],
            "composition": " + ".join(part for part in composition if part),
            "pack_size_label": row["pack_size_label"],
            "price": parse_price(row[price_column]),
            "manufacturer": row["manufacturer_name"],
        })
    return total, brands


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--input", type=Path, help="Path to the A-Z CSV")
    args = parser.parse_args()
    try:
        path = args.input or find_input(RAW)
        with path.open(encoding="utf-8-sig", newline="") as source:
            total, brands = parse_brands(source)
        OUTPUT.parent.mkdir(parents=True, exist_ok=True)
        with OUTPUT.open("w", encoding="utf-8") as target:
            json.dump(brands, target, ensure_ascii=False, indent=2)
            target.write("\n")
    except (OSError, ValueError, csv.Error) as error:
        parser.exit(1, f"{error}\n")
    print(f"Rows before filtering: {total}")
    print(f"Rows after filtering: {len(brands)}")


if __name__ == "__main__":
    main()
