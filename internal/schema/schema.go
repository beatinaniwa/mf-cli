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
//
// A Schema instance is bound to one of the supported APIs (accounting or
// invoice) via its pathMap, so the same parser can describe both APIs
// without state leaking between them. Use NewAccounting or NewInvoice to
// pick the API; New is preserved as an alias for the accounting variant.
type Schema struct {
	spec    map[string]any
	pathMap map[string][]string
}

// ResourceInfo describes a CLI resource and its available API operations.
type ResourceInfo struct {
	Resource   string          `json:"resource"`
	Operations []OperationInfo `json:"operations"`
}

// OperationInfo describes a single API operation.
type OperationInfo struct {
	Name                 string          `json:"name"`
	Method               string          `json:"method"`
	Path                 string          `json:"path"`
	Summary              string          `json:"summary,omitempty"`
	Description          string          `json:"description,omitempty"`
	Parameters           []ParameterInfo `json:"parameters,omitempty"`
	HasRequestBody       bool            `json:"has_request_body,omitempty"`
	RequestBodySchemaRef string          `json:"request_body_schema_ref,omitempty"`
	RequiredScope        string          `json:"required_scope,omitempty"`
}

// ParameterInfo describes a single parameter of an API operation.
type ParameterInfo struct {
	Name     string `json:"name"`
	In       string `json:"in"`
	Required bool   `json:"required"`
	Type     string `json:"type"`
}

// accountingResourcePathMap maps CLI resource names to their OpenAPI path
// keys for the MoneyForward Accounting API. Paths include the "/api/v3"
// prefix because that is how the accounting OpenAPI spec writes them.
var accountingResourcePathMap = map[string][]string{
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

// invoiceResourcePathMap maps CLI resource names to OpenAPI path keys for
// the MoneyForward Invoice API.
//
// The invoice OpenAPI spec declares `servers.url: /api/v3` and its path
// keys do NOT include the "/api/v3" prefix (e.g. `/billings`). The CLI
// HTTP layer adds the prefix back when building actual requests; here
// we keep the path map aligned with the spec.
var invoiceResourcePathMap = map[string][]string{
	"invoices": {
		"/billings",
		"/billings/{billing_id}",
		"/invoice_template_billings",
	},
	"invoice-partners": {
		"/partners",
		"/partners/{partner_id}",
	},
	"invoice-departments": {
		"/partners/{partner_id}/departments",
		"/partners/{partner_id}/departments/{department_id}",
	},
	"invoice-items": {
		"/items",
		"/items/{item_id}",
	},
}

// New parses an OpenAPI spec and returns a Schema bound to the
// accounting path map. It is preserved for backwards compatibility;
// new callers should prefer NewAccounting or NewInvoice for clarity.
func New(specData []byte) (*Schema, error) {
	return NewAccounting(specData)
}

// NewAccounting parses the accounting OpenAPI spec.
func NewAccounting(specData []byte) (*Schema, error) {
	return newSchema(specData, accountingResourcePathMap)
}

// NewInvoice parses the invoice OpenAPI spec.
func NewInvoice(specData []byte) (*Schema, error) {
	return newSchema(specData, invoiceResourcePathMap)
}

func newSchema(specData []byte, pathMap map[string][]string) (*Schema, error) {
	var spec map[string]any
	if err := yaml.Unmarshal(specData, &spec); err != nil {
		return nil, fmt.Errorf("failed to parse OpenAPI spec: %w", err)
	}
	return &Schema{spec: spec, pathMap: pathMap}, nil
}

// ListResources returns a sorted list of available CLI resource names
// for the API this Schema was constructed for.
func (s *Schema) ListResources() []string {
	resources := make([]string, 0, len(s.pathMap))
	for name := range s.pathMap {
		resources = append(resources, name)
	}
	sort.Strings(resources)
	return resources
}

// Describe returns detailed information about all operations for a given CLI resource.
func (s *Schema) Describe(resource string) (*ResourceInfo, error) {
	paths, ok := s.pathMap[strings.ToLower(resource)]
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
		// Path-item level parameters apply to every operation under
		// this path and may be overridden by operation-level parameters
		// with the same (name, in) tuple. The invoice spec relies on
		// this for nested resources like
		// /partners/{partner_id}/departments/{department_id}.
		pathLevelParams := extractParameters(pathItem)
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
			op.Parameters = mergeParameters(pathLevelParams, extractParameters(opData))
			op.HasRequestBody = hasRequestBody(opData)
			op.RequestBodySchemaRef = extractRequestBodySchemaRef(opData, s.spec)
			op.RequiredScope = extractScope(opData, s.spec, op.Method)
			info.Operations = append(info.Operations, op)
		}
	}

	if len(info.Operations) == 0 {
		return nil, fmt.Errorf("no operations found for resource %q", resource)
	}

	return info, nil
}

