# 4. Test

Suggested evidence — Executed tests, golden set results, and observed failure cases.

## Goal

## Prompts

> CI is green on GitHub; deliberately break one golden row in a test PR and confirm CI fails

## Model

## Codex feature

## Result

2026-11-28. All six Jan Aushadhi parser tests passed with Python 3.12 and pdfplumber 0.11.11. A separate extraction check used a generated two-page PDF with repeated column headers and a row split across pages. It returned one completed record with an MRP of 1,250 paise. The CLI also returned exit status 1 for a missing source PDF.

2026-11-28 brand and golden-set check. The A–Z CSV contained 253,973 allopathic rows. The generated brands JSON had 246,068 rows. Its name, manufacturer, and pack-size row counts matched the active source rows, and 7,905 discontinued rows were excluded. The 50 golden cases were hand-written against the supplied Jan Aushadhi CSV snapshot, with 40 catalogue codes and 10 no-exact-match cases. The Go command loaded all 50, and `go test ./...` passed. The Jan Aushadhi snapshot hash is recorded in `data/sources.json`. Its retrieval date was unavailable.

2026-11-29 engine parser check. All 73 parser cases and `go test ./...` passed. The browser WASM build succeeded with VCS stamping disabled after the sandboxed Git ownership check failed.

2026-11-29 catalogue parser audit. Converted the supplied 2,453-row Jan Aushadhi CSV into temporary JSON and checked every name. Reviewed failures and added cases for percentage strengths, compact concentration denominators, million IU, and labels that should still be rejected. Coverage increased from 1,400 of 2,453 (57.07%) to 1,546 of 2,453 (63.02%). Outside the Surgical & Medical Consumables group, 1,538 of 2,134 rows parsed (72.07%). The 90% target was unmet. All 86 parser cases passed, the full Go suite passed, and WASM rebuilt.

2026-11-29 ingredient normalization check. All 31 embedded alias cases passed, including the abstention checks for clavulanate potassium labels with an unspecified strength basis. The normalization tests also covered exact mass conversion, concentration denominators, key ordering, and missing fields. The full Go suite passed, the browser WASM rebuilt, and the engine tests ran successfully as WASM under Node.

2026-12-19 exact matching check. The full Go suite passed. Running `go test ./engine -run '^TestExactMatchProperty$' -count=10` passed 5,000 generated cases across ten runs. The WASM build succeeded with local VCS stamping disabled. The 50 golden cases produced 46 correct, four missed, zero wrong, and zero unsafe matches. The four misses were traced to salt-specific names in the generic catalogue and corresponding names without a salt in the brand composition.

2026-12-19 CLI and CI check. The full Go suite and all ten Python tests passed locally. The accuracy command recorded three correct decisions with the synthetic CI fixtures. On the local 50-case dataset it reported 46 correct, four missed, zero wrong, and zero unsafe. A CLI smoke run returned an exact match for Dolo 650 Tablet and abstained for the two abbreviated queries. The GitHub workflow itself has yet to run.

2026-12-19 strict CI fixture check. The unmodified fixture produced three correct decisions. Changing the expected code for Example 20 Tablet from 1 to 2 in a temporary copy produced one wrong result and exit status 1. The local CLI also printed the pharmacist message for an unknown brand.

The feature pull request passed GitHub Actions. A separate draft pull request changed exactly one expected code and failed at the exact matching step.

2026-12-19 browser WASM check. The full Go suite passed. The combined index was built from the local brand JSON and the CSV-derived Jan Aushadhi JSON. The WASM build copied the index and the Go SDK runtime into `web/public/`. A Node smoke run loaded the real index through `genericmatch.load`, returned code 39 and 12,700 paise of estimated savings for Augmentin 625, and abstained for an unknown name. It also checked the response before loading and after a malformed reload.

2026-12-19 browser transfer check. The browser build serves a 4,163,337-byte gzip index and a 1,178,634-byte gzip WASM file. The uncompressed index is 33,574,084 bytes. Three cold Node runs of the production JavaScript bundle with a minimal DOM shim, simulated shared 25 Mbps throughput, and 50 ms response delay made WASM callable in 872–919 ms. The first catalogue match took 6.0–6.3 seconds. Each console result agreed with the CLI on the Augmentin brand, composition, generic name, code, prices, and savings. The browser host was unavailable for a native browser measurement.

2026-12-19 brand search check. All four expected names appeared in the top three over 241,954 distinct names from 246,068 brand rows. The native Go benchmark measured about 2.5–5.5 ms per warm query. In Node, the first WASM search took about 4.2 seconds including index construction. The next three took 8–14 ms. The mistyped Augmentin query suggested the full catalogue name and returned no exact match when passed directly to the match API. Go tests and the Vite build passed.

