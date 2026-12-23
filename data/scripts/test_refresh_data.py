import json
from pathlib import Path
import shutil
import subprocess
import sys
from zipfile import ZipFile

import pytest

from refresh_data import unpack_brands, validate_sources


def test_requires_direct_download_and_verified_redistribution():
    with pytest.raises(ValueError, match="direct HTTPS download_url") as error:
        validate_sources({"janaushadhi": {"source_url": "https://example.test/list"}}, ["janaushadhi"])
    assert "verified redistribution" in str(error.value)
    approved = {
        "download_url": "https://example.test/list.csv",
        "redistribution_approved": True,
        "redistribution_permissions": "Permissive licence and attribution recorded",
    }
    validate_sources({"janaushadhi": approved}, ["janaushadhi"])
    with pytest.raises(ValueError, match="replace unverified redistribution"):
        validate_sources({"janaushadhi": {**approved, "redistribution_permissions": "unverified"}}, ["janaushadhi"])


def test_selects_zip_csv_without_using_archive_path(tmp_path):
    downloaded = tmp_path / "download"
    target = tmp_path / "brands.csv"
    with ZipFile(downloaded, "w") as archive:
        archive.writestr("../listed.csv", "name,price\nExample,10\n")
        archive.writestr("README", "Catalogue")
    unpack_brands(downloaded, target)
    assert target.read_text() == "name,price\nExample,10\n"


def test_rejects_ambiguous_zip(tmp_path):
    downloaded = tmp_path / "download"
    with ZipFile(downloaded, "w") as archive:
        archive.writestr("a.csv", "a")
        archive.writestr("b.csv", "b")
    with pytest.raises(ValueError, match="exactly one CSV"):
        unpack_brands(downloaded, tmp_path / "brands.csv")


def test_refresh_runs_all_current_parsers_on_fixture_downloads(tmp_path):
    scripts = tmp_path / "data" / "scripts"
    shutil.copytree(Path(__file__).parent, scripts, ignore=shutil.ignore_patterns("__pycache__"))
    fixtures = {
        "janaushadhi": "Sr No,Drug Code,Generic Name,Unit Size,MRP,Group Name\n"
                       "1,001,Example Tablet,10,12.50,Example Group\n"
                       "2,002,Under Process Tablet,10,0,Example Group\n",
        "brands": "name,is_discontinued,manufacturer_name,type,pack_size_label,short_composition1,short_composition2,price\n"
                  "Example Tablet,false,Example,allopathy,strip of 10 tablets,Example ingredient (5mg),,15.00\n",
        "kendras": "name,address,pincode,state\nExample Kendra,Example Road,411001,Maharashtra\n",
        "pincodes": "pincode,latitude,longitude\n411001,18.52,73.86\n",
    }
    sources = {}
    for key, contents in fixtures.items():
        (tmp_path / f"{key}.csv").write_text(contents, encoding="utf-8")
        sources[key] = {
            "download_url": f"https://example.test/{key}.csv",
            "download_format": "csv",
            "redistribution_approved": True,
            "redistribution_permissions": "Synthetic test fixture",
        }
    (scripts.parent / "sources.json").write_text(json.dumps(sources), encoding="utf-8")
    # The checked-in NPPA parser, if present, requires an actual Gazette PDF.
    # Its own tests exercise its fixture, independently of the four CSV sources.
    (scripts / "parse_nppa.py").unlink(missing_ok=True)
    program = """
from importlib import import_module
from pathlib import Path
import sys
sys.path.insert(0, 'data/scripts')
refresh = import_module('refresh_data')
def fetch_fixture(url, output):
    output.write_bytes(Path(url.rsplit('/', 1)[-1]).read_bytes())
    return 'fixture-checksum'
refresh.download = fetch_fixture
refresh.main()
"""
    subprocess.run([sys.executable, "-c", program], cwd=tmp_path, check=True)
    out = scripts.parent / "processed"
    rows = json.loads((out / "janaushadhi.json").read_text())
    assert [(row["drug_code"], row["mrp"]) for row in rows] == [("001", 1250)]
    assert json.loads((out / "brands.json").read_text())[0]["price"] == 1500
    assert json.loads((out / "kendras.json").read_text())[0]["coordinate_source"] == "pincode_centroid"
    assert json.loads((out / "pincodes.json").read_text())["411001"] == [18.52, 73.86]
