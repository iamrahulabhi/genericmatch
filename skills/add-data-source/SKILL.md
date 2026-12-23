---
name: add-data-source
description: Scaffold a GenericMatch data source with a parser, fixture tests, source metadata, and a README data credit.
---

# Scaffold a data source

1. Read the repository's `AGENTS.md`. Determine the source identifier, publisher, official URL, format, and expected output fields. Inspect an example export when one is available. Use the publisher's metadata for dates and permissions, and leave unknown dates as `null` and unverified terms as `"unverified"`.
2. Add `data/scripts/parse_<source>.py`, following the nearest existing parser. Default to an input under `data/raw/` and write normalized JSON under `data/processed/`. Keep parsing callable from tests and provide a CLI that exits nonzero on malformed input. If no input schema is available, scaffold the CLI to fail with a clear diagnostic and identify the missing schema in the handoff. Represent money in integer paise and retain the source's unit or pack basis if applicable.
3. Add `data/scripts/test_parse_<source>.py` with small, synthetic examples. Cover the expected output fields and a malformed input, or the explicit missing-schema error for an unfinished scaffold.
4. Add an entry to `data/sources.json` with `publisher`, `source_url`, `last_updated`, `download_date`, and `redistribution_permissions`. Record a verified direct `download_url` and the relevant unit metadata when available. Under **Data sources** in the root README, add a credit naming the dataset and publisher and linking to the source.
5. Run `python -m pytest data/scripts`. Run the new parser on a supplied sample when its schema is known, and report the output and any missing inputs or rights. Keep downloads in the ignored raw directory and withhold derived data from publication until redistribution is verified.
