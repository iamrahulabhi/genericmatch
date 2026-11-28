CLI_EXT ?=
ifeq ($(OS),Windows_NT)
CLI_EXT = .exe
PYTHON ?= python
else
PYTHON ?= python3
endif

.PHONY: test accuracy build-cli build-wasm

test:
	go test ./...

accuracy:
	@echo "Accuracy evaluation is pending. See docs/accuracy-report.md."

build-cli:
	go build -o build/genericmatch$(CLI_EXT) ./cmd/genericmatch

build-wasm:
	$(PYTHON) data/scripts/build_wasm.py
