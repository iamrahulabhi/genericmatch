package main

import _ "embed"

//go:generate go run ../buildindex -brands ../../testdata/ci/brands.json -generics ../../testdata/ci/janaushadhi.json -sources ../../testdata/ci/sources.json -out index.json

//go:embed index.json
var embeddedIndex string
