# 8. Automate

Suggested evidence — Workflow file, real run log, and resulting data-refresh PR when available.

## Goal

Validate monthly source downloads, compare the PMBI snapshot with the committed baseline, and open a reviewable data refresh PR.

## Prompts

## Model

## Codex feature

## Result

The local fixture run supplied four synthetic downloads and exercised the PMBI, A–Z, Kendra, and pincode parser paths. All 29 Python tests, the Go suite, and the web tests passed. The workflow YAML and shell blocks passed syntax checks. A local PMBI export yielded 2,453 rows, including 353 explicit zero-MRP entries under process and 2,100 valid priced entries. The fixture run established that malformed catalogues fail validation and that the diff reads the committed snapshot even when the working file differs. A preflight with the repository's actual source configuration failed on missing direct downloads and unverified redistribution permissions. No live data refresh PR was generated.

## Links

- [Monthly refresh workflow](../../.github/workflows/monthly-data.yml)
- [Source configuration](../data-sources.md#monthly-catalogue-refresh)
- [Catalogue diff tests](../../data/scripts/test_diff.py)

## Screenshots
