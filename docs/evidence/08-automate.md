# 8. Automate

Suggested evidence — Workflow file, real run log, and resulting data-refresh PR when available.

## Goal

Use `add-synonym` to check the real golden set for a failure that a verified ingredient alias can resolve.

## Prompts

## Model

## Codex feature

Repository skill `add-synonym`.

## Result

The strict accuracy run passed all 50 committed cases. A second strict run used the 150-case local snapshot from commit `a9be895` and passed all 150 with zero wrong, missed, or unsafe matches. Both runs used the same local PMBI and branded medicine inputs. The four historical misses in the accuracy report involved branded records that omitted documented salts. The existing brand-specific corrections cover those cases.

The skill stopped after its baseline and eligibility checks because there was no current failure to fix. Accuracy stayed at 100%, and the Go suite passed.

## Links

- [Both Codex skills in the README](../../README.md#codex-skills)
- [Historical misses and their verified corrections](../accuracy-report.md)

## Screenshots
