# GenericMatch

GenericMatch is an on-device tool in development for comparing medicine catalogue entries and estimating costs for equal quantities. The browser and CLI share a pure Go engine. Catalogue matching will require verified active ingredients, strengths, dosage form, and release type. A catalogue match does not establish clinical interchangeability.

**Status: in development**

The starter calculates the price difference between two fictional, equal-size packs. Run `make test`, `make build-cli`, or `make build-wasm` from the project root. The WASM build also needs Python 3. If your Windows installation provides MinGW Make, use `mingw32-make` in place of `make`. On Windows, run `make build-wasm PYTHON="py -3"` if you use the Python launcher.

## Data sources

The planned catalogue source is Jan Aushadhi. The starter uses fictional prices. Record the source, retrieval date, and redistribution permissions before publishing derived data. See the [data sources notes](docs/data-sources.md).

See the [user guide](docs/user-guide.md) for the starter and the [evidence pack](docs/evidence/README.md) for project records.

## Codex skills

Point Codex to the skill file when starting one of these tasks from the repository.

- [add-synonym](skills/add-synonym/SKILL.md) takes a verified variant and canonical ingredient name, adds the mapping and normalizer test, and reports the accuracy change on the same catalogue inputs.
- [add-data-source](skills/add-data-source/SKILL.md) takes a source and its format, then scaffolds a parser, tests, a source metadata entry, and a README data credit.
