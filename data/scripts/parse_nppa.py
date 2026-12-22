"""Extract the English NPPA Gazette ceiling table into local JSON."""

import argparse
import hashlib
import json
import re
from decimal import Decimal
from pathlib import Path

import pdfplumber

ROOT = Path(__file__).resolve().parents[2]


def extract_rows(tables):
    entries = []
    in_table = False
    for table in tables:
        for row in table:
            cells = [" ".join((cell or "").split()) for cell in row]
            if len(cells) < 5:
                continue
            number, formulation, strength, unit, price = cells[:5]
            if "strength" in strength.lower() and "ceiling price" in price.lower():
                in_table = True
                continue
            if not in_table or not re.fullmatch(r"[0-9]+", number):
                continue
            if int(number) != len(entries) + 1:
                raise ValueError(f"Unexpected NPPA row number {number}")
            if not all((formulation, strength, unit)) or not re.fullmatch(r"[0-9]+(?:\.[0-9]{1,2})?", price):
                raise ValueError(f"Incomplete or invalid NPPA row {number}")
            paise = int(Decimal(price) * 100)
            if paise <= 0:
                raise ValueError(f"Non-positive NPPA price in row {number}")
            entries.append(dict(formulation=formulation, strength=strength, unit=unit,
                                ceiling_price_paise=paise))
    if not entries:
        raise ValueError("English NPPA ceiling price table not found")
    return entries


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--input", type=Path, default=ROOT / "data/raw/nppa.pdf")
    parser.add_argument("--output", type=Path, default=ROOT / "data/processed/ceiling_prices.json")
    args = parser.parse_args()
    source = json.loads((ROOT / "data/sources.json").read_text(encoding="utf-8"))["nppa"]
    if hashlib.sha256(args.input.read_bytes()).hexdigest() != source["local_pdf_sha256"]:
        parser.error("Input PDF differs from the recorded NPPA order in data/sources.json")
    with pdfplumber.open(args.input) as pdf:
        rows = extract_rows(table for page in pdf.pages for table in page.extract_tables())
    if len(rows) != source["table_rows"]:
        parser.error(f"Expected {source['table_rows']} NPPA rows, extracted {len(rows)}")
    args.output.parent.mkdir(parents=True, exist_ok=True)
    data = {"source_date": source["last_updated"], "source_url": source["source_url"], "entries": rows}
    args.output.write_text(json.dumps(data, ensure_ascii=False, indent=2) + "\n", encoding="utf-8")
    print(f"Extracted {len(rows)} ceiling prices to {args.output}")


if __name__ == "__main__":
    main()
