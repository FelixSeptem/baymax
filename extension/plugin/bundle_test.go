package plugin

import (
	"strconv"
	"strings"
	"testing"

	"github.com/FelixSeptem/baymax/extension"
)

func validBundle() Bundle {
	return Bundle{
		Name:    "demo",
		Version: "1.2.3",
		Compat:  ">=1.0.0 <2.0.0",
		Digest:  "sha256:" + strings.Repeat("a", 64),
		Source:  extension.SourceBundle,
		Hooks:   []HookSpec{{Name: "audit", Phase: HookPhaseBeforeActing, Command: []string{"audit"}}},
		Tools:   []ToolSpec{{Name: "echo"}},
		Skills:  []string{"skill-a"},
		MCPServers: []MCPServerSpec{
			{Name: "mcp", Transport: "http", Endpoint: "https://example.invalid/mcp"},
		},
	}
}

func TestValidateBundleMinimal(t *testing.T) {
	in := validBundle()
	in.Name = "  demo  "
	in.Version = " 1.2.3 "
	in.Digest = " SHA256:" + strings.Repeat("A", 64)
	in.Source = " Bundle "
	out, err := ValidateBundle(in)
	if err != nil {
		t.Fatalf("ValidateBundle() error = %v", err)
	}
	if out.Name != "demo" || out.Version != "1.2.3" || out.Source != extension.SourceBundle {
		t.Fatalf("normalization mismatch: %+v", out)
	}
	if !strings.HasPrefix(out.Digest, "sha256:") {
		t.Fatalf("digest not normalized: %q", out.Digest)
	}
}

func TestValidateBundleMissingFields(t *testing.T) {
	cases := []struct {
		field string
		clear func(*Bundle)
	}{
		{"name", func(b *Bundle) { b.Name = "" }},
		{"version", func(b *Bundle) { b.Version = "" }},
		{"compat", func(b *Bundle) { b.Compat = "" }},
		{"digest", func(b *Bundle) { b.Digest = "" }},
		{"source", func(b *Bundle) { b.Source = "" }},
	}
	for _, tc := range cases {
		b := validBundle()
		tc.clear(&b)
		_, err := ValidateBundle(b)
		if ErrorCode(err) != ReasonMissingField {
			t.Fatalf("%s: code = %q, want %q", tc.field, ErrorCode(err), ReasonMissingField)
		}
		if ErrorField(err) != tc.field {
			t.Fatalf("%s: field = %q", tc.field, ErrorField(err))
		}
	}
}

func TestValidateBundleInvalidName(t *testing.T) {
	for _, name := range []string{"Demo", "demo_x"} {
		b := validBundle()
		b.Name = name
		_, err := ValidateBundle(b)
		if ErrorCode(err) != ReasonInvalidField || ErrorField(err) != "name" {
			t.Fatalf("name %q: code = %q field = %q", name, ErrorCode(err), ErrorField(err))
		}
	}
}

func TestValidateBundleInvalidVersion(t *testing.T) {
	for _, version := range []string{"1.0", "not-semver"} {
		b := validBundle()
		b.Version = version
		_, err := ValidateBundle(b)
		if ErrorCode(err) != ReasonInvalidField || ErrorField(err) != "version" {
			t.Fatalf("version %q: code = %q field = %q", version, ErrorCode(err), ErrorField(err))
		}
	}
}

func TestValidateBundleCompatMismatch(t *testing.T) {
	b := validBundle()
	b.Compat = ">=2.0.0"
	_, err := ValidateBundle(b)
	if ErrorCode(err) != ReasonInvalidField || ErrorField(err) != "compat" {
		t.Fatalf("code = %q field = %q", ErrorCode(err), ErrorField(err))
	}
}

func TestValidateBundleInvalidDigest(t *testing.T) {
	for _, digest := range []string{"md5:abc", "sha256:"} {
		b := validBundle()
		b.Digest = digest
		_, err := ValidateBundle(b)
		if ErrorCode(err) != ReasonInvalidField || ErrorField(err) != "digest" {
			t.Fatalf("digest %q: code = %q field = %q", digest, ErrorCode(err), ErrorField(err))
		}
	}
}

