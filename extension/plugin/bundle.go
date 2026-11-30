// Package plugin composes validated extension descriptors into plugin bundles.
package plugin

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"regexp"
	"sort"
	"strings"

	adaptermanifest "github.com/FelixSeptem/baymax/adapter/manifest"
	"github.com/FelixSeptem/baymax/extension"
)

const (
	MaxNameBytes        = 64
	MaxVersionBytes     = 64
	MaxCompatBytes      = 64
	MaxSourceBytes      = 32
	MaxHooks            = 32
	MaxTools            = 64
	MaxSkills           = 64
	MaxMCPServers       = 16
	MaxDescriptionBytes = 512
	MaxCommandArgs      = 16
	MaxCommandArgBytes  = 512
	MaxEndpointBytes    = 512

	ReasonMissingField          = "plugin.missing_field"
	ReasonInvalidField          = "plugin.invalid_field"
	ReasonBoundExceeded         = "plugin.bound_exceeded"
	ReasonDuplicateContribution = "plugin.duplicate_contribution"
	ReasonIdentityConflict      = "plugin.identity_conflict"
)

var bundleNamePattern = regexp.MustCompile(`^[a-z][a-z0-9-]*$`)

// Canonical hook mount points. They mirror the runtime lifecycle hook phases so a
// bundle can declare where the host should invoke its process hook. This package
// neither executes nor enforces the phase; execution stays host-owned.
const (
	HookPhaseBeforeReasoning = "before_reasoning"
	HookPhaseAfterReasoning  = "after_reasoning"
	HookPhaseBeforeActing    = "before_acting"
	HookPhaseAfterActing     = "after_acting"
	HookPhaseBeforeReply     = "before_reply"
	HookPhaseAfterReply      = "after_reply"
)

var canonicalHookPhases = []string{
	HookPhaseBeforeReasoning,
	HookPhaseAfterReasoning,
	HookPhaseBeforeActing,
	HookPhaseAfterActing,
	HookPhaseBeforeReply,
	HookPhaseAfterReply,
}

// HookPhases returns a copy of the canonical mount-point list.
func HookPhases() []string {
	return append([]string(nil), canonicalHookPhases...)
}

// ValidHookPhase reports whether phase is one of the canonical mount points.
func ValidHookPhase(phase string) bool {
	for _, candidate := range canonicalHookPhases {
		if phase == candidate {
			return true
		}
	}
	return false
}

// HookSpec declares one process hook contributed by a bundle.
type HookSpec struct {
	Name      string   `json:"name"`
	Phase     string   `json:"phase"`
	Command   []string `json:"command"`
	TimeoutMS int      `json:"timeout_ms,omitempty"`
}

// ToolSpec declares one tool contributed by a bundle.
type ToolSpec struct {
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
}

// MCPServerSpec declares one MCP server contributed by a bundle.
type MCPServerSpec struct {
	Name      string `json:"name"`
	Transport string `json:"transport"`
	Endpoint  string `json:"endpoint"`
}

// Bundle is a validated composition of extension contributions.
type Bundle struct {
	Name       string          `json:"name"`
	Version    string          `json:"version"`
	Compat     string          `json:"compat"`
	Digest     string          `json:"digest"`
	Source     string          `json:"source"`
	Hooks      []HookSpec      `json:"hooks,omitempty"`
	Tools      []ToolSpec      `json:"tools,omitempty"`
	Skills     []string        `json:"skills,omitempty"`
	MCPServers []MCPServerSpec `json:"mcp_servers,omitempty"`
}

type contractError struct {
	code  string
	field string
	msg   string
}

func (e *contractError) Error() string {
	return fmt.Sprintf("[%s] %s: %s", e.code, e.field, e.msg)
}

// ErrorCode extracts a stable plugin contract error code.
func ErrorCode(err error) string {
	if err == nil {
		return ""
	}
	if e, ok := err.(*contractError); ok {
		return e.code
	}
	return "plugin.error"
}

// ErrorField extracts the stable field associated with a plugin contract error.
func ErrorField(err error) string {
	if e, ok := err.(*contractError); ok {
		return e.field
	}
	return ""
}

