package main

import "github.com/beatinaniwa/mf-cli/cmd"

func main() {
	cmd.EmbeddedSpecs = map[string][]byte{
		"accounting": embeddedAccountingSpec,
		"invoice":    embeddedInvoiceSpec,
	}
	// Backwards-compatible alias for any code path still reading the
	// accounting spec via the legacy single-variable name.
	cmd.EmbeddedSpec = embeddedAccountingSpec
	cmd.Execute()
}
