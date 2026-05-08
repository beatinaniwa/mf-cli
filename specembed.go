package main

import _ "embed"

//go:embed mf_openapi.yaml
var embeddedAccountingSpec []byte

//go:embed iv_openapi.yaml
var embeddedInvoiceSpec []byte
