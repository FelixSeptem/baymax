// Package aci defines a provider-neutral, offline contract for the agent
// computer interface: bounded tool descriptions, one truncation protocol, and
// parameter fidelity diagnostics. It never executes tools or mutates inputs.
package aci

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math"
	"reflect"
	"sort"
	"strings"
	"unicode/utf8"
)

const Version = "tool_aci_contract.v1"

const (
	StrategyHead     = "head"
	StrategyTail     = "tail"
	StrategyHeadTail = "head_tail"
)

const (
	DefaultDescriptionMaxBytes = 4096
	DefaultTruncationMaxBytes  = 64 * 1024
	MinTruncationMaxBytes      = 64
	DefaultTruncationMarker    = "\n...[truncated]...\n"
)

const (
	ReasonSchemaDrift         = "aci_schema_drift"
	ReasonDescriptionOverflow = "aci_description_overflow"
	ReasonTruncationBounds    = "aci_truncation_bounds"
	ReasonSchemaInvalid       = "aci_schema_invalid"
)

const (
	IssueMissingRequired    = "missing_required"
	IssueUnexpectedArgument = "unexpected_argument"
	IssueTypeMismatch       = "type_mismatch"
	IssueEnumMismatch       = "enum_mismatch"
)

type ParameterDoc struct {
	Name        string `json:"name"`
	Type        string `json:"type"`
	Required    bool   `json:"required,omitempty"`
	Description string `json:"description,omitempty"`
}

type DescriptionInput struct {
	Version      string         `json:"version"`
	ToolName     string         `json:"tool_name"`
	Purpose      string         `json:"purpose"`
	UseWhen      []string       `json:"use_when,omitempty"`
	AvoidWhen    []string       `json:"avoid_when,omitempty"`
	Parameters   []ParameterDoc `json:"parameters,omitempty"`
	SideEffects  string         `json:"side_effects,omitempty"`
	FailureModes []string       `json:"failure_modes,omitempty"`
	OutputShape  string         `json:"output_shape,omitempty"`
	MaxBytes     int            `json:"max_bytes,omitempty"`
}

type Description struct {
	Version  string `json:"version"`
	ToolName string `json:"tool_name"`
	Text     string `json:"text"`
	Bytes    int    `json:"bytes"`
	Digest   string `json:"digest"`
}

// RenderToolDescription renders the fixed ACI description template. It sorts
// parameters by name and fails closed instead of silently truncating.
func RenderToolDescription(in DescriptionInput) (Description, error) {
	in.Version = strings.ToLower(strings.TrimSpace(in.Version))
	in.ToolName = strings.TrimSpace(in.ToolName)
	in.Purpose = strings.TrimSpace(in.Purpose)
	if in.Version == "" {
		in.Version = Version
	}
	if in.Version != Version || in.ToolName == "" || in.Purpose == "" {
		return Description{}, fmt.Errorf("%s", ReasonSchemaDrift)
	}
	if in.MaxBytes == 0 {
		in.MaxBytes = DefaultDescriptionMaxBytes
	}
	if in.MaxBytes < 0 {
		return Description{}, fmt.Errorf("%s", ReasonSchemaDrift)
	}
	parameters := append([]ParameterDoc(nil), in.Parameters...)
	seen := make(map[string]struct{}, len(parameters))
	for i := range parameters {
		parameters[i].Name = strings.TrimSpace(parameters[i].Name)
		parameters[i].Type = strings.TrimSpace(parameters[i].Type)
		parameters[i].Description = strings.TrimSpace(parameters[i].Description)
		if parameters[i].Name == "" || parameters[i].Type == "" {
			return Description{}, fmt.Errorf("%s", ReasonSchemaDrift)
		}
		if _, duplicate := seen[parameters[i].Name]; duplicate {
			return Description{}, fmt.Errorf("%s", ReasonSchemaDrift)
		}
		seen[parameters[i].Name] = struct{}{}
	}
	sort.Slice(parameters, func(i, j int) bool { return parameters[i].Name < parameters[j].Name })

	var builder strings.Builder
	builder.WriteString("# ")
	builder.WriteString(in.ToolName)
	builder.WriteString("\n\n## Purpose\n")
	builder.WriteString(in.Purpose)
	writeList(&builder, "## Use when", in.UseWhen)
	writeList(&builder, "## Avoid when", in.AvoidWhen)
	builder.WriteString("\n\n## Parameters\n")
	if len(parameters) == 0 {
		builder.WriteString("None.")
	} else {
		for i, parameter := range parameters {
			if i > 0 {
				builder.WriteString("\n")
			}
			builder.WriteString("- `")
			builder.WriteString(parameter.Name)
			builder.WriteString("` (")
			builder.WriteString(parameter.Type)
			if parameter.Required {
				builder.WriteString(", required")
			}
			builder.WriteString(")")
			if parameter.Description != "" {
				builder.WriteString(": ")
				builder.WriteString(parameter.Description)
			}
		}
	}
	writeText(&builder, "## Side effects", in.SideEffects)
	writeList(&builder, "## Failure modes", in.FailureModes)
	writeText(&builder, "## Output", in.OutputShape)

	text := builder.String()
	if len(text) > in.MaxBytes {
		return Description{}, fmt.Errorf("%s", ReasonDescriptionOverflow)
	}
	return Description{
		Version:  Version,
		ToolName: in.ToolName,
		Text:     text,
		Bytes:    len(text),
		Digest:   sha256Hex([]byte(text)),
	}, nil
}

