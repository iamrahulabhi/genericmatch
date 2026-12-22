# Data sources and credits

The starter includes fictional pack prices. The following are proposed sources from the project plan. Record the exact source URL, publisher, retrieval date, publication date, permitted reuse, and attribution when adopting a dataset.

| Proposed source | Planned use | Verification still needed |
|---|---|---|
| Jan Aushadhi product and price lists | Drug code, listed formulation, pack size, and MRP | Check the current publication, units, and completeness. |
| Branded medicines dataset identified in the project plan | Brand composition, pack size, and listed price | Trace the original provider and verify date and redistribution terms. |
| Official Kendra list and India pincode directory | Store addresses and approximate map locations | Check address coverage and distinguish pincode centroids from precise locations. |
| NPPA price publications | Compare a listed price against an applicable ceiling | Verify formulation, unit, effective date, and availability before enabling the feature. |

Keep raw downloads under ignored `data/raw/`. Record processed dataset provenance in [data/sources.json](../data/sources.json) and include the required credits in the root README before publication.

## Jan Aushadhi PDF

Save the downloaded product list as `data/raw/janaushadhi.pdf`. Install `pdfplumber` with `python -m pip install pdfplumber`, then run the parser with the URL used to obtain the PDF and the actual download date.

```text
python data/scripts/parse_janaushadhi.py --source-url "<download URL>" --download-date "YYYY-MM-DD"
python -m unittest discover -s data/scripts -p test_parse_janaushadhi.py
```

The JSON uses integer paise for `mrp`. The parser retains duplicate codes, missing fields, and zero prices so they can be reviewed. The quality tests check the generated catalogue when available and use fictional rows otherwise.

## Kendra locator

Save the official PMBI export as `data/raw/kendras.pdf` or use `--kendras` to select a CSV export. Save the India Post CSV with latitude and longitude as `data/raw/pincodes.csv`. Record the exact download URLs, retrieval dates, and redistribution terms in `data/sources.json`.

```text
python data/scripts/parse_kendras.py
make build-wasm
```

The parser retains listed store coordinates. For stores without coordinates it uses the mean of distinct valid postal coordinates for the pincode. Locations without either source remain in the JSON and count toward the missing-coordinate total. The local web build copies both generated JSON files. [PMBI directory](https://janaushadhi.gov.in/near-by-kendra/) · [India Post pincode resource](https://data.gov.in/resource/all-india-pincode-directory-till-last-month)

## Monthly catalogue refresh

The workflow runs at 02:17 UTC on the first of the month and can also be run from the Actions tab on the default branch. Configure direct, publicly downloadable HTTPS file URLs in `data/sources.json` under `download_url`. The PMBI catalogue and Kendra directory accept PDF or CSV, with `download_format` defaulting to `pdf`. The pincode CSV must include latitude and longitude. The A–Z download may be a CSV or a ZIP with one CSV. When the NPPA parser is present, the workflow also checks its registered Gazette PDF.

Record verified redistribution terms for each source and set `redistribution_approved` to `true` only after confirming permission for the processed data and diff summary. Each run records download dates and SHA-256 hashes. Raw downloads stay under `data/raw/`. GitHub Actions must have permission to create pull requests. [GitHub repository workflow permissions](https://docs.github.com/en/repositories/managing-your-repositorys-settings-and-features/enabling-features-for-your-repository/managing-github-actions-settings-for-a-repository#preventing-github-actions-from-creating-or-approving-pull-requests)

`python data/scripts/diff.py` compares the new catalogue with `HEAD` by drug code and reports old and new MRP in paise. Use `--base <commit>` or `--old <file>` for a different baseline. When there is no committed snapshot, the workflow labels the first authorized refresh as the initial baseline. The PR body lists counts plus up to ten entries per category. Run the script without `--limit` for all entries.

The monthly catalogue excludes explicit zero MRPs, which PMBI labels as products under process. Missing or malformed MRPs fail validation. [PMBI product list](https://janaushadhi.gov.in/product-portfolio/product-view-list)
