package main

import _ "embed"

//go:embed mf_openapi.yaml
var embeddedSpec []byte
