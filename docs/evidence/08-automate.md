# 8. Automate

Suggested evidence — Workflow file, real run log, and resulting data-refresh PR when available.

## Goal

Validate monthly source downloads, compare the PMBI snapshot with the committed baseline, and open a reviewable data refresh PR.

Use `add-synonym` to check the real golden set for a failure that a verified ingredient alias can resolve.

## Prompts

## Model

## Codex feature

Repository skill `add-synonym`.

## Result

The strict accuracy run passed all 50 committed cases. A second strict run used the 150-case local snapshot from commit `a9be895` and passed all 150 with zero wrong, missed, or unsafe matches. Both runs used the same local PMBI and branded medicine inputs. The four historical misses in the accuracy report involved branded records that omitted documented salts. The existing brand-specific corrections cover those cases.

The skill stopped after its baseline and eligibility checks because there was no current failure to fix. Accuracy stayed at 100%, and the Go suite passed.

The local fixture run supplied four synthetic downloads and exercised the PMBI, A–Z, Kendra, and pincode parser paths. All 29 Python tests, the Go suite, and the web tests passed. The workflow YAML and shell blocks passed syntax checks. A local PMBI export yielded 2,453 rows, including 353 explicit zero-MRP entries under process and 2,100 valid priced entries. The fixture run established that malformed catalogues fail validation and that the diff reads the committed snapshot even when the working file differs. A preflight with the repository's actual source configuration failed on missing direct downloads and unverified redistribution permissions. No live data refresh PR was generated.

## Links

- [Both Codex skills in the README](../../README.md#codex-skills)
- [Historical misses and their verified corrections](../accuracy-report.md)
- [Monthly refresh workflow](../../.github/workflows/monthly-data.yml)
- [Source configuration](../data-sources.md#monthly-catalogue-refresh)
- [Catalogue diff tests](../../data/scripts/test_diff.py)

## Screenshots
