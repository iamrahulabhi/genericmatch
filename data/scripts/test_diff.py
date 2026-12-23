import json
import subprocess
import sys

import pytest

import diff


def row(code, price, name="Example Tablet"):
    return dict(drug_code=code, generic_name=name, unit_size="10", mrp=price, group="Example group")


def test_summary_lists_added_removed_and_changed_by_code(tmp_path):
    old = tmp_path / "old.json"
    new = tmp_path / "new.json"
    old.write_text(json.dumps([row("001", 125), row("2", 100, "Removed Tablet"), row("5", 500)]))
    new.write_text(json.dumps([row("3", 250, "New Tablet"), row("001", 130), row("5", 500)]))
    result = subprocess.run(
        [sys.executable, diff.__file__, "--old", str(old), "--new", str(new)],
        check=True, capture_output=True, encoding="utf-8",
    )
    for text in (
        "### New generics (1)", "`3` New Tablet (250 paise)",
        "### Removed generics (1)", "`2` Removed Tablet (100 paise)",
        "### MRP changes (1)", "`001` Example Tablet (125 → 130 paise)",
    ):
        assert text in result.stdout
    assert "`5`" not in result.stdout


@pytest.mark.parametrize("rows", [
    [], [row("1", 100), row("1", 200)], [row("2", 0)], [row("3", True)],
    [row("4", 1.5)], [row("5", 100, " ")], [row("", 100)],
])
def test_invalid_snapshot_fails(rows):
    with pytest.raises(ValueError):
        diff.catalogue(json.dumps(rows))


def test_initial_summary_and_detail_limit():
    new = diff.catalogue(json.dumps([row("1", 100), row("2", 200)]))
    report = diff.summary(None, new, limit=1)
    assert "first committed catalogue baseline" in report
    assert "New generics (2)" in report
    assert "1 more" in report
    assert "`2`" not in report


def test_reads_the_committed_snapshot_not_working_file(tmp_path, monkeypatch):
    subprocess.run(["git", "init", "-q", str(tmp_path)], check=True)
    monkeypatch.setattr(diff, "ROOT", tmp_path)
    snapshot = tmp_path / diff.SNAPSHOT
    snapshot.parent.mkdir(parents=True)
    snapshot.write_text(json.dumps([row("7", 100)]))
    subprocess.run(["git", "add", "."], cwd=tmp_path, check=True)
    subprocess.run(["git", "-c", "user.name=Test", "-c", "user.email=test@example.invalid",
                    "commit", "-qm", "Baseline"], cwd=tmp_path, check=True)
    snapshot.write_text(json.dumps([row("7", 200)]))
    assert diff.committed_catalogue("HEAD")["7"]["mrp"] == 100
