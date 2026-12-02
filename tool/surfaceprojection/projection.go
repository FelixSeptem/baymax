// Package surfaceprojection computes a bounded, provider-neutral tool surface
// projection for hosts that want to disclose tool schemas progressively.
package surfaceprojection

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"sort"
	"strings"
)

const Version = "tool_surface_projection.v1"

const (
	DisclosureFull     = "full"
	DisclosureDeferred = "deferred"
)

const (
	ConclusionProjected = "projected"
	ConclusionUnchanged = "unchanged"
)

const (
	CodeInvalidVersion    = "projection_invalid_version"
	CodeInvalidPolicy     = "projection_invalid_policy"
	CodeInvalidTool       = "projection_invalid_tool"
	CodeDuplicateTool     = "projection_duplicate_tool"
	CodeMissingAdmission  = "projection_missing_admission"
	CodeSchemaOverflow    = "projection_schema_overflow"
	CodeSnapshotOverflow  = "projection_snapshot_overflow"
	CodeToolCountOverflow = "projection_tool_count_overflow"
)

const (
	ReasonDenied            = "tool_surface_denied"
	ReasonAllowlist         = "tool_surface_allowlist_applied"
	ReasonDeferredRequested = "tool_surface_deferred_requested"
	ReasonDeferredOverflow  = "tool_surface_deferred_overflow"
)

type Policy struct {
	MaxTools            int      `json:"max_tools,omitempty"`
	MaxFullSchemas      int      `json:"max_full_schemas,omitempty"`
	MaxNameBytes        int      `json:"max_name_bytes,omitempty"`
	MaxDescriptionBytes int      `json:"max_description_bytes,omitempty"`
	MaxSchemaBytes      int      `json:"max_schema_bytes,omitempty"`
	DeferSchemas        bool     `json:"defer_schemas,omitempty"`
	DenyTools           []string `json:"deny_tools,omitempty"`
	AllowTools          []string `json:"allow_tools,omitempty"`
}

type Tool struct {
	ID             string `json:"id"`
	Name           string `json:"name"`
	Description    string `json:"description,omitempty"`
	SchemaDigest   string `json:"schema_digest"`
	SchemaBytes    int    `json:"schema_bytes"`
	ReadOnly       bool   `json:"read_only,omitempty"`
	Admitted       bool   `json:"admitted"`
	PreferDeferred bool   `json:"prefer_deferred,omitempty"`
}

type Input struct {
	Version    string `json:"version"`
	SnapshotID string `json:"snapshot_id"`
	Tools      []Tool `json:"tools"`
	Policy     Policy `json:"policy"`
}

type Entry struct {
	ID            string `json:"id"`
	Name          string `json:"name"`
	Description   string `json:"description,omitempty"`
	SchemaDigest  string `json:"schema_digest"`
	SchemaBytes   int    `json:"schema_bytes"`
	ReadOnly      bool   `json:"read_only,omitempty"`
	Disclosure    string `json:"disclosure"`
	SchemaPresent bool   `json:"schema_present"`
}

type Result struct {
	Version             string   `json:"version"`
	SnapshotID          string   `json:"snapshot_id"`
	Digest              string   `json:"digest"`
	Conclusion          string   `json:"conclusion"`
	Full                []Entry  `json:"full,omitempty"`
	Deferred            []Entry  `json:"deferred,omitempty"`
	Denied              []string `json:"denied,omitempty"`
	FullSchemaBytes     int      `json:"full_schema_bytes"`
	DeferredSchemaBytes int      `json:"deferred_schema_bytes"`
	SavedSchemaBytes    int      `json:"saved_schema_bytes"`
	ReasonCodes         []string `json:"reason_codes,omitempty"`
}

func policyDefaults(p Policy) Policy {
	if p.MaxTools == 0 {
		p.MaxTools = 128
	}
	if p.MaxFullSchemas == 0 {
		p.MaxFullSchemas = 24
	}
	if p.MaxNameBytes == 0 {
		p.MaxNameBytes = 128
	}
	if p.MaxDescriptionBytes == 0 {
		p.MaxDescriptionBytes = 512
	}
	if p.MaxSchemaBytes == 0 {
		p.MaxSchemaBytes = 1 << 20
	}
	return p
}