// ValidateBundle validates and normalizes a plugin bundle.
func ValidateBundle(in Bundle) (Bundle, error) {
	b := normalizeBundle(in)
	required := []struct {
		field string
		value string
	}{
		{"name", b.Name}, {"version", b.Version}, {"compat", b.Compat},
		{"digest", b.Digest}, {"source", b.Source},
	}
	for _, item := range required {
		if item.value == "" {
			return Bundle{}, &contractError{code: ReasonMissingField, field: item.field, msg: "required field is missing"}
		}
	}
	if len(b.Name) > MaxNameBytes {
		return Bundle{}, &contractError{code: ReasonBoundExceeded, field: "name", msg: "name exceeds byte bound"}
	}
	if !bundleNamePattern.MatchString(b.Name) {
		return Bundle{}, &contractError{code: ReasonInvalidField, field: "name", msg: "name must match ^[a-z][a-z0-9-]*$"}
	}
	if len(b.Version) > MaxVersionBytes {
		return Bundle{}, &contractError{code: ReasonBoundExceeded, field: "version", msg: "version exceeds byte bound"}
	}
	if ok, err := adaptermanifest.EvaluateSemverRange("="+b.Version, b.Version); err != nil || !ok {
		return Bundle{}, &contractError{code: ReasonInvalidField, field: "version", msg: "version must be valid semver"}
	}
	if len(b.Compat) > MaxCompatBytes {
		return Bundle{}, &contractError{code: ReasonBoundExceeded, field: "compat", msg: "compat exceeds byte bound"}
	}
	if ok, err := adaptermanifest.EvaluateSemverRange(b.Compat, b.Version); err != nil || !ok {
		return Bundle{}, &contractError{code: ReasonInvalidField, field: "compat", msg: "compat does not match version"}
	}
	if !strings.HasPrefix(b.Digest, "sha256:") || len(strings.TrimPrefix(b.Digest, "sha256:")) == 0 {
		return Bundle{}, &contractError{code: ReasonInvalidField, field: "digest", msg: "digest must use sha256:<value> format"}
	}
	if len(b.Source) > MaxSourceBytes {
		return Bundle{}, &contractError{code: ReasonBoundExceeded, field: "source", msg: "source exceeds byte bound"}
	}
	if !validBundleSource(b.Source) {
		return Bundle{}, &contractError{code: ReasonInvalidField, field: "source", msg: "source is not recognized"}
	}
	if len(b.Hooks) > MaxHooks {
		return Bundle{}, &contractError{code: ReasonBoundExceeded, field: "hooks", msg: "hooks exceed count bound"}
	}
	if len(b.Tools) > MaxTools {
		return Bundle{}, &contractError{code: ReasonBoundExceeded, field: "tools", msg: "tools exceed count bound"}
	}
	if len(b.Skills) > MaxSkills {
		return Bundle{}, &contractError{code: ReasonBoundExceeded, field: "skills", msg: "skills exceed count bound"}
	}
	if len(b.MCPServers) > MaxMCPServers {
		return Bundle{}, &contractError{code: ReasonBoundExceeded, field: "mcp_servers", msg: "mcp servers exceed count bound"}
	}

	hookNames := make(map[string]struct{}, len(b.Hooks))
	for i, hook := range b.Hooks {
		if err := validateContributionName(fmt.Sprintf("hooks[%d].name", i), hook.Name); err != nil {
			return Bundle{}, err
		}
		if _, ok := hookNames[hook.Name]; ok {
			return Bundle{}, duplicateContribution(fmt.Sprintf("hooks[%d].name", i))
		}
		hookNames[hook.Name] = struct{}{}
		if hook.Phase == "" {
			return Bundle{}, &contractError{code: ReasonMissingField, field: fmt.Sprintf("hooks[%d].phase", i), msg: "phase must not be empty"}
		}
		if !ValidHookPhase(hook.Phase) {
			return Bundle{}, &contractError{
				code:  ReasonInvalidField,
				field: fmt.Sprintf("hooks[%d].phase", i),
				msg:   "phase must be one of the canonical lifecycle mount points",
			}
		}
		if len(hook.Command) == 0 {
			return Bundle{}, &contractError{code: ReasonMissingField, field: fmt.Sprintf("hooks[%d].command", i), msg: "command must not be empty"}
		}
		if len(hook.Command) > MaxCommandArgs {
			return Bundle{}, &contractError{code: ReasonBoundExceeded, field: fmt.Sprintf("hooks[%d].command", i), msg: "command arg count exceeds bound"}
		}
		for j, arg := range hook.Command {
			if strings.IndexByte(arg, 0) >= 0 {
				return Bundle{}, &contractError{code: ReasonInvalidField, field: fmt.Sprintf("hooks[%d].command[%d]", i, j), msg: "command arg contains a NUL byte"}
			}
			if len(arg) > MaxCommandArgBytes {
				return Bundle{}, &contractError{code: ReasonBoundExceeded, field: fmt.Sprintf("hooks[%d].command[%d]", i, j), msg: "command arg exceeds byte bound"}
			}
		}
	}
	toolNames := make(map[string]struct{}, len(b.Tools))
	for i, tool := range b.Tools {
		if err := validateContributionName(fmt.Sprintf("tools[%d].name", i), tool.Name); err != nil {
			return Bundle{}, err
		}
		if _, ok := toolNames[tool.Name]; ok {
			return Bundle{}, duplicateContribution(fmt.Sprintf("tools[%d].name", i))
		}
		if _, ok := hookNames[tool.Name]; ok {
			return Bundle{}, duplicateContribution(fmt.Sprintf("tools[%d].name", i))
		}
		toolNames[tool.Name] = struct{}{}
		if len(tool.Description) > MaxDescriptionBytes {
			return Bundle{}, &contractError{code: ReasonBoundExceeded, field: fmt.Sprintf("tools[%d].description", i), msg: "description exceeds byte bound"}
		}
	}
	mcpNames := make(map[string]struct{}, len(b.MCPServers))
	for i, server := range b.MCPServers {
		if err := validateContributionName(fmt.Sprintf("mcp_servers[%d].name", i), server.Name); err != nil {
			return Bundle{}, err
		}
		if _, ok := mcpNames[server.Name]; ok {
			return Bundle{}, duplicateContribution(fmt.Sprintf("mcp_servers[%d].name", i))
		}
		mcpNames[server.Name] = struct{}{}
		if server.Transport != "http" && server.Transport != "stdio" {
			return Bundle{}, &contractError{code: ReasonInvalidField, field: fmt.Sprintf("mcp_servers[%d].transport", i), msg: "transport must be http or stdio"}
		}
		if server.Endpoint == "" {
			return Bundle{}, &contractError{code: ReasonMissingField, field: fmt.Sprintf("mcp_servers[%d].endpoint", i), msg: "endpoint must not be empty"}
		}
		if len(server.Endpoint) > MaxEndpointBytes {
			return Bundle{}, &contractError{code: ReasonBoundExceeded, field: fmt.Sprintf("mcp_servers[%d].endpoint", i), msg: "endpoint exceeds byte bound"}
		}
	}
	return b, nil
}

