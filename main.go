package main

import "github.com/beatinaniwa/mf-cli/cmd"

func main() {
	cmd.EmbeddedSpec = embeddedSpec
	cmd.Execute()
}
