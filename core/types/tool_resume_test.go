package types

import (
	"context"
	"errors"
	"strings"
	"testing"
)

type resumeDeclaredTool struct{ spec ToolResumeSpec }

func (t resumeDeclaredTool) Name() string               { return "resume.declared" }
func (t resumeDeclaredTool) Description() string        { return "declared" }
func (t resumeDeclaredTool) JSONSchema() map[string]any { return nil }
func (t resumeDeclaredTool) Invoke(context.Context, map[string]any) (ToolResult, error) {
	return ToolResult{}, nil
}
func (t resumeDeclaredTool) ResumeSpec() ToolResumeSpec { return t.spec }

type resumeUndeclaredTool struct{}

func (resumeUndeclaredTool) Name() string               { return "resume.undeclared" }
func (resumeUndeclaredTool) Description() string        { return "undeclared" }
func (resumeUndeclaredTool) JSONSchema() map[string]any { return nil }
func (resumeUndeclaredTool) Invoke(context.Context, map[string]any) (ToolResult, error) {
	return ToolResult{}, nil
}

func TestToolResumeSpecValidate(t *testing.T) {
	cases := []struct {
		name string
		spec ToolResumeSpec
		ok   bool
	}{
		{"whole invocation", ToolResumeSpec{Mode: ToolResumeModeCheckpoint}, true},
		{"named", ToolResumeSpec{Mode: ToolResumeModeCheckpoint, SafePoints: []string{"after-upload", "after-index"}}, true},
		{"unspecified", ToolResumeSpec{}, false},
		{"duplicate", ToolResumeSpec{Mode: ToolResumeModeCheckpoint, SafePoints: []string{"a", "a"}}, false},
		{"whitespace", ToolResumeSpec{Mode: ToolResumeModeCheckpoint, SafePoints: []string{"a b"}}, false},
		{"empty token", ToolResumeSpec{Mode: ToolResumeModeCheckpoint, SafePoints: []string{" "}}, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.spec.Validate()
			if tc.ok && err != nil {
				t.Fatalf("Validate()=%v, want nil", err)
			}
			if !tc.ok && !errors.Is(err, ErrToolResumeDeclaration) {
				t.Fatalf("Validate()=%v, want ErrToolResumeDeclaration", err)
			}
		})
	}
	tooMany := ToolResumeSpec{Mode: ToolResumeModeCheckpoint}
	for i := 0; i <= ToolResumeMaxDeclaredSafePoints; i++ {
		tooMany.SafePoints = append(tooMany.SafePoints, "sp-"+strings.Repeat("x", i+1))
	}
	if err := tooMany.Validate(); !errors.Is(err, ErrToolResumeDeclaration) {
		t.Fatalf("too many safe points err=%v", err)
	}
}

func TestToolResumeSpecSupports(t *testing.T) {
	named := ToolResumeSpec{Mode: ToolResumeModeCheckpoint, SafePoints: []string{"after-upload"}}
	if !named.Supports("after-upload") {
		t.Fatal("declared safe point not supported")
	}
	if named.Supports("after-index") {
		t.Fatal("undeclared safe point supported")
	}
	whole := ToolResumeSpec{Mode: ToolResumeModeCheckpoint}
	if !whole.Supports("") {
		t.Fatal("whole-invocation declaration must cover the unnamed boundary")
	}
	if whole.Supports("any-boundary") {
		t.Fatal("a named boundary is undeclared when the tool declares only the whole invocation")
	}
	if (ToolResumeSpec{}).Supports("") {
		t.Fatal("unspecified spec must not support resume")
	}
}

func TestNegotiateToolResume(t *testing.T) {
	declared := resumeDeclaredTool{spec: ToolResumeSpec{Mode: ToolResumeModeCheckpoint, SafePoints: []string{"after-upload"}}}
	cases := []struct {
		name   string
		tool   Tool
		action *DynamicActionReference
		want   error
	}{
		{"no action", declared, nil, nil},
		{"not resumable", resumeUndeclaredTool{}, &DynamicActionReference{Token: "t", Kind: "k", RunID: "r", SessionID: "s", CallID: "c", Source: "src", Digest: "d"}, nil},
		{"declared whole", resumeDeclaredTool{spec: ToolResumeSpec{Mode: ToolResumeModeCheckpoint}}, &DynamicActionReference{Token: "t", Kind: "k", RunID: "r", SessionID: "s", CallID: "c", Source: "src", Digest: "d", Resumable: true}, nil},
		{"declared named", declared, &DynamicActionReference{Token: "t", Kind: "k", RunID: "r", SessionID: "s", CallID: "c", Source: "src", Digest: "d", Resumable: true, SafePoint: "after-upload", EffectKey: "effect-1"}, nil},
		{"undeclared", resumeUndeclaredTool{}, &DynamicActionReference{Token: "t", Kind: "k", RunID: "r", SessionID: "s", CallID: "c", Source: "src", Digest: "d", Resumable: true}, ErrToolResumeUnsupported},
		{"undeclared safe point", declared, &DynamicActionReference{Token: "t", Kind: "k", RunID: "r", SessionID: "s", CallID: "c", Source: "src", Digest: "d", Resumable: true, SafePoint: "after-index"}, ErrToolResumeUnsupported},
		{"invalid declaration", resumeDeclaredTool{spec: ToolResumeSpec{Mode: ToolResumeModeCheckpoint, SafePoints: []string{"bad point"}}}, &DynamicActionReference{Token: "t", Kind: "k", RunID: "r", SessionID: "s", CallID: "c", Source: "src", Digest: "d", Resumable: true}, ErrToolResumeDeclaration},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := NegotiateToolResume(tc.tool, ToolResult{PendingAction: tc.action})
			if tc.want == nil {
				if err != nil {
					t.Fatalf("NegotiateToolResume()=%v, want nil", err)
				}
				return
			}
			if !errors.Is(err, tc.want) {
				t.Fatalf("NegotiateToolResume()=%v, want %v", err, tc.want)
			}
		})
	}
}

func TestDynamicActionReferenceResumeFieldsBounded(t *testing.T) {
	base := DynamicActionReference{Token: "t", Kind: "k", RunID: "r", SessionID: "s", CallID: "c", Source: "src", Digest: "d", Resumable: true}
	withEffect := base
	withEffect.EffectKey = "effect-1"
	withEffect.SafePoint = "after-upload"
	if err := withEffect.Validate(); err != nil {
		t.Fatalf("Validate()=%v, want nil", err)
	}
	tooLong := base
	tooLong.SafePoint = strings.Repeat("x", ToolResumeMaxSafePointBytes+1)
	if err := tooLong.Validate(); err == nil {
		t.Fatal("oversized safe point must be rejected")
	}
	badKey := base
	badKey.EffectKey = "has space"
	if err := badKey.Validate(); err == nil {
		t.Fatal("effect key with whitespace must be rejected")
	}
	trimmed := withEffect.Normalized()
	if trimmed.SafePoint != "after-upload" || trimmed.EffectKey != "effect-1" {
		t.Fatalf("Normalized()=%#v", trimmed)
	}
}
