# Catalogue matching accuracy

The available 50-row golden CSV returned 46 correct decisions and four misses before the normalization fix. After the fix it returned 50 correct decisions, zero wrong, zero missed, and zero unsafe matches. The 150-row snapshot was unavailable in the workspace and on GitHub main.

| Measure | Target | Observed |
|---|---|---|
| Hand-verified cases | 300, including 20% with no exact catalogue match | 50, including 10 with no expected match |
| Correct decisions across all cases | At least 95% | 100% of 50 cases |
| Wrong-strength or wrong-form matches | 0 | 0 |

The December 19, 2026 run used the supplied Jan Aushadhi CSV converted to `build/janaushadhi.json`, the processed A–Z brand data, and the hand-written golden CSV. The data source record includes the Jan Aushadhi snapshot hash. [Data sources](../data/sources.json) · [Golden cases](../testdata/golden_matches.csv)

```text
go run ./cmd/accuracy -strict -golden testdata/golden_matches.csv -generics build/janaushadhi.json
```

| Baseline failure cause | Count |
|---|---:|
| Parser | 0 |
| Synonym or name normalization | 4 |
| Unit | 0 |
| Dosage form | 0 |
| Release type | 0 |
| No generic exists | 0 |

| Brand | Expected drug code | Verified ingredient and strength basis |
|---|---:|---|
| Glyciphage Tablet | 145 | Metformin hydrochloride 500 mg. [Indian Railways inspected product list](https://rb.indianrailways.gov.in/public/ourOrganization/public/pdf/Franco%20Indian%20Pharmaceuticals%20PvtLtd_d126173d_1761619937050.pdf#page=2) |
| Glyciphage 250 Tablet | 2706 | Metformin hydrochloride 250 mg. [Indian Railways inspected product list](https://rb.indianrailways.gov.in/public/ourOrganization/public/pdf/Franco%20Indian%20Pharmaceuticals%20PvtLtd_d126173d_1761619937050.pdf#page=2) |
| Concor COR 2.5 Tablet | 1531 | Bisoprolol fumarate 2.5 mg. [Merck product information](https://www.fachinfo.de/fi/pdf/000640/concor-cor#page=1) |
| Envas 2.5 Tablet | 2163 | Enalapril maleate 2.5 mg. [Cadila formulations catalogue](https://www.oldsite.cadilapharma.com/businesses/formulations/) |

Each correction is scoped to the listed brand, ingredient, strength, and plain tablet form. The golden CSV was unchanged.
