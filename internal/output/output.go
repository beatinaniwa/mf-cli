package output

import "os"

func Print(format string, data any, tableRenderer func()) {
	switch format {
	case "table":
		tableRenderer()
	default:
		PrintJSON(os.Stdout, data)
	}
}
