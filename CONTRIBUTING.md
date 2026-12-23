# Contributing to GenericMatch

Read [AGENTS.md](AGENTS.md), then create one feature branch from `main` for the task. Keep unrelated changes out of the PR. Use fictional inputs for public examples, test fixtures, and screenshots.

## Check the change

- **Go and matching.** Run `go test ./...`. Add table-driven tests for each parsing or matching rule and rebuild WASM with `make build-wasm` after engine changes. Exercise both an exact match and an abstention when changing the matching path.
- **Data ingestion.** Install `pytest` and `pdfplumber` and run `python -m pytest data/scripts`. Test malformed inputs and inspect the parser summary before accepting an output.
- **Web.** Install the web dependencies, then run `npm --prefix web test` and `npm --prefix web run build`. Use [local setup](README.md#local-setup) to build the fictional catalogue. Verify the changed flow in a browser.
- **Golden accuracy.** Keep the expected rows fixed when measuring a code change. Run the following fixture check from the repo root. For real local evaluation, supply the verified catalogue paths and write the report to a local file. Investigate any unsafe result before merging.

```sh
go run ./cmd/accuracy -strict -brands testdata/ci/brands.json -generics testdata/ci/janaushadhi.json -golden testdata/ci/golden.csv -report=
```

## Review data changes

Keep raw files under ignored `data/raw/`. In [data/sources.json](data/sources.json), record the exact source, publisher, publication date if known, retrieval date, price units, and redistribution terms. The [data preparation guide](docs/data-sources.md) describes the import paths. Document attribution in the README and verify rights before publishing processed records or reports derived from them. Keep price values in integer paise.

When changing an ingredient alias, verify that both names identify the same listed ingredient on the same strength basis. Use the [add-synonym skill](skills/add-synonym/SKILL.md) or follow its before-and-after evaluation steps. Use [add-data-source](skills/add-data-source/SKILL.md) to scaffold an import.

## Open the pull request

Describe what changed, which inputs you tested, and what remains unverified. Link the prompt, model, review, and observed result in the relevant [evidence entry](docs/evidence/README.md). Open one PR for the feature branch and comment `@codex review`. Address each finding or explain the decision in the thread, then check the CI result before merging.
