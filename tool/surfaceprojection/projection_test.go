package surfaceprojection

import (
	"strings"
	"testing"
)

func digest(char string) string {
	return strings.Repeat(char, 64)
}

func tool(id, name string) Tool {
	return Tool{
		ID:           id,
		Name:         name,
		Description:  "tool " + name,
		SchemaDigest: digest("a"),
		SchemaBytes:  100,
		Admitted:     true,
	}
}

func baseInput(tools ...Tool) Input {
	return Input{
		Version:    Version,
		SnapshotID: "snapshot-1",
		Tools:      tools,
		Policy:     Policy{DeferSchemas: true, MaxFullSchemas: 10},
	}
}

func TestProjectDefersOverflow(t *testing.T) {
	in := baseInput(tool("1", "alpha"), tool("2", "beta"), tool("3", "gamma"))
	in.Policy.MaxFullSchemas = 1

	got, err := Project(in)
	if err != nil {
		t.Fatalf("Project: %v", err)
	}
	if len(got.Full) != 1 || len(got.Deferred) != 2 {
		t.Fatalf("full=%d deferred=%d, want 1/2", len(got.Full), len(got.Deferred))
	}
	if got.Full[0].Name != "alpha" || got.Deferred[0].Name != "beta" || got.Deferred[1].Name != "gamma" {
		t.Fatalf("unexpected ordering: %#v", got)
	}
	if got.SavedSchemaBytes != 200 || got.DeferredSchemaBytes != 200 || got.FullSchemaBytes != 100 {
		t.Fatalf("unexpected schema bytes: %#v", got)
	}
	if got.Conclusion != ConclusionProjected {
		t.Fatalf("conclusion = %q, want projected", got.Conclusion)
	}
	if !contains(got.ReasonCodes, ReasonDeferredOverflow) {
		t.Fatalf("missing overflow reason: %#v", got.ReasonCodes)
	}
	for _, entry := range got.Deferred {
		if entry.SchemaPresent || entry.Disclosure != DisclosureDeferred {
			t.Fatalf("deferred entry must not carry schema: %#v", entry)
		}
	}
}

func TestProjectDeniesTools(t *testing.T) {
	in := baseInput(tool("1", "alpha"), tool("2", "beta"))
	in.Policy.DenyTools = []string{"beta"}

	got, err := Project(in)
	if err != nil {
		t.Fatalf("Project: %v", err)
	}
	if len(got.Full) != 1 || got.Full[0].Name != "alpha" {
		t.Fatalf("denied tool leaked: %#v", got.Full)
	}
	if len(got.Denied) != 1 || got.Denied[0] != "beta" {
		t.Fatalf("denied list = %#v", got.Denied)
	}
	if !contains(got.ReasonCodes, ReasonDenied) {
		t.Fatalf("missing denied reason: %#v", got.ReasonCodes)
	}
}

func TestProjectAllowlistExcludesUnauthorized(t *testing.T) {
	in := baseInput(tool("1", "alpha"), tool("2", "beta"))
	in.Policy.AllowTools = []string{"alpha"}

	got, err := Project(in)
	if err != nil {
		t.Fatalf("Project: %v", err)
	}
	if len(got.Full) != 1 || got.Full[0].Name != "alpha" {
		t.Fatalf("allowlist not enforced: %#v", got.Full)
	}
	if len(got.Denied) != 1 || got.Denied[0] != "beta" {
		t.Fatalf("unauthorized tool not denied: %#v", got.Denied)
	}
	if !contains(got.ReasonCodes, ReasonAllowlist) {
		t.Fatalf("missing allowlist reason: %#v", got.ReasonCodes)
	}
}

func TestProjectHonorsDeferredPreference(t *testing.T) {
	preferred := tool("2", "beta")
	preferred.PreferDeferred = true
	in := baseInput(tool("1", "alpha"), preferred)
	in.Policy.MaxFullSchemas = 10

	got, err := Project(in)
	if err != nil {
		t.Fatalf("Project: %v", err)
	}
	if len(got.Full) != 1 || got.Full[0].Name != "alpha" {
		t.Fatalf("unexpected full set: %#v", got.Full)
	}
	if len(got.Deferred) != 1 || got.Deferred[0].Name != "beta" {
		t.Fatalf("deferred preference ignored: %#v", got.Deferred)
	}
	if !contains(got.ReasonCodes, ReasonDeferredRequested) {
		t.Fatalf("missing deferred reason: %#v", got.ReasonCodes)
	}
}

func TestProjectWithoutDeferKeepsAllFull(t *testing.T) {
	in := baseInput(tool("1", "alpha"), tool("2", "beta"))
	in.Policy.DeferSchemas = false

	got, err := Project(in)
	if err != nil {
		t.Fatalf("Project: %v", err)
	}
	if len(got.Full) != 2 || len(got.Deferred) != 0 {
		t.Fatalf("full=%d deferred=%d, want 2/0", len(got.Full), len(got.Deferred))
	}
	if got.Conclusion != ConclusionUnchanged {
		t.Fatalf("conclusion = %q, want unchanged", got.Conclusion)
	}
}

func TestProjectOrdersDeterministically(t *testing.T) {
	in := baseInput(tool("2", "zeta"), tool("1", "alpha"), tool("3", "beta"))
	in.Policy.DeferSchemas = false

	first, err := Project(in)
	if err != nil {
		t.Fatalf("Project: %v", err)
	}
	second, err := Project(in)
	if err != nil {
		t.Fatalf("Project: %v", err)
	}
	if first.Digest != second.Digest {
		t.Fatalf("digest is not stable: %s != %s", first.Digest, second.Digest)
	}
	for i, want := range []string{"alpha", "beta", "zeta"} {
		if first.Full[i].Name != want {
			t.Fatalf("full[%d] = %q, want %q", i, first.Full[i].Name, want)
		}
	}
}

func TestProjectRejectsMissingAdmission(t *testing.T) {
	unadmitted := tool("1", "alpha")
	unadmitted.Admitted = false
	_, err := Project(baseInput(unadmitted))
	if err == nil || !strings.Contains(err.Error(), CodeMissingAdmission) {
		t.Fatalf("expected admission error, got %v", err)
	}
}

func TestProjectRejectsDuplicateName(t *testing.T) {
	_, err := Project(baseInput(tool("1", "alpha"), tool("2", "alpha")))
	if err == nil || !strings.Contains(err.Error(), CodeDuplicateTool) {
		t.Fatalf("expected duplicate error, got %v", err)
	}
}

func TestProjectRejectsInvalidVersion(t *testing.T) {
	in := baseInput(tool("1", "alpha"))
	in.Version = "v0"
	_, err := Project(in)
	if err == nil || !strings.Contains(err.Error(), CodeInvalidVersion) {
		t.Fatalf("expected version error, got %v", err)
	}
}

func TestProjectRejectsOverflow(t *testing.T) {
	in := baseInput(tool("1", "alpha"), tool("2", "beta"))
	in.Policy.MaxTools = 1
	_, err := Project(in)
	if err == nil || !strings.Contains(err.Error(), CodeToolCountOverflow) {
		t.Fatalf("expected tool count error, got %v", err)
	}
}

func contains(values []string, target string) bool {
	for _, value := range values {
		if value == target {
			return true
		}
	}
	return false
}
