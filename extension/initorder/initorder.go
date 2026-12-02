// Package initorder defines a bounded, deterministic bootstrap ordering
// contract for hosts that load extensions before exposing tools.
package initorder

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"sort"
	"strings"
)

const Version = "extension_init_order.v1"

type Phase string

const (
	PhaseConfigValidated     Phase = "config_validated"
	PhaseTrustEstablished    Phase = "trust_established"
	PhaseExtensionsActivated Phase = "extensions_activated"
	PhaseToolsExposed        Phase = "tools_exposed"
)

var canonicalOrder = []Phase{
	PhaseConfigValidated,
	PhaseTrustEstablished,
	PhaseExtensionsActivated,
	PhaseToolsExposed,
}

const (
	CodeInvalidVersion       = "init_order_invalid_version"
	CodeUnknownPhase         = "init_order_unknown_phase"
	CodeDuplicatePhase       = "init_order_duplicate_phase"
	CodeMissingPhase         = "init_order_missing_phase"
	CodeOutOfOrder           = "init_order_out_of_order"
	CodeExtensionBeforeTrust = "init_order_extension_before_trust"
	CodeToolsBeforeExtension = "init_order_tools_before_activation"
	CodeInvalidEvent         = "init_order_invalid_event"
)

type Event struct {
	Phase  Phase  `json:"phase"`
	Source string `json:"source"`
	Detail string `json:"detail,omitempty"`
}

type Input struct {
	Version string  `json:"version"`
	RunID   string  `json:"run_id,omitempty"`
	Events  []Event `json:"events"`
}

type Result struct {
	Version     string   `json:"version"`
	RunID       string   `json:"run_id,omitempty"`
	Digest      string   `json:"digest"`
	Conclusion  string   `json:"conclusion"`
	Order       []Phase  `json:"order"`
	ReasonCodes []string `json:"reason_codes,omitempty"`
}

const ConclusionValid = "valid"

// Validate checks that a host completed bootstrap phases in the canonical
// order: config validation, trust establishment, extension activation, tool
// exposure. It is a pure function and performs no I/O.
func Validate(in Input) (Result, error) {
	var zero Result
	if in.Version != Version {
		return zero, fmt.Errorf("%s: want %q", CodeInvalidVersion, Version)
	}
	if len(in.Events) == 0 {
		return zero, fmt.Errorf("%s: no events", CodeMissingPhase)
	}
	if len(in.Events) > len(canonicalOrder) {
		return zero, fmt.Errorf("%s: too many events", CodeInvalidEvent)
	}

	rank := make(map[Phase]int, len(canonicalOrder))
	for i, phase := range canonicalOrder {
		rank[phase] = i
	}
	seen := map[Phase]struct{}{}
	last := -1
	order := make([]Phase, 0, len(in.Events))
	for _, event := range in.Events {
		if strings.TrimSpace(event.Source) == "" {
			return zero, fmt.Errorf("%s: source is required for phase %q", CodeInvalidEvent, event.Phase)
		}
		index, ok := rank[event.Phase]
		if !ok {
			return zero, fmt.Errorf("%s: %q", CodeUnknownPhase, event.Phase)
		}
		if _, duplicate := seen[event.Phase]; duplicate {
			return zero, fmt.Errorf("%s: %q", CodeDuplicatePhase, event.Phase)
		}
		if event.Phase == PhaseExtensionsActivated && !hasPhase(seen, PhaseTrustEstablished) {
			return zero, fmt.Errorf("%s", CodeExtensionBeforeTrust)
		}
		if event.Phase == PhaseToolsExposed && !hasPhase(seen, PhaseExtensionsActivated) {
			return zero, fmt.Errorf("%s", CodeToolsBeforeExtension)
		}
		if index < last {
			return zero, fmt.Errorf("%s: %q after %q", CodeOutOfOrder, event.Phase, order[len(order)-1])
		}
		seen[event.Phase] = struct{}{}
		last = index
		order = append(order, event.Phase)
	}

	missing := make([]string, 0)
	for _, phase := range canonicalOrder {
		if !hasPhase(seen, phase) {
			missing = append(missing, string(phase))
		}
	}
	if len(missing) > 0 {
		sort.Strings(missing)
		return zero, fmt.Errorf("%s: missing %s", CodeMissingPhase, strings.Join(missing, ","))
	}

	result := Result{
		Version:    Version,
		RunID:      strings.TrimSpace(in.RunID),
		Conclusion: ConclusionValid,
		Order:      order,
	}
	result.Digest = digestOf(result)
	return result, nil
}

func hasPhase(seen map[Phase]struct{}, phase Phase) bool {
	_, ok := seen[phase]
	return ok
}

func digestOf(result Result) string {
	var builder strings.Builder
	builder.WriteString(result.Version)
	builder.WriteString("\n")
	builder.WriteString(result.RunID)
	builder.WriteString("\n")
	for _, phase := range result.Order {
		builder.WriteString(string(phase))
		builder.WriteString(";")
	}
	sum := sha256.Sum256([]byte(builder.String()))
	return hex.EncodeToString(sum[:])
}