Web UI check. The Vite production build passed. A Node worker-thread and DOM harness exercised the built bundles with the local catalogue. It verified typo suggestions, keyboard focus, explicit brand selection, Augmentin code 39 and savings, and the unmatched state. The browser host was unavailable for visual verification at 360 px.

Result and request check. The production UI harness passed the matched and unmatched flows after the reason and safety line were moved into the shared result card. The worker harness observed only local requests for `engine.wasm.gz` and `index.json.gz`, with the local `wasm_exec.js` loaded as a module. The native browser host remained unavailable for a phone layout check or a DevTools capture.

Prescription mode check. The Go suite passed with tests for packs of 10, 15 and 30, fractional daily quantities, rounding, negative savings, and incomplete price and formulation data. WASM rebuilt and the Vite build passed. The production-worker UI harness entered four synthetic rows separated by commas and a newline. Three rows had exact catalogue matches and two had daily tablet counts. The summary showed monthly savings of ₹456.21 and yearly savings of ₹5,550.56. The worker requested only local assets.

Kendra locator check. The historical PMBI Diwas PDF yielded 75 of 75 rows with addresses and pincodes. All 75 lacked supplied store coordinates. The two official pincode CSV downloads inspected lacked latitude and longitude columns, so the coordinate join was verified with fixtures. The Python suite and the web distance tests passed. No nationwide geocoded catalogue was produced.

Kendra acceptance check. The parser now prints percentage coverage and lists the name, state, and pincode of every unresolved row. The parser tests passed. A production-bundle DOM harness simulated denied geolocation and entered Pune pincode 411001. It showed the five nearest synthetic rows from six candidates, with approximate distances and directions links. The live map and nationwide coverage remain unverified without the official coordinate file.

Pages build check. An isolated checkout-style staging directory built the fictional index, Go WASM, runtime, and Vite assets with the `/genericmatch/` base. The resulting artifact included the compressed fixture index. GitHub confirmed that the repository's Pages publishing source is set to GitHub Actions. The workflow runs on pushes to `main`.

Accuracy normalization check. The golden CSV in the workspace and on GitHub main contained 50 rows. The baseline reported 46 correct and four misses, all caused by brand records omitting a documented salt. The four corrections were limited to the verified products and tested individually. A strict rerun reported 50 correct, zero wrong, zero missed and zero unsafe. The Go suite passed and WASM rebuilt. The golden CSV was unchanged.

The prescription branch merge with `main` passed the Go suite, all 14 Python tests, all three web distance tests, and the three strict accuracy fixtures. WASM rebuilt and the production demo build emitted assets under `/genericmatch/`.

NPPA ceiling check. The official Gazette PDF yielded 767 rows and the browser index linked 347 distinct comparable keys. The Go suite passed with five dated Gazette examples and cases for exact price boundaries, strength, form, release, missing prices, pack units, and conflicting ceilings. All 19 Python tests passed. WASM rebuilt and the Vite build passed. The rebuilt WASM returned 205 paise per tablet for the Dolo 650 catalogue entry, 692 paise per tablet for Telma 40, and no ceiling for an unknown name.

Privacy and safety check. Headless Chrome ran both production builds with fictional catalogue data. Search, matched and unmatched results, and prescription estimates used local files and left the URL unchanged. All three result states showed the safety reminder. The demo showed fixture provenance and issued zero tile requests. The local locator requested two local data files and made nine intercepted OpenStreetMap tile requests after a pincode lookup. The pincode was absent from the request URLs. Both builds opened the About page from the project base path, and the exercised result flows triggered zero CSP violations. The build audit rejected a test domain inside a gzip catalogue.

The privacy PR initially failed its build audit under Go 1.27.5. The binary contained the Go runtime's GODEBUG help URL. Rebuilding locally with the same compiler reproduced the rejection in both raw and gzipped WASM. The corrected audit passed against those assets. A regression test verifies that other URLs in WASM and the same Go URL in JavaScript still fail.

Therapy-group report check. The strict local runs returned 50 of 50 and 150 of 150 correct decisions on the committed and expanded golden sets, with zero wrong, missed, or unsafe matches. There was no parser or synonym failure to fix in those runs. The synthetic CI report returned three correct decisions and zero unsafe matches. The Go suite verified grouping by expected drug code for wrong and missed cases and checked the dated Markdown totals.

