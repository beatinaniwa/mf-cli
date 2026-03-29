package schema

import (
	"fmt"
	"regexp"
	"sort"
	"strings"

	"gopkg.in/yaml.v3"
)

var htmlTagRegex = regexp.MustCompile(`<[^>]*>`)

// Schema holds the parsed OpenAPI spec and provides methods to query it.
type Schema struct {
	spec map[string]any
}

// ResourceInfo describes a CLI resource and its available API operations.
type ResourceInfo struct {
	Resource   string          `json:"resource"`
	Operations []OperationInfo `json:"operations"`
}

// OperationInfo describes a single API operation.
type OperationInfo struct {
	Name          string          `json:"name"`
	Method        string          `json:"method"`
	Path          string          `json:"path"`
	Summary       string          `json:"summary,omitempty"`
	Description   string          `json:"description,omitempty"`
	Parameters    []ParameterInfo `json:"parameters,omitempty"`
	HasRequestBody bool           `json:"has_request_body,omitempty"`
	RequiredScope string          `json:"required_scope,omitempty"`
}

// ParameterInfo describes a single parameter of an API operation.
type ParameterInfo struct {
	Name     string `json:"name"`
	In       string `json:"in"`
	Required bool   `json:"required"`
	Type     string `json:"type"`
}

// resourcePathMap maps CLI resource names to their OpenAPI path prefixes.
var resourcePathMap = map[string][]string{
	"office":             {"/api/v3/offices"},
	"accounts":           {"/api/v3/accounts"},
	"journals":           {"/api/v3/journals", "/api/v3/journals/{id}"},
	"departments":        {"/api/v3/departments"},
	"taxes":              {"/api/v3/taxes"},
	"sub-accounts":       {"/api/v3/sub_accounts"},
	"connected-accounts": {"/api/v3/connected_accounts"},
	"trade-partners":     {"/api/v3/trade_partners"},
	"vouchers":           {"/api/v3/vouchers"},
	"transactions":       {"/api/v3/transactions"},
	"reports": {
		"/api/v3/reports/trial_balance_bs",
		"/api/v3/reports/trial_balance_pl",
		"/api/v3/reports/transition_bs",
		"/api/v3/reports/transition_pl",
	},
}

// New creates a Schema from raw YAML bytes of an OpenAPI spec.
func New(specData []byte) (*Schema, error) {
	var spec map[string]any
	if err := yaml.Unmarshal(specData, &spec); err != nil {
		return nil, fmt.Errorf("failed to parse OpenAPI spec: %w", err)
	}
	return &Schema{spec: spec}, nil
}

// ListResources returns a sorted list of available CLI resource names.
func (s *Schema) ListResources() []string {
	resources := make([]string, 0, len(resourcePathMap))
	for name := range resourcePathMap {
		resources = append(resources, name)
	}
	sort.Strings(resources)
	return resources
}

// Describe returns detailed information about all operations for a given CLI resource.
func (s *Schema) Describe(resource string) (*ResourceInfo, error) {
	paths, ok := resourcePathMap[strings.ToLower(resource)]
	if !ok {
		return nil, fmt.Errorf("unknown resource %q; available resources: %s",
			resource, strings.Join(s.ListResources(), ", "))
	}

	specPaths, ok := s.spec["paths"].(map[string]any)
	if !ok {
		return nil, fmt.Errorf("OpenAPI spec has no paths section")
	}

	info := &ResourceInfo{
		Resource: resource,
	}

	for _, apiPath := range paths {
		pathItem, ok := specPaths[apiPath].(map[string]any)
		if !ok {
			continue
		}
		for _, method := range []string{"get", "post", "put", "delete", "patch"} {
			opData, ok := pathItem[method].(map[string]any)
			if !ok {
				continue
			}
			op := OperationInfo{
				Name:   getString(opData, "operationId"),
				Method: strings.ToUpper(method),
				Path:   apiPath,
			}
			op.Summary = getString(opData, "summary")
			op.Description = cleanDescription(getString(opData, "description"))
			op.Parameters = extractParameters(opData)
			op.HasRequestBody = hasRequestBody(opData)
			op.RequiredScope = extractScope(opData)
			info.Operations = append(info.Operations, op)
		}
	}

	if len(info.Operations) == 0 {
		return nil, fmt.Errorf("no operations found for resource %q", resource)
	}

	return info, nil
}

// extractParameters extracts parameter information from an operation map.
func extractParameters(opData map[string]any) []ParameterInfo {
	rawParams, ok := opData["parameters"].([]any)
	if !ok {
		return nil
	}
	var params []ParameterInfo
	for _, raw := range rawParams {
		p, ok := raw.(map[string]any)
		if !ok {
			continue
		}
		param := ParameterInfo{
			Name:     getString(p, "name"),
			In:       getString(p, "in"),
			Required: getBool(p, "required"),
			Type:     extractParamType(p),
		}
		params = append(params, param)
	}
	return params
}

// extractParamType gets the type string from a parameter's schema.
func extractParamType(p map[string]any) string {
	schemaData, ok := p["schema"].(map[string]any)
	if !ok {
		return "string"
	}
	t := getString(schemaData, "type")
	if t == "" {
		return "string"
	}
	if t == "array" {
		items, ok := schemaData["items"].(map[string]any)
		if ok {
			itemType := getString(items, "type")
			if itemType != "" {
				return "array[" + itemType + "]"
			}
		}
		return "array"
	}
	format := getString(schemaData, "format")
	if format != "" {
		return t + "(" + format + ")"
	}
	return t
}

// hasRequestBody checks whether the operation has a request body.
func hasRequestBody(opData map[string]any) bool {
	_, ok := opData["requestBody"]
	return ok
}

// extractScope extracts the first required OAuth2 scope from an operation.
func extractScope(opData map[string]any) string {
	security, ok := opData["security"].([]any)
	if !ok {
		return ""
	}
	for _, sec := range security {
		secMap, ok := sec.(map[string]any)
		if !ok {
			continue
		}
		scopes, ok := secMap["OAuth2"].([]any)
		if !ok {
			continue
		}
		if len(scopes) > 0 {
			if s, ok := scopes[0].(string); ok {
				return s
			}
		}
	}
	return ""
}

// getString safely extracts a string value from a map.
func getString(m map[string]any, key string) string {
	v, ok := m[key].(string)
	if !ok {
		return ""
	}
	return v
}

// getBool safely extracts a bool value from a map.
func getBool(m map[string]any, key string) bool {
	v, ok := m[key].(bool)
	if !ok {
		return false
	}
	return v
}

func cleanDescription(desc string) string {
	result := htmlTagRegex.ReplaceAllString(desc, "")
	lines := strings.Split(result, "\n")
	var cleaned []string
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if trimmed != "" {
			cleaned = append(cleaned, trimmed)
		}
	}
	return strings.Join(cleaned, "\n")
}
