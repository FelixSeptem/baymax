package types

import (
	"errors"
	"fmt"
	"strings"
	"unicode"
)

const (
	ToolResumeMaxDeclaredSafePoints = 16
	ToolResumeMaxSafePointBytes     = 128
	ToolResumeMaxEffectKeyBytes     = 256

	// ToolResumeReasonUnsupported is the stable detail code emitted when a tool
	// claims resumability without declaring it.
	ToolResumeReasonUnsupported = "tool_resume_unsupported"
)

var (
	// ErrToolResumeUnsupported means a tool produced a resumable pending action
	// without a declaration covering it. Callers MUST fail the tool call closed
	// and MUST NOT pause or checkpoint.
	ErrToolResumeUnsupported = errors.New("tool resume unsupported")
	// ErrToolResumeDeclaration means the declared spec itself is invalid; it is
	// also fail-closed because an invalid declaration proves nothing.
	ErrToolResumeDeclaration = errors.New("tool resume declaration invalid")
)

// ToolResumeMode identifies the only supported re-entrancy strategy. The empty
// mode means the tool has not opted in.
type ToolResumeMode string

const (
	ToolResumeModeUnspecified ToolResumeMode = ""
	// ToolResumeModeCheckpoint means the runner may checkpoint at a declared
	// boundary and continue from it in a later attempt.
	ToolResumeModeCheckpoint ToolResumeMode = "checkpoint"
)

// ToolResumeSpec is a tool-owned declaration of resumable boundaries. An empty
// SafePoints list declares the whole invocation boundary; a named safe point on
// DynamicActionReference.SafePoint must then appear in the list.
type ToolResumeSpec struct {
	Mode       ToolResumeMode `json:"mode"`
	SafePoints []string       `json:"safe_points,omitempty"`
}

func (s ToolResumeSpec) Validate() error {
	if s.Mode != ToolResumeModeCheckpoint {
		return fmt.Errorf("%w: unsupported mode %q", ErrToolResumeDeclaration, s.Mode)
	}
	if len(s.SafePoints) > ToolResumeMaxDeclaredSafePoints {
		return fmt.Errorf("%w: too many safe points", ErrToolResumeDeclaration)
	}
	seen := make(map[string]struct{}, len(s.SafePoints))
	for _, sp := range s.SafePoints {
		if err := toolResumeToken("safe point", sp, ToolResumeMaxSafePointBytes); err != nil {
			return err
		}
		if _, dup := seen[sp]; dup {
			return fmt.Errorf("%w: duplicate safe point %q", ErrToolResumeDeclaration, sp)
		}
		seen[sp] = struct{}{}
	}
	return nil
}

// Supports reports whether the declared boundaries cover the pending action's
// safe point. An empty safe point is covered by the whole-invocation
// declaration.
func (s ToolResumeSpec) Supports(safePoint string) bool {
	if s.Mode != ToolResumeModeCheckpoint {
		return false
	}
	sp := strings.TrimSpace(safePoint)
	if sp == "" {
		return true
	}
	for _, declared := range s.SafePoints {
		if declared == sp {
			return true
		}
	}
	return false
}

// ToolResumeDeclarer is the optional interface a tool implements to opt in to
// resumable execution. Tools that do not implement it remain non-resumable.
type ToolResumeDeclarer interface {
	ResumeSpec() ToolResumeSpec
}

// ResolveToolResumeSpec returns the declared spec, or an unspecified spec when
// the tool does not opt in. An invalid declaration returns an error so callers
// fail closed instead of guessing capability.
func ResolveToolResumeSpec(tool Tool) (ToolResumeSpec, error) {
	declarer, ok := tool.(ToolResumeDeclarer)
	if !ok {
		return ToolResumeSpec{}, nil
	}
	spec := declarer.ResumeSpec()
	if err := spec.Validate(); err != nil {
		return ToolResumeSpec{}, err
	}
	return spec, nil
}

// NegotiateToolResume enforces the tool resume contract at the result boundary.
// A result that claims Resumable=true must be covered by the tool's declared
// spec, otherwise it returns a wrapped ErrToolResumeUnsupported.
func NegotiateToolResume(tool Tool, result ToolResult) error {
	if result.PendingAction == nil {
		return nil
	}
	action := result.PendingAction.Normalized()
	if !action.Resumable {
		return nil
	}
	spec, err := ResolveToolResumeSpec(tool)
	if err != nil {
		return err
	}
	if spec.Mode != ToolResumeModeCheckpoint {
		return fmt.Errorf("%w: tool %q did not declare resumable boundaries", ErrToolResumeUnsupported, toolName(tool))
	}
	if !spec.Supports(action.SafePoint) {
		return fmt.Errorf("%w: undeclared safe point %q", ErrToolResumeUnsupported, strings.TrimSpace(action.SafePoint))
	}
	return nil
}

func toolName(tool Tool) string {
	if tool == nil {
		return ""
	}
	return tool.Name()
}

func toolResumeToken(name, value string, max int) error {
	s := strings.TrimSpace(value)
	if s == "" {
		return fmt.Errorf("%w: %s is required", ErrToolResumeDeclaration, name)
	}
	if len([]byte(s)) > max {
		return fmt.Errorf("%w: %s exceeds %d bytes", ErrToolResumeDeclaration, name, max)
	}
	for _, r := range s {
		if unicode.IsSpace(r) || unicode.IsControl(r) {
			return fmt.Errorf("%w: %s contains whitespace or control character", ErrToolResumeDeclaration, name)
		}
	}
	return nil
}
