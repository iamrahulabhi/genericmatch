# GenericMatch

GenericMatch is an on-device tool in development for comparing medicine catalogue entries and estimating costs for equal quantities. The browser and CLI share a pure Go engine. Catalogue matching will require verified active ingredients, strengths, dosage form, and release type. A catalogue match does not establish clinical interchangeability.

**Status: in development**

The starter calculates the price difference between two fictional, equal-size packs. Run `make test`, `make build-cli`, or `make build-wasm` from the project root. The WASM build also needs Python 3. If your Windows installation provides MinGW Make, use `mingw32-make` in place of `make`. On Windows, run `make build-wasm PYTHON="py -3"` if you use the Python launcher.

## Data sources

The planned catalogue source is Jan Aushadhi. The starter uses fictional prices. Record the source, retrieval date, and redistribution permissions before publishing derived data. See the [data sources notes](docs/data-sources.md).

See the [user guide](docs/user-guide.md) for the starter and the [evidence pack](docs/evidence/README.md) for project records.

## Accuracy

`go run ./cmd/accuracy` evaluates the golden brand cases and writes a dated [accuracy report](docs/accuracy.md). Use `-report` to select another output path. The **Workspace checks** run on each push to `main` attaches the regenerated report as the `accuracy-report` artifact. It uses the committed catalogues when their redistribution is verified and otherwise labels its results as synthetic CI fixtures.
