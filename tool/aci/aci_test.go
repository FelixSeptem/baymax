package aci

import (
	"reflect"
	"strings"
	"testing"
	"unicode/utf8"
)

func TestRenderToolDescriptionOrderAndDigest(t *testing.T) {
	description, err := RenderToolDescription(DescriptionInput{
		ToolName:  "local.search",
		Purpose:   "Search indexed documents.",
		UseWhen:   []string{"the user asks for a document"},
		AvoidWhen: []string{"the corpus is unavailable"},
		Parameters: []ParameterDoc{
			{Name: "query", Type: "string", Required: true, Description: "search text"},
			{Name: "limit", Type: "integer", Description: "max results"},
		},
		SideEffects:  "Read-only.",
		FailureModes: []string{"index unavailable"},
		OutputShape:  "List of document references.",
	})
	if err != nil {
		t.Fatal(err)
	}
	if description.Bytes != len(description.Text) || len(description.Digest) != 64 || description.Version != Version {
		t.Fatalf("unexpected description metadata: %#v", description)
	}
	for _, section := range []string{"## Purpose", "## Use when", "## Avoid when", "## Parameters", "## Side effects", "## Failure modes", "## Output"} {
		if !strings.Contains(description.Text, section) {
			t.Fatalf("missing section %s in %q", section, description.Text)
		}
	}
	if strings.Index(description.Text, "`limit`") > strings.Index(description.Text, "`query`") {
		t.Fatalf("parameters are not sorted: %q", description.Text)
	}
	second, err := RenderToolDescription(DescriptionInput{
		ToolName:  "local.search",
		Purpose:   "Search indexed documents.",
		UseWhen:   []string{"the user asks for a document"},
		AvoidWhen: []string{"the corpus is unavailable"},
		Parameters: []ParameterDoc{
			{Name: "query", Type: "string", Required: true, Description: "search text"},
			{Name: "limit", Type: "integer", Description: "max results"},
		},
		SideEffects:  "Read-only.",
		FailureModes: []string{"index unavailable"},
		OutputShape:  "List of document references.",
	})
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(description, second) {
		t.Fatalf("non-deterministic description: %#v %#v", description, second)
	}
}

func TestRenderToolDescriptionRejectsBadInput(t *testing.T) {
	cases := []struct {
		name string
		in   DescriptionInput
		want string
	}{
		{"purpose", DescriptionInput{ToolName: "t"}, ReasonSchemaDrift},
		{"version", DescriptionInput{Version: "tool_aci_contract.v2", ToolName: "t", Purpose: "p"}, ReasonSchemaDrift},
		{"duplicate parameter", DescriptionInput{ToolName: "t", Purpose: "p", Parameters: []ParameterDoc{
			{Name: "a", Type: "string"}, {Name: "a", Type: "string"},
		}}, ReasonSchemaDrift},
		{"missing type", DescriptionInput{ToolName: "t", Purpose: "p", Parameters: []ParameterDoc{{Name: "a"}}}, ReasonSchemaDrift},
		{"overflow", DescriptionInput{ToolName: "t", Purpose: "p", MaxBytes: 8}, ReasonDescriptionOverflow},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := RenderToolDescription(tc.in); err == nil || err.Error() != tc.want {
				t.Fatalf("expected %s, got %v", tc.want, err)
			}
		})
	}
}

func TestEnforceTruncationStrategies(t *testing.T) {
	content := strings.Repeat("a", 100)
	for _, tc := range []struct {
		strategy string
		want     string
	}{
		{StrategyHead, strings.Repeat("a", 61) + "..."},
		{StrategyTail, "..." + strings.Repeat("a", 61)},
		{StrategyHeadTail, strings.Repeat("a", 30) + "..." + strings.Repeat("a", 31)},
	} {
		result, err := EnforceTruncation(TruncationInput{Content: content, MaxBytes: 64, Strategy: tc.strategy, Marker: "..."})
		if err != nil {
			t.Fatal(err)
		}
		if !result.Truncated || result.Content != tc.want || result.ReturnedBytes != 64 {
			t.Fatalf("%s: unexpected content %q", tc.strategy, result.Content)
		}
		if result.OriginalBytes != len(content) || result.FullDigest != sha256Hex([]byte(content)) {
			t.Fatalf("%s: unexpected evidence: %#v", tc.strategy, result)
		}
		if result.ReferencePresent {
			t.Fatalf("%s: unexpected reference", tc.strategy)
		}
	}
}

