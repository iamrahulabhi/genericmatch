# GenericMatch project plan

Give a family a way to look up a branded medicine, inspect a Jan Aushadhi catalogue entry with matching listed attributes, and compare costs for the same quantity. Users should be able to take the result to a pharmacist for confirmation.

## Four-week task list

| Week | Planned work | Checkpoint |
|---|---|---|
| 1 | Interview 3–5 people, inspect source data, assemble 50 verified examples, and implement parsing and exact matching in the CLI. | Run the CLI and accuracy check on the first 50 cases. |
| 2 | Compile the engine to WASM, add brand search, whole-prescription estimates and a Kendra map, and deploy to Pages. | Check the web flow on a phone and expand the evaluation set to 150. |
| 3 | Add data provenance, evaluate NPPA data suitability, automate refresh PRs, package the CLI, and finish the 300-case evaluation. | Publish measured results and run the refresh workflow once. |
| 4 | Test with users, address usability issues, and add OCR or family-list features as time permits. | Verify the release, demo, README, and eight evidence links before submitting. |

## Architecture and acceptance criteria

The planned Python pipeline prepares a dated JSON index. The Go engine will consume it in the CLI and through WASM in the TypeScript browser app. Search can suggest a brand. Catalogue matching requires each ingredient, strength, form, and release type to agree. An ambiguous entry should return an explanation that a match could not be established.

Targets include 95% correct decisions across 300 verified cases, zero wrong-strength or wrong-form matches on that set, at least 15 Codex-reviewed PRs, a public Pages app, and a CLI release. Track actual results in the [accuracy report](accuracy-report.md) and [evidence pack](evidence/README.md). The current starter demonstrates only equal-size pack price comparison.
