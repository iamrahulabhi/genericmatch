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

Open **Prescription mode** to enter one brand per line or a comma-separated list. Enter tablets per day for any row you want to include in the estimate. A blank daily count still allows an exact catalogue match to be counted. The cost totals include rows with an exact tablet match, known pack prices and quantities, and a positive daily count. Estimates use 30 days per month and 365 days per year.

Choose **Show to pharmacist** on a search result or prescription summary to see the matched generic name, strengths, form, and Jan Aushadhi drug code in large text. Once the prescription has a cost estimate, **Print savings report** prints a one-page cost summary. **Share savings image** opens your device's share menu when image sharing is supported and downloads a PNG otherwise. The image shows the monthly estimate and app URL without medicine names.

Open **Find a nearby Jan Aushadhi Kendra** to use browser location permission or enter a pincode. The list shows up to five Kendras by straight-line distance. A pincode-centre pin is approximate, and directions for one use the listed store address. The locator looks up pincodes against local data and requests OpenStreetMap tiles only when displaying results. [Preparing the locator files](data-sources.md#kendra-locator)

## GitHub Pages

The public demo includes prescription estimates using fictional catalogue entries. The Kendra locator is available in local builds with the locator data files.

The Pages workflow builds and publishes the fictional demo on pushes to `main`. The demo uses the repository's test catalogue, including `Example 20 Tablet`. It uses the repository name as its base path. The source footer reads publisher dates and retrieval dates from `data/sources.json`. Last-updated dates are shown as unavailable when the publisher date has yet to be recorded.
