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

## NPPA ceiling price snapshot

The local NPPA file is S.O. 1575(E), issued March 25, 2026 and effective April 1, 2026. Its published ceilings exclude applicable GST. [Official Gazette order](https://nppa.gov.in/storage/uploads/tender/0fd8be342c35d5a46a13b281cadc5e4f.pdf)

With the PDF saved as `data/raw/nppa.pdf`, run `python data/scripts/parse_nppa.py`, then `go run ./cmd/buildindex -ceilings data/processed/ceiling_prices.json` and `make build-wasm`. The script checks the registered PDF hash and row count in [sources.json](../data/sources.json).

The browser compares pack prices against a dated ceiling only for exact tablet and capsule keys with comparable count units. The comparison uses catalogue prices and the published pre-GST ceiling. It cannot establish a current legal price or overcharge. The Pages workflow builds without these local price records while redistribution permission is unverified.
