package api

import (
	"encoding/json"
	"fmt"
	"strings"
)

// FilterFields filters JSON data to include only the specified dotted field paths.
// The fields parameter is a comma-separated list of dotted paths like "accounts.id,accounts.name".
// For array fields, the filter is applied to each element.
// If a field path doesn't exist, it is silently skipped.
func FilterFields(data []byte, fields string) ([]byte, error) {
	if fields == "" {
		return data, nil
	}

	var parsed any
	if err := json.Unmarshal(data, &parsed); err != nil {
		return nil, fmt.Errorf("parsing JSON for field filtering: %w", err)
	}

	paths := splitFields(fields)
	result := filterValue(parsed, paths)

	out, err := json.Marshal(result)
	if err != nil {
		return nil, fmt.Errorf("marshaling filtered JSON: %w", err)
	}
	return out, nil
}

// splitFields splits a comma-separated field string into path slices.
func splitFields(fields string) [][]string {
	parts := strings.Split(fields, ",")
	var paths [][]string
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		paths = append(paths, strings.Split(p, "."))
	}
	return paths
}

// filterValue applies field paths to a parsed JSON value.
func filterValue(v any, paths [][]string) any {
	if len(paths) == 0 {
		return v
	}

	switch val := v.(type) {
	case map[string]any:
		return filterObject(val, paths)
	case []any:
		return filterArray(val, paths)
	default:
		// Scalar value but paths still have segments — path doesn't exist, skip.
		return nil
	}
}

// filterObject filters a JSON object to include only fields matching the given paths.
func filterObject(obj map[string]any, paths [][]string) map[string]any {
	result := make(map[string]any)

	// Group paths by their first segment.
	grouped := make(map[string][][]string)
	for _, path := range paths {
		if len(path) == 0 {
			continue
		}
		key := path[0]
		rest := path[1:]
		grouped[key] = append(grouped[key], rest)
	}

	for key, subPaths := range grouped {
		val, ok := obj[key]
		if !ok {
			continue
		}

		// Check if any subpath is empty (meaning we want the whole value at this key).
		hasTerminal := false
		var nonTerminal [][]string
		for _, sp := range subPaths {
			if len(sp) == 0 {
				hasTerminal = true
			} else {
				nonTerminal = append(nonTerminal, sp)
			}
		}

		if hasTerminal && len(nonTerminal) == 0 {
			// Just include the whole value.
			result[key] = val
		} else if len(nonTerminal) > 0 {
			filtered := filterValue(val, nonTerminal)
			if filtered != nil {
				result[key] = filtered
			}
		} else {
			result[key] = val
		}
	}

	return result
}

// filterArray applies field filtering to each element in an array.
func filterArray(arr []any, paths [][]string) []any {
	result := make([]any, len(arr))
	for i, item := range arr {
		result[i] = filterValue(item, paths)
	}
	return result
}
