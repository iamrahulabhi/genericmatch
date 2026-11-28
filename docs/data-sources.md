# Data sources and credits

The starter includes fictional pack prices. The following are proposed sources from the project plan. Record the exact source URL, publisher, retrieval date, publication date, permitted reuse, and attribution when adopting a dataset.

| Proposed source | Planned use | Verification still needed |
|---|---|---|
| Jan Aushadhi product and price lists | Drug code, listed formulation, pack size, and MRP | Check the current publication, units, and completeness. |
| Branded medicines dataset identified in the project plan | Brand composition, pack size, and listed price | Trace the original provider and verify date and redistribution terms. |
| Official Kendra list and India pincode directory | Store addresses and approximate map locations | Check address coverage and distinguish pincode centroids from precise locations. |
| NPPA price publications | Compare a listed price against an applicable ceiling | Verify formulation, unit, effective date, and availability before enabling the feature. |

Keep raw downloads under ignored `data/raw/`. When the pipeline is built, record processed dataset provenance in `data/sources.json` and include the required credits in the root README.