Expanded golden check. Hand-labeled 150 additional cases against the local branded and PMBI snapshots. The 300-row local set includes 60 expected abstentions. A baseline run returned 299 correct, one missed, and zero unsafe matches. The miss came from the space in PMBI's methyl ergometrine spelling. Added the verified alias and a normalizer regression case. The strict rerun on the same inputs returned 300 correct and zero wrong, missed, or unsafe matches. The Go suite passed and WASM rebuilt.

Pharmacist and sharing check. Headless Chrome at 360 px showed the matched generic name, each strength, form, and drug code. A mixed prescription retained the unmatched row without assigning a generic. The savings report printed to a single PDF page. The Web Share API payload was verified with a browser stub, and the fallback downloaded a valid PNG. The canvas drew the amount, app URL, and fixed labels without medicine names. The production build passed the domain audit and issued only same-origin asset requests. A native phone share sheet was not exercised.

Pharmacist acceptance follow-up. At 360 px, the detail text was at least 22 CSS pixels and the dialog fit without horizontal scrolling. Arm's-length readability on a physical phone was not measured. Chrome again printed a single page. The downloaded PNG contained exactly two text elements, the ₹10.00 demo savings figure and the public app URL.

Family list check. Headless Chrome added two fictional members and three medicines in the production demo. The family estimate was ₹120.00 branded and ₹90.00 generic per 30 days on two comparable medicines. The shared-ingredient warning appeared only for the member with both products. The first 15-tablet pack showed a 15-day refill estimate at one tablet daily. Reload preserved the list, Export downloaded the expected JSON, and Delete all left an empty list after another reload. No values appeared in URLs or web storage, and all observed HTTP requests were same-origin static assets. Go tests, nine web tests, the WASM rebuild, and the build domain audit passed.

Family acceptance check. A local production browser run used the Dolo 650 Tablet and Crocin Advance Tablet catalogue records for one fictional member. The list displayed “Both contain paracetamol. Check with your doctor.” The Dolo entry used a 15-tablet pack, two tablets per day, and a start date three days earlier. A hand calculation gives seven complete days of doses, minus three elapsed days, so the expected reminder was “Runs out in 4 days.” Both medicines survived reload and were absent after Delete all and another reload.

Browser OCR check. All five synthetic strips produced their expected full brand chips in the production demo build. Headless Chrome monitored the page and worker traffic through DevTools and observed zero match requests across all five scans. Clicking the Example 20 chip sent one match request and returned demo drug code 1. The browser made only same-origin HTTP GETs, including for the OCR worker, WASM core, and English data. No image or OCR text was sent over the network, and the browser reported no CSP violations. Physical strip recognition and the camera picker on a phone remain unverified.

Family-list merge check. Combined the family and OCR worker handlers and retained both privacy disclosures. All Go and 11 web tests passed, WASM rebuilt, OCR recognized all five synthetic strips, and the Vite production build passed its domain audit.

Pharmacist merge check. The prescription response retains pharmacist details, verified ingredients, and pack counts. Go and 11 web tests passed, WASM rebuilt, OCR recognized all five synthetic strips, and the production build passed its domain audit. Headless Chrome verified the dialog at 360 pixels, a one-page printout, the share payload, and the PNG download.

## Links

- [Synthetic OCR fixtures](../../testdata/ocr/README.md)
- [Family refill and duplicate tests](../../web/test/family.test.mjs)

- [EDQM identity reference for methyl ergometrine](https://sds.edqm.eu/pdf/SDS/EDQM_201600577_1.0_SDS_EN.pdf#page=1)

- [Generated accuracy report](../accuracy.md)

- [Original privacy build failure](https://github.com/iamrahulabhi/genericmatch/actions/runs/50973168948)
- [Passing privacy build after the audit fix](https://github.com/iamrahulabhi/genericmatch/actions/runs/50974400470)
- [NPPA ceiling price extraction and local build](../data-sources.md#nppa-ceiling-price-snapshot)
- [NPPA comparison tests](../../internal/catalog/ceilings_test.go)

- [Parser tests](../../data/scripts/test_parse_janaushadhi.py)
- [Golden cases](../../testdata/golden_matches.csv)
- [December 19 exact matching results](../accuracy-report.md)
- [Passing feature pull request run](https://github.com/iamrahulabhi/genericmatch/actions/runs/50505909158)
- [Failing test pull request run](https://github.com/iamrahulabhi/genericmatch/actions/runs/50505912651)

## Screenshots

Screenshot capture was unavailable. The linked GitHub Actions runs record the observed pass and failure.
