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
