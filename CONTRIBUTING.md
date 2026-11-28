# Contributing to GenericMatch

Develop each change on its own feature branch. Describe the expected behaviour in the PR and include a fixture that demonstrates it. Use fictional inputs for examples and screenshots.

- For engine changes, run `go test ./...`. For browser changes, also run the **Build web app** task in VS Code.
- When adding a data source, update the [source register](docs/data-sources.md). Verify provenance, dates, units, and redistribution terms before including records.
- Request a Codex review on the PR. Resolve findings or record why you chose another approach.
- Link the prompt, model, review, and observed result in the relevant [evidence entry](docs/evidence/README.md).