func validateContributionName(field, name string) error {
	if name == "" {
		return &contractError{code: ReasonMissingField, field: field, msg: "required field is missing"}
	}
	if len(name) > MaxNameBytes {
		return &contractError{code: ReasonBoundExceeded, field: field, msg: "name exceeds byte bound"}
	}
	if !bundleNamePattern.MatchString(name) {
		return &contractError{code: ReasonInvalidField, field: field, msg: "name must match ^[a-z][a-z0-9-]*$"}
	}
	return nil
}

func duplicateContribution(field string) error {
	return &contractError{code: ReasonDuplicateContribution, field: field, msg: "contribution name is duplicated"}
}

func normalizeBundle(in Bundle) Bundle {
	in.Name = strings.TrimSpace(in.Name)
	in.Version = strings.TrimSpace(in.Version)
	in.Compat = strings.TrimSpace(in.Compat)
	in.Digest = strings.ToLower(strings.TrimSpace(in.Digest))
	in.Source = strings.ToLower(strings.TrimSpace(in.Source))
	hooks := make([]HookSpec, 0, len(in.Hooks))
	for _, hook := range in.Hooks {
		hook.Name = strings.TrimSpace(hook.Name)
		hook.Phase = strings.ToLower(strings.TrimSpace(hook.Phase))
		hook.Command = append([]string(nil), hook.Command...)
		hooks = append(hooks, hook)
	}
	in.Hooks = hooks
	tools := make([]ToolSpec, 0, len(in.Tools))
	for _, tool := range in.Tools {
		tool.Name = strings.TrimSpace(tool.Name)
		tool.Description = strings.TrimSpace(tool.Description)
		tools = append(tools, tool)
	}
	in.Tools = tools
	servers := make([]MCPServerSpec, 0, len(in.MCPServers))
	for _, server := range in.MCPServers {
		server.Name = strings.TrimSpace(server.Name)
		server.Transport = strings.ToLower(strings.TrimSpace(server.Transport))
		server.Endpoint = strings.TrimSpace(server.Endpoint)
		servers = append(servers, server)
	}
	in.MCPServers = servers
	skills := make([]string, 0, len(in.Skills))
	seen := make(map[string]struct{}, len(in.Skills))
	for _, skill := range in.Skills {
		skill = strings.TrimSpace(skill)
		if skill == "" {
			continue
		}
		if _, ok := seen[skill]; ok {
			continue
		}
		seen[skill] = struct{}{}
		skills = append(skills, skill)
	}
	in.Skills = skills
	return in
}

