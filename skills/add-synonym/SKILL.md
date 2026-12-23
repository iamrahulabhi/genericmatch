---
name: add-synonym
description: Add a verified ingredient-name alias to GenericMatch and measure its effect on the golden catalogue matches.
---

# Add an ingredient synonym

1. Read the repository's `AGENTS.md`. Obtain the variant, the canonical name, and evidence that both spellings denote the same active ingredient with the same strength basis. A similar spelling or shared active moiety is insufficient evidence for merging salts, esters, or labels with ambiguous strengths. If identity is uncertain, leave the alias out and report what needs verification.
2. Record a baseline with `go run ./cmd/accuracy`. The default inputs are `testdata/golden_matches.csv`, `data/processed/brands.json`, and `data/processed/janaushadhi.json`. Use `-golden`, `-brands`, and `-generics` for existing verified snapshots stored elsewhere. Keep their paths and contents fixed for the second run. If only the synthetic fixtures under `testdata/ci/` are available, use them for a smoke test and label the full golden-set result unavailable.
3. Add the lowercase, whitespace-normalized pair to `data/synonyms.json` in the existing order. The normalizer looks up aliases once. Use the final canonical spelling and check for an existing or conflicting mapping before editing. Add the corresponding row in `TestNormalizeIngredientSynonyms` in `engine/normalize_test.go`. Preserve strength, dosage form, release, and existing ambiguity checks.
4. Run `go test ./...` and `make build-wasm` (or `mingw32-make build-wasm` on Windows). Rerun the baseline accuracy command. Keep the golden expectations intact and investigate any new wrong or unsafe match before calling the change complete.
5. Report the before and after correct, wrong, missed, and unsafe counts and the change in percentage points. Include the input set and any changed decisions or unavailable checks. A catalogue alias does not establish clinical interchangeability.
