"""Join official Kendra listings to local India Post pincode coordinates."""

import argparse
import csv
import json
from pathlib import Path
import re
import sys


DATA = Path(__file__).resolve().parents[1]
FIELDS = {
    "name": {"name", "kendraname", "storename", "shopname", "pmbjkname"},
    "code": {"kendracode", "storecode", "pmbjkcode", "pmbjkid"},
    "serial": {"srno", "sno", "slno", "serialnumber"},
    "address": {"address", "kendraaddress", "storeaddress", "fulladdress"},
    "state": {"state", "statename", "stateut", "stateutname"},
    "pincode": {"pin", "pincode", "postalcode"},
    "latitude": {"latitude", "lat"},
    "longitude": {"longitude", "long", "lng", "lon"},
}
PIN = re.compile(r"[1-9][0-9]{5}")


def columns_for(row):
    labels = [re.sub(r"[^a-z]", "", label.lower()) for label in row]
    return {
        field: labels.index(label)
        for field, aliases in FIELDS.items()
        for label in labels
        if label in aliases
    }


def cell(row, columns, key):
    index = columns.get(key)
    return row[index] if index is not None and index < len(row) else ""


def read_rows(path):
    if path.suffix.lower() == ".pdf":
        import pdfplumber

        with path.open("rb") as source:
            if source.read(5) != b"%PDF-":
                raise ValueError(f"Expected a PDF download: {path}")
        with pdfplumber.open(path) as document:
            for page in document.pages:
                for table in page.extract_tables():
                    yield from table
    elif path.suffix.lower() == ".csv":
        with path.open(encoding="utf-8-sig", newline="") as source:
            yield from csv.reader(source, strict=True)
    else:
        raise ValueError(f"Unsupported input format: {path}")


def clean(row):
    return [" ".join((value or "").split()) for value in row]


def coordinates(latitude, longitude):
    try:
        lat, lon = float(latitude), float(longitude)
    except ValueError:
        return None
    # Reject missing values, including zero placeholders and swapped axes.
    return (lat, lon) if 6 <= lat <= 38 and 67 <= lon <= 99 else None


def read_centroids(rows):
    points = {}
    columns = None
    for raw in rows:
        row = clean(raw)
        if columns is None:
            columns = columns_for(row)
            if not {"pincode", "latitude", "longitude"} <= columns.keys():
                raise ValueError("Pincode CSV must contain pincode, latitude and longitude columns")
            continue
        pin = cell(row, columns, "pincode")
        point = coordinates(cell(row, columns, "latitude"), cell(row, columns, "longitude"))
        if PIN.fullmatch(pin) and point:
            points.setdefault(pin, set()).add(point)
    if not points:
        raise ValueError("No usable coordinates in the pincode directory")
    return {
        pin: [round(sum(axis) / len(locations), 6) for axis in zip(*sorted(locations))]
        for pin, locations in sorted(points.items())
    }


def read_kendras(rows, centroids):
    entries = []
    columns = {}
    for raw in rows:
        row = clean(raw)
        header = columns_for(row)
        if {"address", "state"} <= header.keys() and {"name", "code"} & header.keys():
            columns = header
            continue
        if not columns:
            continue
        values = {field: cell(row, columns, field) for field in FIELDS}
        if values["name"] or values["code"] or values["serial"].isdigit():
            entries.append(values)
        elif entries and values["address"]:
            previous = entries[-1]
            previous["address"] = " ".join(filter(None, [previous["address"], values["address"]]))
            for field in ("state", "pincode", "latitude", "longitude"):
                if not previous[field]:
                    previous[field] = values[field]
    if not entries:
        raise ValueError("No Kendra rows found. Check the PDF tables or CSV headings.")

    result = []
    for row in entries:
        pin = row["pincode"]
        if not PIN.fullmatch(pin):
            embedded = set(re.findall(r"(?<!\d)[1-9][0-9]{5}(?!\d)", row["address"]))
            pin = next(iter(embedded)) if len(embedded) == 1 else ""
        point = coordinates(row["latitude"], row["longitude"])
        source = "kendra_listing" if point else None
        if not point and pin in centroids:
            point, source = centroids[pin], "pincode_centroid"
        result.append({
            "name": row["name"] or " ".join(filter(None, ["Jan Aushadhi Kendra", row["code"]])),
            "address": row["address"], "pincode": pin, "state": row["state"],
            "latitude": point[0] if point else None,
            "longitude": point[1] if point else None,
            "coordinate_source": source,
        })
    return result


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--kendras", type=Path, default=DATA / "raw" / "kendras.pdf")
    parser.add_argument("--pincodes", type=Path, default=DATA / "raw" / "pincodes.csv")
    parser.add_argument("--out-dir", type=Path, default=DATA / "processed")
    args = parser.parse_args()
    try:
        centroids = read_centroids(read_rows(args.pincodes))
        kendras = read_kendras(read_rows(args.kendras), centroids)
        args.out_dir.mkdir(parents=True, exist_ok=True)
        for filename, rows in (("kendras.json", kendras), ("pincodes.json", centroids)):
            (args.out_dir / filename).write_text(
                json.dumps(rows, ensure_ascii=False, separators=(",", ":")) + "\n", encoding="utf-8"
            )
    except (OSError, ValueError, csv.Error, ImportError) as error:
        print(error, file=sys.stderr)
        return 1
    missing = [row for row in kendras if row["latitude"] is None]
    print(f"Total Kendra rows: {len(kendras)}")
    print(f"Coordinate coverage: {(len(kendras) - len(missing)) / len(kendras):.1%}")
    print(f"Rows without coordinates: {len(missing)}")
    for row in missing:
        print(f"  {row['name']} | {row['state'] or 'state unavailable'} | {row['pincode'] or 'pincode unavailable'}")
    return 0


if __name__ == "__main__":
    sys.exit(main())
