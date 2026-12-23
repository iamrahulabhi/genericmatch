# GenericMatch

GenericMatch is an on-device tool in development for comparing medicine catalogue entries and estimating costs for equal quantities. The browser and CLI share a pure Go engine. Catalogue matching will require verified active ingredients, strengths, dosage form, and release type. A catalogue match does not establish clinical interchangeability.

**Status: in development**

The starter calculates the price difference between two fictional, equal-size packs. Run `make test`, `make build-cli`, or `make build-wasm` from the project root. The WASM build also needs Python 3. If your Windows installation provides MinGW Make, use `mingw32-make` in place of `make`. On Windows, run `make build-wasm PYTHON="py -3"` if you use the Python launcher.

## Install the CLI

1. Download the archive for your operating system and architecture from [GitHub Releases](https://github.com/iamrahulabhi/genericmatch/releases). Choose `amd64` for x86-64 or Intel Macs, and `arm64` for ARM64 systems, including Apple silicon. Linux and macOS use `.tar.gz`. Windows uses `.zip`.
2. Compare the archive’s SHA-256 hash with the matching line in the release’s `checksums.txt`. Use `sha256sum <archive>` on Linux, `shasum -a 256 <archive>` on macOS, or `Get-FileHash -Algorithm SHA256 <archive>` in PowerShell.
3. Extract the archive. Run `./genericmatch` on Linux or macOS, or `.\genericmatch.exe` in PowerShell. To invoke it from any directory, place the executable in a directory on your `PATH`.

## Use the CLI

Each release embeds a fictional catalogue for offline use. The example works without a network connection or catalogue files.

```sh
./genericmatch "Example 20 Tablet" "Example 20 Tablet SR"
```

For real catalogue comparisons, put all three local files at the default paths shown below, or pass the paths explicitly. Paths are relative to the directory where you run the command. If the default files are incomplete and no catalogue paths are supplied, the CLI uses the embedded demo.

```sh
./genericmatch -brands data/processed/brands.json -generics data/processed/janaushadhi.json -sources data/sources.json "Augmentin 625" "Pan 40"
```

## Data sources

The planned catalogue source is Jan Aushadhi. The starter uses fictional prices. Record the source, retrieval date, and redistribution permissions before publishing derived data. See the [data sources notes](docs/data-sources.md).

See the [user guide](docs/user-guide.md) for the starter and the [evidence pack](docs/evidence/README.md) for project records.

## Accuracy

`go run ./cmd/accuracy` evaluates the golden brand cases and writes a dated [accuracy report](docs/accuracy.md). Use `-report` to select another output path. The **Workspace checks** run on each push to `main` attaches the regenerated report as the `accuracy-report` artifact. It uses the committed catalogues when their redistribution is verified and otherwise labels its results as synthetic CI fixtures.

## Codex skills

Point Codex to the skill file when starting one of these tasks from the repository.

- [add-synonym](skills/add-synonym/SKILL.md) takes a verified variant and canonical ingredient name, adds the mapping and normalizer test, and reports the accuracy change on the same catalogue inputs.
- [add-data-source](skills/add-data-source/SKILL.md) takes a source and its format, then scaffolds a parser, tests, a source metadata entry, and a README data credit.
