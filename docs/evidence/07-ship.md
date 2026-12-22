# 7. Ship

Suggested evidence — Public Pages URL, tagged CLI release, and a clean-install check.

## Goal

## Prompts

## Model

## Codex feature

## Result

An isolated local GoReleaser run used test tags `v0.0.0` and `v0.0.1` with publication disabled. It built the six Linux, macOS, and Windows archives, generated release notes containing the CLI commit, and emitted six SHA-256 checksums. Every checksum matched. The extracted Windows amd64 executable ran from a directory with no catalogue files and returned the expected demo match and abstention. The Go tests passed and WASM rebuilt.

## Links

- [CLI release workflow](../../.github/workflows/release.yml)
- [CLI install and usage](../../README.md#install-the-cli)

## Screenshots