func TestEnforceTruncationBoundariesAndReference(t *testing.T) {
	content := strings.Repeat("你", 100)
	for _, strategy := range []string{StrategyHead, StrategyTail, StrategyHeadTail} {
		result, err := EnforceTruncation(TruncationInput{
			Content: content, MaxBytes: 64, Strategy: strategy, Marker: "...",
			EvidenceReference: "artifact://tool-output",
		})
		if err != nil {
			t.Fatal(err)
		}
		if !utf8.ValidString(result.Content) || result.ReturnedBytes > 64 {
			t.Fatalf("%s: invalid utf8 or overflow: %q", strategy, result.Content)
		}
		if !result.ReferencePresent || result.EvidenceReference != "artifact://tool-output" {
			t.Fatalf("%s: missing reference", strategy)
		}
	}
	small, err := EnforceTruncation(TruncationInput{Content: "ok"})
	if err != nil {
		t.Fatal(err)
	}
	if small.Truncated || small.Content != "ok" || small.FullDigest != sha256Hex([]byte("ok")) {
		t.Fatalf("unexpected small result: %#v", small)
	}
	cases := []struct {
		name string
		in   TruncationInput
		want string
	}{
		{"version", TruncationInput{Version: "v2", Content: "x"}, ReasonSchemaDrift},
		{"strategy", TruncationInput{Content: "x", Strategy: "middle"}, ReasonSchemaDrift},
		{"small max", TruncationInput{Content: "x", MaxBytes: 10}, ReasonTruncationBounds},
		{"marker", TruncationInput{Content: "x", MaxBytes: 64, Marker: strings.Repeat("m", 64)}, ReasonTruncationBounds},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := EnforceTruncation(tc.in); err == nil || err.Error() != tc.want {
				t.Fatalf("expected %s, got %v", tc.want, err)
			}
		})
	}
}

func TestCheckParameterFidelity(t *testing.T) {
	schema := map[string]any{
		"type": "object",
		"properties": map[string]any{
			"query":  map[string]any{"type": "string"},
			"limit":  map[string]any{"type": "integer"},
			"status": map[string]any{"type": "string", "enum": []any{"ok", "fail"}},
		},
		"required":             []any{"query"},
		"additionalProperties": false,
	}
	args := map[string]any{"query": "x", "limit": 2.0, "status": "ok"}
	original := map[string]any{"query": "x", "limit": 2.0, "status": "ok"}
	result, err := CheckParameterFidelity(ParameterFidelityInput{Schema: schema, Args: args})
	if err != nil {
		t.Fatal(err)
	}
	if !result.OK || len(result.Issues) != 0 || len(result.SchemaDigest) != 64 || len(result.ArgsDigest) != 64 {
		t.Fatalf("unexpected valid result: %#v", result)
	}
	if !reflect.DeepEqual(args, original) || !reflect.DeepEqual(schema["properties"].(map[string]any)["query"], map[string]any{"type": "string"}) {
		t.Fatal("inputs were mutated")
	}

	missing, err := CheckParameterFidelity(ParameterFidelityInput{Schema: schema, Args: map[string]any{"limit": 2}})
	if err != nil {
		t.Fatal(err)
	}
	if missing.OK || !hasIssue(missing, IssueMissingRequired, "query") {
		t.Fatalf("expected missing required: %#v", missing)
	}
	unexpected, err := CheckParameterFidelity(ParameterFidelityInput{Schema: schema, Args: map[string]any{"query": "x", "extra": true}})
	if err != nil {
		t.Fatal(err)
	}
	if unexpected.OK || !hasIssue(unexpected, IssueUnexpectedArgument, "extra") {
		t.Fatalf("expected unexpected argument: %#v", unexpected)
	}
	typeMismatch, err := CheckParameterFidelity(ParameterFidelityInput{Schema: schema, Args: map[string]any{"query": "x", "limit": "2"}})
	if err != nil {
		t.Fatal(err)
	}
	if typeMismatch.OK || !hasIssue(typeMismatch, IssueTypeMismatch, "limit") {
		t.Fatalf("expected type mismatch: %#v", typeMismatch)
	}
	enumMismatch, err := CheckParameterFidelity(ParameterFidelityInput{Schema: schema, Args: map[string]any{"query": "x", "status": "other"}})
	if err != nil {
		t.Fatal(err)
	}
	if enumMismatch.OK || !hasIssue(enumMismatch, IssueEnumMismatch, "status") {
		t.Fatalf("expected enum mismatch: %#v", enumMismatch)
	}
	permissive, err := CheckParameterFidelity(ParameterFidelityInput{Schema: map[string]any{
		"type":       "object",
		"properties": map[string]any{"query": map[string]any{"type": "string"}},
	}, Args: map[string]any{"query": "x", "extra": true}})
	if err != nil {
		t.Fatal(err)
	}
	if !permissive.OK {
		t.Fatalf("expected permissive schema: %#v", permissive)
	}
}

func TestCheckParameterFidelityRejectsInvalidSchema(t *testing.T) {
	cases := []map[string]any{
		{},
		{"type": "array"},
		{"type": "object", "properties": "bad"},
		{"type": "object", "properties": map[string]any{"a": "bad"}},
		{"type": "object", "required": "bad"},
		{"type": "object", "additionalProperties": "bad"},
	}
	for _, schema := range cases {
		if _, err := CheckParameterFidelity(ParameterFidelityInput{Schema: schema}); err == nil || err.Error() != ReasonSchemaInvalid {
			t.Fatalf("expected schema invalid for %#v, got %v", schema, err)
		}
	}
}

func hasIssue(result ParameterFidelityResult, code, path string) bool {
	for _, issue := range result.Issues {
		if issue.Code == code && issue.Path == path {
			return true
		}
	}
	return false
}
