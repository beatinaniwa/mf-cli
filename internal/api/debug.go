package api

import (
	"io"
	"os"
)

// debugWriter returns the writer used for debug output.
func debugWriter() io.Writer {
	return os.Stderr
}