func TestValidateBundleInvalidSource(t *testing.T) {
	b := validBundle()
	b.Source = "registry"
	_, err := ValidateBundle(b)
	if ErrorCode(err) != ReasonInvalidField || ErrorField(err) != "source" {
		t.Fatalf("code = %q field = %q", ErrorCode(err), ErrorField(err))
	}
}

func TestValidateBundleBounds(t *testing.T) {
	b := validBundle()
	b.Tools = nil
	for i := 0; i <= MaxTools; i++ {
		b.Tools = append(b.Tools, ToolSpec{Name: "tool-" + strconv.Itoa(i)})
	}
	_, err := ValidateBundle(b)
	if ErrorCode(err) != ReasonBoundExceeded || ErrorField(err) != "tools" {
		t.Fatalf("code = %q field = %q", ErrorCode(err), ErrorField(err))
	}

	b = validBundle()
	b.Hooks[0].Command = []string{"cmd", strings.Repeat("x", MaxCommandArgBytes+1)}
	if _, err := ValidateBundle(b); ErrorCode(err) != ReasonBoundExceeded {
		t.Fatalf("command arg bound: code = %q", ErrorCode(err))
	}

	b = validBundle()
	b.Hooks[0].Command = []string{"cmd\x00arg"}
	if _, err := ValidateBundle(b); ErrorCode(err) != ReasonInvalidField {
		t.Fatalf("command NUL: code = %q", ErrorCode(err))
	}

	b = validBundle()
	b.Tools[0].Description = strings.Repeat("d", MaxDescriptionBytes+1)
	if _, err := ValidateBundle(b); ErrorCode(err) != ReasonBoundExceeded {
		t.Fatalf("description bound: code = %q", ErrorCode(err))
	}

	b = validBundle()
	b.MCPServers[0].Transport = "grpc"
	if _, err := ValidateBundle(b); ErrorCode(err) != ReasonInvalidField {
		t.Fatalf("transport: code = %q", ErrorCode(err))
	}
}

func TestValidateBundleDuplicates(t *testing.T) {
	b := validBundle()
	b.Tools = append(b.Tools, ToolSpec{Name: "echo"})
	if _, err := ValidateBundle(b); ErrorCode(err) != ReasonDuplicateContribution {
		t.Fatalf("duplicate tool: code = %q", ErrorCode(err))
	}

	b = validBundle()
	b.Tools = append(b.Tools, ToolSpec{Name: "audit"})
	if _, err := ValidateBundle(b); ErrorCode(err) != ReasonDuplicateContribution {
		t.Fatalf("hook/tool collision: code = %q", ErrorCode(err))
	}

	b = validBundle()
	b.Hooks = append(b.Hooks, HookSpec{Name: "audit", Phase: HookPhaseAfterActing, Command: []string{"audit"}})
	if _, err := ValidateBundle(b); ErrorCode(err) != ReasonDuplicateContribution {
		t.Fatalf("duplicate hook: code = %q", ErrorCode(err))
	}
}

func TestValidateBundleHookPhase(t *testing.T) {
	b := validBundle()
	b.Hooks[0].Phase = ""
	if _, err := ValidateBundle(b); ErrorCode(err) != ReasonMissingField || ErrorField(err) != "hooks[0].phase" {
		t.Fatalf("missing phase: code = %q field = %q", ErrorCode(err), ErrorField(err))
	}

	b = validBundle()
	b.Hooks[0].Phase = "pre_tool_use"
	if _, err := ValidateBundle(b); ErrorCode(err) != ReasonInvalidField || ErrorField(err) != "hooks[0].phase" {
		t.Fatalf("invalid phase: code = %q field = %q", ErrorCode(err), ErrorField(err))
	}

	b = validBundle()
	b.Hooks[0].Phase = "  Before_Acting  "
	out, err := ValidateBundle(b)
	if err != nil {
		t.Fatalf("ValidateBundle() error = %v", err)
	}
	if out.Hooks[0].Phase != HookPhaseBeforeActing {
		t.Fatalf("phase normalization = %q, want %q", out.Hooks[0].Phase, HookPhaseBeforeActing)
	}
}