// extractParameters extracts parameter information from a map that has a
// "parameters" array (either an operation map or a path-item map).
func extractParameters(node map[string]any) []ParameterInfo {
	rawParams, ok := node["parameters"].([]any)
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
		if param.Name == "" {
			continue
		}
		params = append(params, param)
	}
	return params
}

// mergeParameters returns a parameter list where path-item level entries
// are present unless the operation overrides them via the same
// (name, in) tuple. Operation-level entries are preserved as-is.
func mergeParameters(pathLevel, opLevel []ParameterInfo) []ParameterInfo {
	if len(pathLevel) == 0 {
		return opLevel
	}
	type key struct{ name, in string }
	occupied := make(map[key]struct{}, len(opLevel))
	for _, p := range opLevel {
		occupied[key{p.Name, p.In}] = struct{}{}
	}
	merged := make([]ParameterInfo, 0, len(pathLevel)+len(opLevel))
	for _, p := range pathLevel {
		if _, ok := occupied[key{p.Name, p.In}]; ok {
			continue
		}
		merged = append(merged, p)
	}
	merged = append(merged, opLevel...)
	return merged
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

// extractRequestBodySchemaRef returns a human-readable reference for the
// request body schema, when one is declared. It performs only one level
// of $ref resolution:
//
//  1. If `requestBody.$ref` points at `#/components/requestBodies/X`,
//     dereference it once.
//  2. Then read `content."application/json".schema.$ref` (or `.type`
//     when no $ref) from that node.
//
// Returns the bare component name (e.g. "BillingNewTemplateCreateRequest")
// for refs, or the schema type string when the body schema is inline.
// Empty string means no request body or no JSON content was found.
func extractRequestBodySchemaRef(opData, spec map[string]any) string {
	rawBody, ok := opData["requestBody"]
	if !ok {
		return ""
	}
	bodyMap, ok := rawBody.(map[string]any)
	if !ok {
		return ""
	}

	// Resolve a top-level requestBody $ref one level. When the
	// requestBody is referenced by name, prefer the component name
	// itself for describe output unless the inner content explicitly
	// points at a schema $ref (in which case that more specific name
	// is more useful). This keeps the canonical body identifier
	// (e.g. "BillingNewTemplateCreateRequest") visible even when the
	// schema is inline as `type: object`.
	if ref, ok := bodyMap["$ref"].(string); ok && ref != "" {
		resolved, name := resolveRef(spec, ref, "requestBodies")
		if resolved != nil {
			if schemaRef := innerSchemaRefName(resolved); schemaRef != "" {
				return schemaRef
			}
		}
		if name != "" {
			return name
		}
		return ""
	}

	if name := schemaRefFromContent(bodyMap); name != "" {
		return name
	}
	return ""
}

// schemaRefFromContent reads body.content."application/json".schema and
// returns either a component name (for $ref) or the inline type name.
// Used when no enclosing requestBody component name is available.
func schemaRefFromContent(bodyNode map[string]any) string {
	if name := innerSchemaRefName(bodyNode); name != "" {
		return name
	}
	if t := schemaTypeFromContent(bodyNode); t != "" {
		return t
	}
	return ""
}

// innerSchemaRefName returns only the $ref-resolved schema name,
// ignoring inline type declarations.
func innerSchemaRefName(bodyNode map[string]any) string {
	content, ok := bodyNode["content"].(map[string]any)
	if !ok {
		return ""
	}
	jsonNode, ok := content["application/json"].(map[string]any)
	if !ok {
		return ""
	}
	schemaNode, ok := jsonNode["schema"].(map[string]any)
	if !ok {
		return ""
	}
	ref, ok := schemaNode["$ref"].(string)
	if !ok || ref == "" {
		return ""
	}
	_, name := resolveRef(nil, ref, "schemas")
	if name != "" {
		return name
	}
	return ref
}

func schemaTypeFromContent(bodyNode map[string]any) string {
	content, ok := bodyNode["content"].(map[string]any)
	if !ok {
		return ""
	}
	jsonNode, ok := content["application/json"].(map[string]any)
	if !ok {
		return ""
	}
	schemaNode, ok := jsonNode["schema"].(map[string]any)
	if !ok {
		return ""
	}
	return getString(schemaNode, "type")
}

// resolveRef looks up a "#/components/<section>/<name>" reference. If
// spec is non-nil the referenced node is returned; the bare component
// name is returned regardless. Returns (nil, "") if the ref does not
// match the expected shape.
func resolveRef(spec map[string]any, ref, expectedSection string) (map[string]any, string) {
	const prefix = "#/components/"
	if !strings.HasPrefix(ref, prefix) {
		return nil, ""
	}
	rest := strings.TrimPrefix(ref, prefix)
	parts := strings.SplitN(rest, "/", 2)
	if len(parts) != 2 {
		return nil, ""
	}
	if parts[0] != expectedSection {
		// Caller asked for a different section; still return the name.
		return nil, parts[1]
	}
	if spec == nil {
		return nil, parts[1]
	}
	components, ok := spec["components"].(map[string]any)
	if !ok {
		return nil, parts[1]
	}
	section, ok := components[parts[0]].(map[string]any)
	if !ok {
		return nil, parts[1]
	}
	node, ok := section[parts[1]].(map[string]any)
	if !ok {
		return nil, parts[1]
	}
	return node, parts[1]
}

// extractScope extracts the required OAuth2 scope for an operation.
// If the operation declares no `security` of its own, we fall back to
// the spec's top-level `security` array (common for the invoice spec
// where read endpoints inherit the document-level security).
//
// When a security entry lists multiple scopes (the invoice global
// security, for example, lists both `mfc/invoice/data.write` and
// `mfc/invoice/data.read`), we pick the one that best matches the
// HTTP method: read-suffixed scopes for GET, write-suffixed scopes
// for everything else. Falling back to the first scope when no
// suffix matches keeps the accounting describe output unchanged.
//
// Both specs use the same `array-of-objects` shape (key is "OAuth2"
// for accounting, "AccessToken" for invoice); we iterate every key
// without hard-coding the list.
func extractScope(opData, spec map[string]any, method string) string {
	if scope := scopeFromSecurityList(opData["security"], method); scope != "" {
		return scope
	}
	if _, hasOwn := opData["security"]; hasOwn {
		// Operation explicitly declares an empty security list, which
		// per OpenAPI means "no auth required". Don't fall back.
		return ""
	}
	if spec != nil {
		return scopeFromSecurityList(spec["security"], method)
	}
	return ""
}

func scopeFromSecurityList(raw any, method string) string {
	security, ok := raw.([]any)
	if !ok {
		return ""
	}
	for _, sec := range security {
		secMap, ok := sec.(map[string]any)
		if !ok {
			continue
		}
		for _, scopesAny := range secMap {
			scopes, ok := scopesAny.([]any)
			if !ok {
				continue
			}
			if scope := pickScopeForMethod(scopes, method); scope != "" {
				return scope
			}
		}
	}
	return ""
}

// pickScopeForMethod returns the scope from scopes that best matches
// the HTTP method. GET prefers a `.read` scope; mutating methods
// prefer `.write`. If no suffix matches, returns the first string
// scope (preserves prior behavior for specs with single-scope lists).
func pickScopeForMethod(scopes []any, method string) string {
	var first string
	preferReadFirst := strings.EqualFold(method, "GET")
	for _, raw := range scopes {
		s, ok := raw.(string)
		if !ok {
			continue
		}
		if first == "" {
			first = s
		}
		if preferReadFirst && strings.HasSuffix(s, ".read") {
			return s
		}
		if !preferReadFirst && strings.HasSuffix(s, ".write") {
			return s
		}
	}
	return first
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
