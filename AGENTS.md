# GenericMatch

Build an on-device tool for comparing catalogue entries and estimating medicine costs. Use the same pure Go engine in the browser and CLI.

- Require verified active ingredients, strengths, dosage form, and release type for catalogue matching. Abstain when any required field is missing or ambiguous. Never infer clinical interchangeability from a catalogue match.
- Use typo tolerance only to find a brand for the user to confirm. Keep prescription text, search terms, and family records on the device.
- Keep monetary values in paise and compare like quantities. Label the source and date for actual prices.
- Add table-driven tests for every matching or parsing rule. Run `go test ./...` and rebuild WASM after engine changes.
- Keep raw data in ignored `data/raw/`. Track source, retrieval date, and redistribution permissions before publishing derived data.
- Use one feature branch and PR per task. Request Codex review on each PR and record real evidence in docs/evidence before merging.
