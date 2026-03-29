package formatter

import (
	"encoding/json"
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/beatinaniwa/mf-cli/internal/model"
)

// FormatPL parses a trial balance P/L JSON response and returns headers and
// rows suitable for table output. Nested rows are indented with two spaces
// per depth level. nil values render as "-".
func FormatPL(data []byte) ([]string, [][]string, error) {
	var resp model.TBResponse
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, nil, fmt.Errorf("parsing PL response: %w", err)
	}

	headers := make([]string, 0, len(resp.Columns)+1)
	headers = append(headers, "NAME")
	for _, col := range resp.Columns {
		headers = append(headers, strings.ToUpper(col))
	}

	var rows [][]string
	flattenRows(resp.Rows, 0, &rows)

	return headers, rows, nil
}

func flattenRows(tbRows []model.TBRow, depth int, out *[][]string) {
	indent := strings.Repeat("  ", depth)
	for _, r := range tbRows {
		row := make([]string, 0, len(r.Values)+1)
		row = append(row, indent+r.Name)
		for _, v := range r.Values {
			row = append(row, formatValue(v))
		}
		*out = append(*out, row)
		flattenRows(r.Rows, depth+1, out)
	}
}

func formatValue(v *float64) string {
	if v == nil {
		return "-"
	}
	f := *v
	if f == math.Trunc(f) {
		return fmt.Sprintf("%.0f", f)
	}
	return strconv.FormatFloat(f, 'f', -1, 64)
}