// Project applies deny/allow filtering and schema deferral to an already
// admitted tool snapshot. It never returns raw schema bodies.
func Project(in Input) (Result, error) {
	var zero Result
	if in.Version != Version {
		return zero, fmt.Errorf("%s: want %q", CodeInvalidVersion, Version)
	}
	snapshot := strings.TrimSpace(in.SnapshotID)
	if snapshot == "" || len(snapshot) > 128 {
		return zero, fmt.Errorf("%s: snapshot_id must be 1..128 bytes", CodeSnapshotOverflow)
	}
	policy := policyDefaults(in.Policy)
	if policy.MaxTools < 0 || policy.MaxFullSchemas < 0 || policy.MaxNameBytes <= 0 ||
		policy.MaxDescriptionBytes < 0 || policy.MaxSchemaBytes <= 0 {
		return zero, fmt.Errorf("%s: invalid bounds", CodeInvalidPolicy)
	}
	if len(in.Tools) > policy.MaxTools {
		return zero, fmt.Errorf("%s: %d tools exceed %d", CodeToolCountOverflow, len(in.Tools), policy.MaxTools)
	}

	seenID := map[string]struct{}{}
	seenName := map[string]struct{}{}
	for _, tool := range in.Tools {
		if err := validateTool(tool, policy); err != nil {
			return zero, err
		}
		if _, ok := seenID[tool.ID]; ok {
			return zero, fmt.Errorf("%s: duplicate id %q", CodeDuplicateTool, tool.ID)
		}
		if _, ok := seenName[tool.Name]; ok {
			return zero, fmt.Errorf("%s: duplicate name %q", CodeDuplicateTool, tool.Name)
		}
		seenID[tool.ID] = struct{}{}
		seenName[tool.Name] = struct{}{}
	}

	deny := toSet(in.Policy.DenyTools)
	allow := toSet(in.Policy.AllowTools)

	result := Result{Version: Version, SnapshotID: snapshot, Conclusion: ConclusionUnchanged}
	candidates := make([]Tool, 0, len(in.Tools))
	for _, tool := range in.Tools {
		if _, denied := deny[tool.Name]; denied {
			result.Denied = append(result.Denied, tool.Name)
			continue
		}
		if len(allow) > 0 {
			if _, ok := allow[tool.Name]; !ok {
				result.Denied = append(result.Denied, tool.Name)
				continue
			}
		}
		candidates = append(candidates, tool)
	}
	sort.Slice(candidates, func(i, j int) bool {
		if candidates[i].Name == candidates[j].Name {
			return candidates[i].ID < candidates[j].ID
		}
		return candidates[i].Name < candidates[j].Name
	})
	sort.Strings(result.Denied)

	fullLimit := len(candidates)
	if policy.DeferSchemas {
		fullLimit = policy.MaxFullSchemas
	}
	fullCount := 0
	deferredOverflow := false
	deferredRequested := false
	for _, tool := range candidates {
		deferred := false
		if policy.DeferSchemas {
			if tool.PreferDeferred {
				deferred = true
				deferredRequested = true
			} else if fullCount >= fullLimit {
				deferred = true
				deferredOverflow = true
			}
		}
		entry := Entry{
			ID:            tool.ID,
			Name:          tool.Name,
			Description:   tool.Description,
			SchemaDigest:  tool.SchemaDigest,
			SchemaBytes:   tool.SchemaBytes,
			ReadOnly:      tool.ReadOnly,
			Disclosure:    DisclosureFull,
			SchemaPresent: true,
		}
		if deferred {
			entry.Disclosure = DisclosureDeferred
			entry.SchemaPresent = false
			result.Deferred = append(result.Deferred, entry)
			result.DeferredSchemaBytes += tool.SchemaBytes
			result.SavedSchemaBytes += tool.SchemaBytes
			continue
		}
		fullCount++
		result.Full = append(result.Full, entry)
		result.FullSchemaBytes += tool.SchemaBytes
	}

	if len(result.Denied) > 0 {
		result.ReasonCodes = append(result.ReasonCodes, ReasonDenied)
	}
	if len(allow) > 0 {
		result.ReasonCodes = append(result.ReasonCodes, ReasonAllowlist)
	}
	if deferredRequested {
		result.ReasonCodes = append(result.ReasonCodes, ReasonDeferredRequested)
	}
	if deferredOverflow {
		result.ReasonCodes = append(result.ReasonCodes, ReasonDeferredOverflow)
	}
	sort.Strings(result.ReasonCodes)
	if len(result.Deferred) > 0 || len(result.Denied) > 0 {
		result.Conclusion = ConclusionProjected
	}
	result.Digest = projectionDigest(result)
	return result, nil
}

func validateTool(tool Tool, policy Policy) error {
	if strings.TrimSpace(tool.ID) == "" || strings.TrimSpace(tool.Name) == "" {
		return fmt.Errorf("%s: id and name are required", CodeInvalidTool)
	}
	if !tool.Admitted {
		return fmt.Errorf("%s: tool %q is not admitted", CodeMissingAdmission, tool.Name)
	}
	if len(tool.Name) > policy.MaxNameBytes {
		return fmt.Errorf("%s: tool name exceeds %d bytes", CodeInvalidTool, policy.MaxNameBytes)
	}
	if len(tool.Description) > policy.MaxDescriptionBytes {
		return fmt.Errorf("%s: tool description exceeds %d bytes", CodeInvalidTool, policy.MaxDescriptionBytes)
	}
	if !validDigest(tool.SchemaDigest) {
		return fmt.Errorf("%s: tool %q schema digest must be 64 lowercase hex characters", CodeInvalidTool, tool.Name)
	}
	if tool.SchemaBytes < 0 || tool.SchemaBytes > policy.MaxSchemaBytes {
		return fmt.Errorf("%s: tool %q schema bytes outside [0,%d]", CodeSchemaOverflow, tool.Name, policy.MaxSchemaBytes)
	}
	return nil
}

func validDigest(value string) bool {
	if len(value) != 64 {
		return false
	}
	_, err := hex.DecodeString(value)
	return err == nil && strings.ToLower(value) == value
}

func toSet(values []string) map[string]struct{} {
	set := make(map[string]struct{}, len(values))
	for _, value := range values {
		trimmed := strings.TrimSpace(value)
		if trimmed != "" {
			set[trimmed] = struct{}{}
		}
	}
	return set
}

func projectionDigest(result Result) string {
	var builder strings.Builder
	builder.WriteString(result.Version)
	builder.WriteString("\n")
	builder.WriteString(result.SnapshotID)
	builder.WriteString("\n")
	for _, entry := range result.Full {
		builder.WriteString(entryKey(entry))
	}
	builder.WriteString("|")
	for _, entry := range result.Deferred {
		builder.WriteString(entryKey(entry))
	}
	builder.WriteString("|")
	for _, denied := range result.Denied {
		builder.WriteString(denied)
		builder.WriteString(";")
	}
	sum := sha256.Sum256([]byte(builder.String()))
	return hex.EncodeToString(sum[:])
}

func entryKey(entry Entry) string {
	return fmt.Sprintf("%s|%s|%s|%d|%s;", entry.ID, entry.Name, entry.SchemaDigest, entry.SchemaBytes, entry.Disclosure)
}