func writeList(builder *strings.Builder, heading string, values []string) {
	builder.WriteString("\n\n")
	builder.WriteString(heading)
	builder.WriteString("\n")
	wrote := false
	for _, value := range values {
		value = strings.TrimSpace(value)
		if value == "" {
			continue
		}
		if wrote {
			builder.WriteString("\n")
		}
		builder.WriteString("- ")
		builder.WriteString(value)
		wrote = true
	}
	if !wrote {
		builder.WriteString("None.")
	}
}

func writeText(builder *strings.Builder, heading, value string) {
	builder.WriteString("\n\n")
	builder.WriteString(heading)
	builder.WriteString("\n")
	value = strings.TrimSpace(value)
	if value == "" {
		builder.WriteString("None.")
		return
	}
	builder.WriteString(value)
}

type TruncationInput struct {
	Version           string `json:"version"`
	Content           string `json:"content"`
	MaxBytes          int    `json:"max_bytes,omitempty"`
	Strategy          string `json:"strategy,omitempty"`
	Marker            string `json:"marker,omitempty"`
	EvidenceReference string `json:"evidence_reference,omitempty"`
}

type TruncationResult struct {
	Version           string `json:"version"`
	Content           string `json:"content"`
	Truncated         bool   `json:"truncated"`
	OriginalBytes     int    `json:"original_bytes"`
	ReturnedBytes     int    `json:"returned_bytes"`
	Strategy          string `json:"strategy"`
	Marker            string `json:"marker,omitempty"`
	FullDigest        string `json:"full_digest"`
	EvidenceReference string `json:"evidence_reference,omitempty"`
	ReferencePresent  bool   `json:"reference_present"`
}