func validBundleSource(source string) bool {
	switch source {
	case extension.SourceProjectExplicit, extension.SourceProjectAuto,
		extension.SourceUserExplicit, extension.SourceUserAuto, extension.SourceBundle:
		return true
	default:
		return false
	}
}

// DigestBytes derives the stable sha256 digest of raw manifest bytes.
func DigestBytes(raw []byte) string {
	sum := sha256.Sum256(raw)
	return "sha256:" + hex.EncodeToString(sum[:])
}

// Namespace returns the plugin-scoped namespace for contributions.
func (b Bundle) Namespace() string {
	return "plugin:" + b.Name
}

// ToolName returns the fully qualified tool identity for a plugin tool.
func ToolName(pluginName, toolName string) string {
	return "plugin:" + pluginName + ":" + toolName
}

// Descriptors maps bundle contributions onto extension descriptors.
func (b Bundle) Descriptors() []extension.Descriptor {
	out := make([]extension.Descriptor, 0, len(b.Hooks)+len(b.Tools))
	hooks := append([]HookSpec(nil), b.Hooks...)
	sort.Slice(hooks, func(i, j int) bool { return hooks[i].Name < hooks[j].Name })
	for _, hook := range hooks {
		out = append(out, extension.Descriptor{
			Name:    b.Name + "-" + hook.Name,
			Kind:    extension.KindHook,
			Version: b.Version,
			Compat:  b.Compat,
			Digest:  b.Digest,
			Source:  b.Source,
		})
	}
	tools := append([]ToolSpec(nil), b.Tools...)
	sort.Slice(tools, func(i, j int) bool { return tools[i].Name < tools[j].Name })
	for _, tool := range tools {
		out = append(out, extension.Descriptor{
			Name:    b.Name + "-" + tool.Name,
			Kind:    extension.KindTool,
			Version: b.Version,
			Compat:  b.Compat,
			Digest:  b.Digest,
			Source:  b.Source,
		})
	}
	return out
}

// Resolve validates bundles and returns their descriptors in stable order.
func Resolve(bundles []Bundle) ([]extension.Descriptor, error) {
	seen := make(map[string]struct{})
	all := make([]extension.Descriptor, 0, len(bundles))
	for _, bundle := range bundles {
		validated, err := ValidateBundle(bundle)
		if err != nil {
			return nil, err
		}
		for _, descriptor := range validated.Descriptors() {
			key := descriptor.Kind + ":" + descriptor.Name
			if _, ok := seen[key]; ok {
				return nil, &contractError{code: ReasonIdentityConflict, field: key, msg: "duplicate extension identity across plugin bundles"}
			}
			seen[key] = struct{}{}
			all = append(all, descriptor)
		}
	}
	sort.Slice(all, func(i, j int) bool {
		return all[i].Kind+":"+all[i].Name < all[j].Kind+":"+all[j].Name
	})
	return all, nil
}
