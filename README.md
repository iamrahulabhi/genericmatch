# GenericMatch

GenericMatch helps families compare the listed formulation and price of a branded medicine with a Jan Aushadhi catalogue entry. Brand names and pack sizes can make price comparisons hard. GenericMatch checks the formulation first, then estimates the cost of buying the same quantity. Bring the result to a pharmacist or doctor before switching.

**[Try the live demo](https://iamrahulabhi.github.io/genericmatch/)** with `Example 20 Tablet`. The demo uses fictional products and prices.

> Demo GIF placeholder. A short recording of search, brand confirmation, and the result card will go here.

## Features

| Feature | Where it works |
|---|---|
| Typo-tolerant brand suggestions, exact catalogue matching, and price comparison | Browser demo and local web app. The CLI accepts exact brand names. |
| Prescription estimates with monthly and yearly costs | Browser demo and local web app. Only comparable rows contribute to savings. |
| Nearby Jan Aushadhi Kendra results by location or pincode | Local web app with a Kendra listing and a geocoded pincode directory. |
| NPPA ceiling comparison for supported exact formulations | Local web app with the dated NPPA snapshot. The comparison uses the published ceiling before applicable GST. |
| Offline CLI with an embedded demo catalogue | [Published release](https://github.com/iamrahulabhi/genericmatch/releases/tag/v0.1.0) for Linux, macOS, and Windows. |

Search and prescription processing run in the browser. Medicine names stay out of URLs. When you display the locator map, the app requests OpenStreetMap tiles for the visible area.

Browser [strip scanning](https://github.com/iamrahulabhi/genericmatch/pull/16), the [on-device family list](https://github.com/iamrahulabhi/genericmatch/pull/17), and the [pharmacist, print, and share views](https://github.com/iamrahulabhi/genericmatch/pull/18) are in feature PRs.

## How matching works

1. Type a brand name and select the catalogue suggestion that matches your label.
2. The Go engine parses the active ingredients and strengths, applies verified spelling aliases, and compares dosage form and release type.
3. A match requires every field to agree. If any field is missing or ambiguous, or if the catalogue has no exact match, the app abstains.

A catalogue match does not establish clinical interchangeability, current stock, or the price at the counter. Estimates use dated catalogue prices and countable pack quantities. Confirm with your doctor or pharmacist before switching. [How matching works](docs/how-matching-works.md)

## Accuracy

The December 23, 2026 local evaluation scored **300/300 correct with zero unsafe matches**, including **60 expected abstentions**. This result describes the hand-curated evaluation set.

The [accuracy report](docs/accuracy.md) shows the input set, total decisions, and results by therapy group. Each push to `main` regenerates it as the `accuracy-report` artifact. CI labels its results as synthetic fixtures when verified, redistributable catalogue inputs are unavailable. [Evaluation evidence](docs/evidence/04-test.md)

## Data sources and licenses

| Source and credit | Use and license status |
|---|---|
| Pharmaceuticals & Medical Devices Bureau of India (PMBI), [Jan Aushadhi product list](https://janaushadhi.gov.in/product-portfolio/product-view-list) | Formulations, drug codes, pack labels, and MRPs. Redistribution terms for the supplied snapshot are unverified. |
| Shudhanshu Singh, [A–Z Medicine Dataset of India](https://www.kaggle.com/datasets/shudhanshusingh/az-medicine-dataset-of-india) | Brand names, compositions, pack labels, and prices. The [Kaggle dataset metadata](https://www.kaggle.com/api/v1/datasets/view/shudhanshusingh/az-medicine-dataset-of-india) lists [CC BY-SA 4.0](https://creativecommons.org/licenses/by-sa/4.0/). The source register still marks redistribution of the local snapshot as unverified. |
| PMBI, [Jan Aushadhi Kendra directory](https://janaushadhi.gov.in/near-by-kendra/) | Store names and addresses. Redistribution terms for the available exports are unverified. |
| Department of Posts, Ministry of Communications, [All India Pincode Directory](https://data.gov.in/resource/all-india-pincode-directory-till-last-month) | Pincode lookup. The [government catalogue entry](https://aikosh.indiaai.gov.in/home/datasets/details/all_india_pincode_directory_till_last_month_1.html) lists the [Government Open Data License – India](https://www.meity.gov.in/static/uploads/2024/02/Gazette-Notification_OpenDataLicense_13.02.2017.pdf#page=3). Check the terms and coordinate fields of the exact download before using it. |
| National Pharmaceutical Pricing Authority (NPPA), [Gazette order S.O. 1575(E)](https://nppa.gov.in/storage/uploads/tender/0fd8be342c35d5a46a13b281cadc5e4f.pdf) | Dated ceiling prices. Redistribution terms for the processed snapshot are unverified. |
| [OpenStreetMap contributors](https://www.openstreetmap.org/copyright) | Map data under the Open Database License. Requests to OpenStreetMap’s tile server follow its [tile usage policy](https://operations.osmfoundation.org/policies/tiles/). |

The live demo and release binary use fictional fixtures. Record the publisher, source URL, dates, units, attribution, and redistribution terms in the [source register](data/sources.json) before publishing derived data. [Data preparation](docs/data-sources.md)

## Local setup

Install Git, Go 1.22 or newer, Node.js 22, and Python 3. The Unix example also uses Make. Clone the repository and enter it.

```sh
git clone https://github.com/iamrahulabhi/genericmatch.git
cd genericmatch
```

Build the fictional catalogue and start the browser demo from the repository root.

```sh
go run ./cmd/buildindex -brands testdata/ci/brands.json -generics testdata/ci/janaushadhi.json -sources testdata/ci/sources.json
make build-wasm
npm --prefix web install
VITE_CATALOGUE_MODE=demo npm --prefix web run dev
```

In Windows PowerShell, run these commands instead. Windows can build WASM through Python without Make.

```powershell
go run ./cmd/buildindex -brands testdata/ci/brands.json -generics testdata/ci/janaushadhi.json -sources testdata/ci/sources.json
python data/scripts/build_wasm.py
npm --prefix web install
$env:VITE_CATALOGUE_MODE = 'demo'
npm --prefix web run dev
```

Open the local URL that Vite prints. Search for `Example 20 Tablet` to see a match or `Example 20 Tablet SR` to see an abstention. Press `Ctrl+C` in the terminal to stop the server.

For real local comparisons, follow the [data preparation guide](docs/data-sources.md), build the index with `go run ./cmd/buildindex`, and rebuild WASM. [More usage examples](docs/user-guide.md)

## CLI install and usage

1. Download your OS and architecture archive from [v0.1.0](https://github.com/iamrahulabhi/genericmatch/releases/tag/v0.1.0). Choose `amd64` for x86-64, including Intel Macs, or `arm64` for ARM64, including Apple silicon. Linux and macOS use `.tar.gz`. Windows uses `.zip`.
2. Compare the archive’s SHA-256 hash with its line in `checksums.txt`. Use `sha256sum <archive>` on Linux, `shasum -a 256 <archive>` on macOS, or `Get-FileHash -Algorithm SHA256 <archive>` in PowerShell.
3. Extract the executable and run `./genericmatch "Example 20 Tablet" "Example 20 Tablet SR"` on Linux or macOS, or `.\genericmatch.exe "Example 20 Tablet" "Example 20 Tablet SR"` in PowerShell. Add its directory to `PATH` to run it from anywhere.

The embedded fictional catalogue works without internet access or extra files. To use real local copies, pass `-brands`, `-generics`, and `-sources` before the brand names.

## Architecture

```mermaid
flowchart LR
    Raw["Local source PDFs and CSVs"] --> Prep["Python parsers"]
    Prep --> JSON["Processed catalogues and provenance"]
    JSON --> Index["Go index builder"]
    Fixtures["Public demo fixtures"] --> Index
    Index --> Browser["TypeScript UI and browser worker"]
    Index --> Bundle["Embedded demo index"]
    Bundle --> CLI["Offline CLI"]
    JSON --> CLI
    Engine["Shared Go parsing, matching and savings"] --> CLI
    Engine --> WASM["Go WASM"]
    WASM --> Browser
    Engine --> QA["Golden accuracy runner"]
    JSON --> QA
```

## How Codex was used

Each link opens the evidence for that stage. [Evidence index](docs/evidence/README.md)

| Stage | Work recorded |
|---|---|
| [01 Understand](docs/evidence/01-understand.md) | Inspected catalogue rows and identified the fields required for comparison. |
| [02 Plan](docs/evidence/02-plan.md) | Planned a shared Go engine and rules for abstaining on unclear entries. |
| [03 Build](docs/evidence/03-build.md) | Implemented exact catalogue matching and quantity-adjusted CLI estimates. |
| [04 Test](docs/evidence/04-test.md) | Ran parser, fixture, golden-set, and browser checks. |
| [05 Review](docs/evidence/05-review.md) | Followed up on review findings about strict CI, search, and price provenance. |
| [06 Document](docs/evidence/06-document.md) | Documented the catalogue-maintenance skills and verified the public About page. |
| [07 Ship](docs/evidence/07-ship.md) | Verified the public demo and ran a downloaded CLI from a clean folder. |
| [08 Automate](docs/evidence/08-automate.md) | Tested refresh and diff tooling with fixtures and logged a real synonym-skill run. |

The repository skills are [add-synonym](skills/add-synonym/SKILL.md) and [add-data-source](skills/add-data-source/SKILL.md).

## Contributing

1. Read [AGENTS.md](AGENTS.md) and create a feature branch for one task.
2. Use synthetic fixtures in public tests and add table-driven coverage for matching or parsing changes.
3. Run the relevant checks, record the results in the evidence pack, and request `@codex review` on the PR.

See [CONTRIBUTING.md](CONTRIBUTING.md) for commands and the data-review process.
