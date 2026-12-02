package initorder

import (
	"strings"
	"testing"
)

func events(phases ...Phase) []Event {
	out := make([]Event, 0, len(phases))
	for _, phase := range phases {
		out = append(out, Event{Phase: phase, Source: "host"})
	}
	return out
}

func validInput() Input {
	return Input{
		Version: Version,
		RunID:   "run-1",
		Events: events(
			PhaseConfigValidated,
			PhaseTrustEstablished,
			PhaseExtensionsActivated,
			PhaseToolsExposed,
		),
	}
}

func TestValidateAcceptsCanonicalOrder(t *testing.T) {
	got, err := Validate(validInput())
	if err != nil {
		t.Fatalf("Validate: %v", err)
	}
	if got.Conclusion != ConclusionValid || len(got.Order) != len(canonicalOrder) {
		t.Fatalf("unexpected result: %#v", got)
	}
	if got.Digest == "" {
		t.Fatal("digest is empty")
	}
}

func TestValidateRejectsExtensionBeforeTrust(t *testing.T) {
	in := validInput()
	in.Events = events(PhaseConfigValidated, PhaseExtensionsActivated, PhaseTrustEstablished, PhaseToolsExposed)
	_, err := Validate(in)
	if err == nil || !strings.Contains(err.Error(), CodeExtensionBeforeTrust) {
		t.Fatalf("expected extension-before-trust error, got %v", err)
	}
}

func TestValidateRejectsToolsBeforeActivation(t *testing.T) {
	in := validInput()
	in.Events = events(PhaseConfigValidated, PhaseTrustEstablished, PhaseToolsExposed, PhaseExtensionsActivated)
	_, err := Validate(in)
	if err == nil || !strings.Contains(err.Error(), CodeToolsBeforeExtension) {
		t.Fatalf("expected tools-before-activation error, got %v", err)
	}
}

func TestValidateRejectsMissingPhase(t *testing.T) {
	in := validInput()
	in.Events = events(PhaseConfigValidated, PhaseTrustEstablished, PhaseExtensionsActivated)
	_, err := Validate(in)
	if err == nil || !strings.Contains(err.Error(), CodeMissingPhase) {
		t.Fatalf("expected missing-phase error, got %v", err)
	}
}

func TestValidateRejectsDuplicatePhase(t *testing.T) {
	in := validInput()
	in.Events = events(PhaseConfigValidated, PhaseConfigValidated, PhaseTrustEstablished, PhaseExtensionsActivated)
	_, err := Validate(in)
	if err == nil || !strings.Contains(err.Error(), CodeDuplicatePhase) {
		t.Fatalf("expected duplicate-phase error, got %v", err)
	}
}

func TestValidateRejectsUnknownPhase(t *testing.T) {
	in := validInput()
	in.Events[1] = Event{Phase: "install_first", Source: "host"}
	_, err := Validate(in)
	if err == nil || !strings.Contains(err.Error(), CodeUnknownPhase) {
		t.Fatalf("expected unknown-phase error, got %v", err)
	}
}

func TestValidateRejectsInvalidVersion(t *testing.T) {
	in := validInput()
	in.Version = "v0"
	_, err := Validate(in)
	if err == nil || !strings.Contains(err.Error(), CodeInvalidVersion) {
		t.Fatalf("expected version error, got %v", err)
	}
}

func TestValidateDigestIsStable(t *testing.T) {
	first, err := Validate(validInput())
	if err != nil {
		t.Fatalf("Validate: %v", err)
	}
	second, err := Validate(validInput())
	if err != nil {
		t.Fatalf("Validate: %v", err)
	}
	if first.Digest != second.Digest {
		t.Fatalf("digest changed: %s != %s", first.Digest, second.Digest)
	}
}
