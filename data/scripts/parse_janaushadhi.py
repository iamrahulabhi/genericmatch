"""Extract the PMBI price list into JSON. The mrp field is in integer paise."""

import argparse
from collections import Counter
import csv
from datetime import date
import json
from pathlib import Path
import re


DATA = Path(__file__).resolve().parents[1]
INPUT = DATA / "raw" / "janaushadhi.pdf"
OUTPUT = DATA / "processed" / "janaushadhi.json"
SOURCES = DATA / "sources.json"
FIELDS = ("drug_code", "generic_name", "unit_size", "mrp", "group")
HEADERS = {
    "drug_code": {"drugcode"},
    "generic_name": {"genericname", "productname", "nameoftheproduct", "genericproductname"},
    "unit_size": {"unitsize", "packsize"},
    "mrp": {"mrp", "mrprs", "mrpinr", "mrpinrs", "mrpinrupees"},
    "group": {"group", "groupname", "therapeuticgroup"},
    "serial": {"sno", "srno", "slno", "serialno", "serialnumber"},
}


def parse_mrp(value):
    value = re.sub(r"^(?:₹|rs\.?|inr)\s*", "", value, flags=re.IGNORECASE)
    match = re.fullmatch(r"(\d+|\d{1,3}(?:,\d{3})+|\d{1,2}(?:,\d{2})+,\d{3})(?:\.(\d{1,2}))?", value)
    if match is None:
        return None
    rupees, fraction = match.groups()
    return int(rupees.replace(",", "")) * 100 + int((fraction or "").ljust(2, "0"))


def parse_rows(extracted_rows):
    records = []
    columns = {}
    pending = None
    for cells in extracted_rows:
        cells = [" ".join((cell or "").split()) for cell in cells]
        normalized = [re.sub(r"[^a-z]", "", cell.lower()) for cell in cells]
        header = {
            field: index
            for index, label in enumerate(normalized)
            for field, aliases in HEADERS.items()
            if label in aliases
        }
        if all(field in header for field in FIELDS):
            columns = header
            continue
        if not columns or len(cells) <= max(columns.values()):
            continue

        row = {field: cells[columns[field]] for field in FIELDS}
        code = row["drug_code"]
        serial = cells[columns["serial"]] if "serial" in columns else ""
        if re.fullmatch(r"[0-9]+", code) or serial.isdecimal():
            pending = row
            records.append(pending)
        elif pending is not None and not code and not serial:
            # Continuations can follow a repeated header on the next page.
            for field in ("generic_name", "unit_size", "mrp", "group"):
                if row[field]:
                    pending[field] = " ".join(filter(None, (pending[field], row[field])))

    return [
        {**row, "mrp": parse_mrp(row["mrp"])}
        for row in records
    ]


def parse_pdf(path):
    import pdfplumber

    with pdfplumber.open(path) as pdf:
        return parse_rows(
            row for page in pdf.pages for table in page.extract_tables() for row in table
        )


def parse_input(path):
    if path.suffix.lower() == ".csv":
        with path.open(encoding="utf-8-sig", newline="") as source:
            return parse_rows(csv.reader(source, strict=True))
    return parse_pdf(path)


def summarize(rows):
    codes = Counter(row["drug_code"] for row in rows if row["drug_code"])
    missing = sum(any(value is None or value == "" for value in row.values()) for row in rows)
    return len(rows), missing, sorted(code for code, count in codes.items() if count > 1)


def write_json(path, value):
    path.write_text(json.dumps(value, ensure_ascii=False, indent=2) + "\n", encoding="utf-8")


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--input", type=Path, default=INPUT, help="Official PMBI PDF or CSV")
    parser.add_argument("--available-only", action="store_true", help="Exclude PMBI entries under process (zero MRP)")
    parser.add_argument("--source-url", help="URL used to obtain the local PDF")
    parser.add_argument("--download-date", type=date.fromisoformat, help="Actual download date (YYYY-MM-DD)")
    args = parser.parse_args()
    if bool(args.source_url) != bool(args.download_date):
        parser.error("--source-url and --download-date must be supplied together")
    if not args.input.is_file():
        parser.exit(1, f"Input not found: {args.input}\n")

    rows = parse_input(args.input)
    if not rows:
        parser.exit(1, "No catalogue rows found. Check the PDF table or CSV headings.\n")
    total, missing, duplicates = summarize(rows)
    if args.available_only:
        if missing or duplicates or any(not re.fullmatch(r"[0-9]+", row["drug_code"]) for row in rows):
            parser.exit(1, "Invalid catalogue: missing fields, invalid codes or duplicate drug codes.\n")
        rows = [row for row in rows if row["mrp"] != 0]
        print(f"Zero-MRP entries under process excluded: {total - len(rows)}")
    OUTPUT.parent.mkdir(parents=True, exist_ok=True)
    write_json(OUTPUT, rows)
    if args.source_url:
        sources = json.loads(SOURCES.read_text(encoding="utf-8"))
        sources["janaushadhi"].update(
            source_url=args.source_url, download_date=args.download_date.isoformat()
        )
        write_json(SOURCES, sources)

    print(f"Total rows: {total}")
    print(f"Rows with any missing field: {missing}")
    print(f"Duplicate drug codes: {len(duplicates)} ({', '.join(duplicates) or 'none'})")


if __name__ == "__main__":
    main()
