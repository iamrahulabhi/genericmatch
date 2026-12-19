# Catalogue matching accuracy

The local 50-case run returned 46 correct decisions, four misses, and zero wrong or unsafe matches.

| Measure | Target | Observed |
|---|---|---|
| Hand-verified cases | 300, including 20% with no exact catalogue match | 50, including 10 with no expected match |
| Correct decisions across all cases | At least 95% | 92% |
| Wrong-strength or wrong-form matches | 0 | 0 |

The December 19, 2026 run used the supplied Jan Aushadhi CSV converted to `build/janaushadhi.json`, the processed A–Z brand data, and the hand-written golden CSV. The data source record includes the Jan Aushadhi snapshot hash. [Data sources](../data/sources.json) · [Golden cases](../testdata/golden_matches.csv)

```text
go run ./cmd/accuracy -generics build/janaushadhi.json
```

The misses were Glyciphage Tablet, Glyciphage 250 Tablet, Concor COR 2.5 Tablet, and Envas 2.5 Tablet. The generic catalogue lists a salt in each case while the brand composition lists the ingredient without that salt. The available names yield no exact key.