func TestHookPhasesCanonicalMountPoints(t *testing.T) {
	want := "before_reasoning,after_reasoning,before_acting,after_acting,before_reply,after_reply"
	if got := strings.Join(HookPhases(), ","); got != want {
		t.Fatalf("HookPhases() = %q, want %q", got, want)
	}
	for _, phase := range []string{HookPhaseBeforeActing, HookPhaseAfterActing, HookPhaseBeforeReply} {
		if !ValidHookPhase(phase) {
			t.Fatalf("minimum mount point %q must be valid", phase)
		}
	}
	if ValidHookPhase("stop") || ValidHookPhase("") {
		t.Fatal("unknown or empty phase must be rejected")
	}
}

func TestBundleNamespaceAndToolName(t *testing.T) {
	b := validBundle()
	if got := b.Namespace(); got != "plugin:demo" {
		t.Fatalf("Namespace() = %q", got)
	}
	if got := ToolName("demo", "echo"); got != "plugin:demo:echo" {
		t.Fatalf("ToolName() = %q", got)
	}
}

func TestBundleDescriptors(t *testing.T) {
	b := validBundle()
	b.Hooks = []HookSpec{
		{Name: "zeta", Command: []string{"zeta"}},
		{Name: "alpha", Command: []string{"alpha"}},
	}
	b.Tools = []ToolSpec{{Name: "sum"}, {Name: "echo"}}

	descriptors := b.Descriptors()
	want := []struct {
		name string
		kind string
	}{
		{"demo-alpha", extension.KindHook},
		{"demo-zeta", extension.KindHook},
		{"demo-echo", extension.KindTool},
		{"demo-sum", extension.KindTool},
	}
	if len(descriptors) != len(want) {
		t.Fatalf("descriptor count = %d", len(descriptors))
	}
	for i, item := range want {
		if descriptors[i].Name != item.name || descriptors[i].Kind != item.kind {
			t.Fatalf("descriptor[%d] = %+v, want %s/%s", i, descriptors[i], item.kind, item.name)
		}
		if descriptors[i].Version != b.Version || descriptors[i].Digest != b.Digest ||
			descriptors[i].Source != b.Source || descriptors[i].Compat != b.Compat {
			t.Fatalf("descriptor[%d] did not inherit bundle identity: %+v", i, descriptors[i])
		}
	}
}

func TestResolveIdentityConflict(t *testing.T) {
	first := validBundle()
	second := validBundle()
	if _, err := Resolve([]Bundle{first, second}); ErrorCode(err) != ReasonIdentityConflict {
		t.Fatalf("code = %q", ErrorCode(err))
	}
}

func TestResolveSorted(t *testing.T) {
	first := validBundle()
	first.Name = "beta"
	second := validBundle()
	second.Name = "alpha"
	descriptors, err := Resolve([]Bundle{first, second})
	if err != nil {
		t.Fatalf("Resolve() error = %v", err)
	}
	for i := 1; i < len(descriptors); i++ {
		prev := descriptors[i-1].Kind + ":" + descriptors[i-1].Name
		cur := descriptors[i].Kind + ":" + descriptors[i].Name
		if prev >= cur {
			t.Fatalf("descriptors not sorted: %q >= %q", prev, cur)
		}
	}
}

func TestDigestBytesStable(t *testing.T) {
	raw := []byte(`{"name":"demo"}`)
	first := DigestBytes(raw)
	second := DigestBytes(raw)
	if first != second {
		t.Fatalf("DigestBytes is not stable: %q vs %q", first, second)
	}
	if !strings.HasPrefix(first, "sha256:") || len(strings.TrimPrefix(first, "sha256:")) != 64 {
		t.Fatalf("unexpected digest format: %q", first)
	}
	if DigestBytes([]byte(`{"name":"other"}`)) == first {
		t.Fatalf("different inputs produced the same digest")
	}
}