// EnforceTruncation applies one bounded truncation protocol. The returned
// digest always covers the full original content so hosts can verify evidence.
func EnforceTruncation(in TruncationInput) (TruncationResult, error) {
	in.Version = strings.ToLower(strings.TrimSpace(in.Version))
	in.Strategy = strings.ToLower(strings.TrimSpace(in.Strategy))
	in.EvidenceReference = strings.TrimSpace(in.EvidenceReference)
	if in.Version == "" {
		in.Version = Version
	}
	if in.MaxBytes == 0 {
		in.MaxBytes = DefaultTruncationMaxBytes
	}
	if in.Strategy == "" {
		in.Strategy = StrategyHeadTail
	}
	if in.Version != Version || (in.Strategy != StrategyHead && in.Strategy != StrategyTail && in.Strategy != StrategyHeadTail) {
		return TruncationResult{}, fmt.Errorf("%s", ReasonSchemaDrift)
	}
	marker := in.Marker
	if marker == "" {
		marker = DefaultTruncationMarker
	}
	if in.MaxBytes < MinTruncationMaxBytes || in.MaxBytes <= len(marker)+1 {
		return TruncationResult{}, fmt.Errorf("%s", ReasonTruncationBounds)
	}
	result := TruncationResult{
		Version:           Version,
		Strategy:          in.Strategy,
		OriginalBytes:     len(in.Content),
		FullDigest:        sha256Hex([]byte(in.Content)),
		EvidenceReference: in.EvidenceReference,
		ReferencePresent:  in.EvidenceReference != "",
	}
	if len(in.Content) <= in.MaxBytes {
		result.Content = in.Content
		result.ReturnedBytes = len(in.Content)
		return result, nil
	}
	available := in.MaxBytes - len(marker)
	result.Truncated = true
	result.Marker = marker
	switch in.Strategy {
	case StrategyHead:
		result.Content = runePrefix(in.Content, available) + marker
	case StrategyTail:
		result.Content = marker + runeSuffix(in.Content, available)
	default:
		headBytes := available / 2
		tailBytes := available - headBytes
		result.Content = runePrefix(in.Content, headBytes) + marker + runeSuffix(in.Content, tailBytes)
	}
	result.ReturnedBytes = len(result.Content)
	return result, nil
}

func runePrefix(value string, maxBytes int) string {
	if maxBytes <= 0 {
		return ""
	}
	if len(value) <= maxBytes {
		return value
	}
	cut := maxBytes
	for cut > 0 && !utf8.RuneStart(value[cut]) {
		cut--
	}
	return value[:cut]
}

func runeSuffix(value string, maxBytes int) string {
	if maxBytes <= 0 {
		return ""
	}
	if len(value) <= maxBytes {
		return value
	}
	start := len(value) - maxBytes
	for start < len(value) && !utf8.RuneStart(value[start]) {
		start++
	}
	return value[start:]
}

type ParameterFidelityInput struct {
	Version string         `json:"version"`
	Schema  map[string]any `json:"schema"`
	Args    map[string]any `json:"args,omitempty"`
}

type ParameterIssue struct {
	Code    string `json:"code"`
	Path    string `json:"path"`
	Message string `json:"message"`
}

type ParameterFidelityResult struct {
	Version      string           `json:"version"`
	OK           bool             `json:"ok"`
	Issues       []ParameterIssue `json:"issues,omitempty"`
	SchemaDigest string           `json:"schema_digest"`
	ArgsDigest   string           `json:"args_digest"`
}

// CheckParameterFidelity inspects schema/args agreement without mutating either
// map. It reports issues instead of silently dropping or coercing arguments.
func CheckParameterFidelity(in ParameterFidelityInput) (ParameterFidelityResult, error) {
	in.Version = strings.ToLower(strings.TrimSpace(in.Version))
	if in.Version == "" {
		in.Version = Version
	}
	if in.Version != Version {
		return ParameterFidelityResult{}, fmt.Errorf("%s", ReasonSchemaDrift)
	}
	properties, required, strict, err := parseObjectSchema(in.Schema)
	if err != nil {
		return ParameterFidelityResult{}, err
	}
	args := in.Args
	if args == nil {
		args = map[string]any{}
	}
	issues := make([]ParameterIssue, 0)
	for _, name := range required {
		if _, ok := args[name]; !ok {
			issues = append(issues, ParameterIssue{Code: IssueMissingRequired, Path: name, Message: "required argument is missing"})
		}
	}
	for name, value := range args {
		declaration, declared := properties[name]
		if !declared {
			if strict {
				issues = append(issues, ParameterIssue{Code: IssueUnexpectedArgument, Path: name, Message: "argument is not declared by the schema"})
			}
			continue
		}
		expected, _ := declaration["type"].(string)
		if expected != "" && !matchesType(expected, value) {
			issues = append(issues, ParameterIssue{Code: IssueTypeMismatch, Path: name, Message: fmt.Sprintf("expected %s", expected)})
		}
		if allowed, ok := declaration["enum"].([]any); ok && len(allowed) > 0 && !enumContains(allowed, value) {
			issues = append(issues, ParameterIssue{Code: IssueEnumMismatch, Path: name, Message: "value is not in enum"})
		}
	}
	sort.Slice(issues, func(i, j int) bool {
		if issues[i].Path == issues[j].Path {
			return issues[i].Code < issues[j].Code
		}
		return issues[i].Path < issues[j].Path
	})
	schemaDigest, err := jsonDigest(in.Schema)
	if err != nil {
		return ParameterFidelityResult{}, fmt.Errorf("%s", ReasonSchemaInvalid)
	}
	argsDigest, err := jsonDigest(args)
	if err != nil {
		return ParameterFidelityResult{}, fmt.Errorf("%s", ReasonSchemaInvalid)
	}
	return ParameterFidelityResult{
		Version:      Version,
		OK:           len(issues) == 0,
		Issues:       issues,
		SchemaDigest: schemaDigest,
		ArgsDigest:   argsDigest,
	}, nil
}

