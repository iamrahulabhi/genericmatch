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

**Start web app** opens a development server for the fixed ₹120 and ₹80 example. The search, prescription, and store-location workflows are listed in the [project plan](project-plan.md).
