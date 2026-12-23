# 7. Ship

Suggested evidence — Public Pages URL, tagged CLI release, and a clean-install check.

## Goal

## Prompts

## Model

## Codex feature

## Result

An isolated local GoReleaser run used test tags `v0.0.0` and `v0.0.1` with publication disabled. It built the six Linux, macOS, and Windows archives, generated release notes containing the CLI commit, and emitted six SHA-256 checksums. Every checksum matched. The extracted Windows amd64 executable ran from a directory with no catalogue files and returned the expected demo match and abstention. The Go tests passed and WASM rebuilt.

The published `v0.1.0` release contains all six platform archives and `checksums.txt`. The Windows amd64 archive was downloaded from GitHub and its SHA-256 matched. Only `genericmatch.exe` was extracted into a clean folder. It returned demo drug code 1 for Example 20 Tablet and abstained on Example 20 Tablet SR.

The published Pages demo passed a browser check for a misspelled brand query, an exact match, a release-type abstention, visible safety reminders, and a prescription estimate of ₹10.00 per month for one tablet daily. The URL stayed unchanged while entering medicines. The public demo uses fictional catalogue records and its locator is hidden. The Windows amd64 download from the published CLI release also ran from a folder containing only the executable after its checksum was verified.

## Links

- [Live Pages demo](https://iamrahulabhi.github.io/genericmatch/)
- [Published CLI release](https://github.com/iamrahulabhi/genericmatch/releases/tag/v0.1.0)
- [Passing v0.1.0 release workflow](https://github.com/iamrahulabhi/genericmatch/actions/runs/50976096062)
- [CLI release workflow](../../.github/workflows/release.yml)
- [CLI install and usage](../../README.md#install-the-cli)

## Screenshots