func parseObjectSchema(schema map[string]any) (map[string]map[string]any, []string, bool, error) {
	if len(schema) == 0 {
		return nil, nil, false, fmt.Errorf("%s", ReasonSchemaInvalid)
	}
	if declared, ok := schema["type"]; ok {
		value, ok := declared.(string)
		if !ok || value != "object" {
			return nil, nil, false, fmt.Errorf("%s", ReasonSchemaInvalid)
		}
	}
	properties := make(map[string]map[string]any)
	if declared, ok := schema["properties"]; ok {
		raw, ok := declared.(map[string]any)
		if !ok {
			return nil, nil, false, fmt.Errorf("%s", ReasonSchemaInvalid)
		}
		for name, value := range raw {
			declaration, ok := value.(map[string]any)
			if !ok {
				return nil, nil, false, fmt.Errorf("%s", ReasonSchemaInvalid)
			}
			properties[name] = declaration
		}
	}
	required := make([]string, 0)
	switch declared := schema["required"].(type) {
	case nil:
	case []any:
		for _, value := range declared {
			name, ok := value.(string)
			if !ok || strings.TrimSpace(name) == "" {
				return nil, nil, false, fmt.Errorf("%s", ReasonSchemaInvalid)
			}
			required = append(required, name)
		}
	case []string:
		required = append(required, declared...)
	default:
		return nil, nil, false, fmt.Errorf("%s", ReasonSchemaInvalid)
	}
	sort.Strings(required)
	strict := false
	if declared, ok := schema["additionalProperties"]; ok {
		value, ok := declared.(bool)
		if !ok {
			return nil, nil, false, fmt.Errorf("%s", ReasonSchemaInvalid)
		}
		strict = !value
	}
	return properties, required, strict, nil
}

func matchesType(expected string, value any) bool {
	switch expected {
	case "string":
		_, ok := value.(string)
		return ok
	case "boolean":
		_, ok := value.(bool)
		return ok
	case "integer":
		return isInteger(value)
	case "number":
		return isNumber(value)
	case "object":
		_, ok := value.(map[string]any)
		return ok
	case "array":
		_, ok := value.([]any)
		return ok
	case "null":
		return value == nil
	default:
		return true
	}
}

func isInteger(value any) bool {
	switch typed := value.(type) {
	case int, int8, int16, int32, int64, uint, uint8, uint16, uint32, uint64:
		return true
	case float32:
		return !math.IsNaN(float64(typed)) && !math.IsInf(float64(typed), 0) && typed == float32(math.Trunc(float64(typed)))
	case float64:
		return !math.IsNaN(typed) && !math.IsInf(typed, 0) && typed == math.Trunc(typed)
	default:
		return false
	}
}

func isNumber(value any) bool {
	switch value.(type) {
	case int, int8, int16, int32, int64, uint, uint8, uint16, uint32, uint64, float32, float64:
		return true
	default:
		return false
	}
}

func enumContains(allowed []any, value any) bool {
	for _, candidate := range allowed {
		if reflect.DeepEqual(candidate, value) {
			return true
		}
	}
	return false
}

func jsonDigest(value any) (string, error) {
	blob, err := json.Marshal(value)
	if err != nil {
		return "", err
	}
	return sha256Hex(blob), nil
}

func sha256Hex(blob []byte) string {
	sum := sha256.Sum256(blob)
	return hex.EncodeToString(sum[:])
}
