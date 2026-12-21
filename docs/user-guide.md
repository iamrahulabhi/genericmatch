# Trying the starter

From the project root, pass one or more catalogue brand names to the CLI.

```text
go run ./cmd/genericmatch "Dolo 650 Tablet" "PAN 40 Tablet"
```

The CLI uses complete brand names and ignores case. It reads `data/processed/brands.json`, `data/processed/janaushadhi.json`, and `data/sources.json` by default. Use `-brands`, `-generics`, and `-sources` before the brand names to select other files. Prices are in paise. When tablet or capsule pack quantities are known, savings estimate the price difference for the quantity sold in one brand pack.

Open the project folder in VS Code and follow the [setup instructions](../README.md). Choose **Terminal → Run Task → Run CLI example** to compare fictional equal-size packs. The defaults are ₹120 and ₹80. The CLI prints the difference in paise, so `4000 paise` means ₹40.

To try a different pair, run this command from the project root.

```sh
go run ./cmd/genericmatch -brand-paise 9000 -generic-paise 10000
```

The expected difference is −1000 paise. In this example, the second pack costs ₹10 more.

Build the browser index from the processed catalogues, then build WASM.

```text
go run ./cmd/buildindex
make build-wasm
```

If the Jan Aushadhi JSON is stored elsewhere, pass its path with `-generics`. The build places `engine.wasm`, `wasm_exec.js`, and the compressed engine and index in `web/public/`. **Start web app** opens the catalogue search. The page downloads the gzip files and decompresses them locally.

Type a brand name to see suggestions, then select the full catalogue name to check for an exact match. You can move through suggestions with the arrow keys and select with Enter. The page shows pack prices with their sources and retrieval dates where available. Search and matching run in a local worker.

## GitHub Pages

The Pages workflow builds and publishes the fictional demo on pushes to `main`. The demo uses the repository's test catalogue, including `Example 20 Tablet`. It uses the repository name as its base path. The source footer reads publisher dates and retrieval dates from `data/sources.json`. Last-updated dates are shown as unavailable when the publisher date has yet to be recorded.
