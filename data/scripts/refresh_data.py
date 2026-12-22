"""Download and parse the approved catalogue sources for the monthly refresh."""

from datetime import datetime, timezone
import hashlib
import json
from pathlib import Path
import shutil
import subprocess
import sys
from urllib.parse import urlsplit
from urllib.request import urlopen
from zipfile import ZipFile, is_zipfile

from diff import catalogue
from parse_janaushadhi import DATA, SOURCES, write_json

RAW = DATA / "raw"
PROCESSED = DATA / "processed"
SCRIPTS = Path(__file__).resolve().parent


def is_https(url):
    if not isinstance(url, str):
        return False
    parts = urlsplit(url)
    return parts.scheme == "https" and bool(parts.hostname) and parts.username is None


def validate_sources(sources, required):
    problems = []
    for name in required:
        source = sources.get(name, {})
        if not is_https(source.get("download_url") or (source.get("source_url") if name == "nppa" else None)):
            problems.append(f"{name}: record a direct HTTPS download_url")
        if source.get("redistribution_approved") is not True:
            problems.append(f"{name}: record verified redistribution terms and approval")
        terms = source.get("redistribution_permissions")
        if not isinstance(terms, str) or not terms.strip() or terms.startswith(("unverified", "verify")):
            if source.get("redistribution_approved") is True:
                problems.append(f"{name}: replace unverified redistribution terms with the verified terms")
    if problems:
        raise ValueError("Monthly source configuration incomplete:\n- " + "\n- ".join(problems))


def download(url, path):
    with urlopen(url, timeout=120) as response:
        if not is_https(response.geturl()):
            raise ValueError(f"Insecure download redirect for {path.name}")
        with path.open("wb") as output:
            shutil.copyfileobj(response, output)
    if not path.stat().st_size:
        raise ValueError(f"Empty download for {path.name}")
    with path.open("rb") as contents:
        return hashlib.file_digest(contents, "sha256").hexdigest()


def unpack_brands(downloaded, output):
    if not is_zipfile(downloaded):
        downloaded.replace(output)
        return
    with ZipFile(downloaded) as archive:
        candidates = [entry for entry in archive.infolist() if not entry.is_dir() and entry.filename.lower().endswith(".csv")]
        if len(candidates) != 1:
            raise ValueError("The A–Z archive must contain exactly one CSV")
        # Stream the one entry to a fixed path, ignoring its archive path.
        with archive.open(candidates[0]) as entry, output.open("wb") as target:
            shutil.copyfileobj(entry, target)


def run_parser(name, *args):
    subprocess.run([sys.executable, str(SCRIPTS / name), *map(str, args)], check=True)


def validate_outputs():
    catalogue((PROCESSED / "janaushadhi.json").read_text(encoding="utf-8"))
    brands = json.loads((PROCESSED / "brands.json").read_text(encoding="utf-8"))
    if not brands:
        raise ValueError("The refreshed brand catalogue is empty")
    kendras = json.loads((PROCESSED / "kendras.json").read_text(encoding="utf-8"))
    geocoded = sum(row["latitude"] is not None and row["longitude"] is not None for row in kendras)
    if not kendras or 10 * geocoded < 9 * len(kendras):
        raise ValueError(f"Kendra coordinate coverage below 90%: {geocoded}/{len(kendras)}")


def main():
    sources = json.loads(SOURCES.read_text(encoding="utf-8"))
    files = {
        "janaushadhi": "janaushadhi.pdf",
        "brands": "brands.download",
        "kendras": "kendras.pdf",
        "pincodes": "pincodes.csv",
    }
    if (SCRIPTS / "parse_nppa.py").is_file():
        files["nppa"] = "nppa.pdf"
    validate_sources(sources, files)
    for name in ("janaushadhi", "kendras"):
        extension = sources[name].get("download_format", "pdf")
        if extension not in ("pdf", "csv"):
            raise ValueError(f"{name}: download_format must be pdf or csv")
        files[name] = f"{name}.{extension}"
    RAW.mkdir(parents=True, exist_ok=True)
    for name, filename in files.items():
        source = sources[name]
        url = source.get("download_url") or source["source_url"]
        source["download_sha256"] = download(url, RAW / filename)
        source["download_date"] = datetime.now(timezone.utc).date().isoformat()
    sources["janaushadhi"].pop("local_csv_sha256", None)
    write_json(SOURCES, sources)

    brands_csv = RAW / "az-medicines.csv"
    unpack_brands(RAW / files["brands"], brands_csv)
    run_parser("parse_janaushadhi.py", "--input", RAW / files["janaushadhi"], "--available-only")
    run_parser("parse_brands.py", "--input", brands_csv)
    run_parser("parse_kendras.py", "--kendras", RAW / files["kendras"], "--pincodes", RAW / files["pincodes"])
    if "nppa" in files:
        run_parser("parse_nppa.py")
    validate_outputs()


if __name__ == "__main__":
    try:
        main()
    except (OSError, ValueError, subprocess.CalledProcessError) as error:
        sys.exit(str(error))
