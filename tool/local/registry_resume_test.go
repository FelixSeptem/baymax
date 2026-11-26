package local

import (
	"context"
	"errors"
	"testing"

	"github.com/FelixSeptem/baymax/core/types"
)

// fakeTool opts into whole-invocation resume so existing fixtures keep their
// pause behavior. Tools that do not implement ResumeSpec stay non-resumable.
func (t *fakeTool) ResumeSpec() types.ToolResumeSpec {
	return types.ToolResumeSpec{Mode: types.ToolResumeModeCheckpoint}
}

type undeclaredResumeTool struct {
	name   string
	result types.ToolResult
}

func (t *undeclaredResumeTool) Name() string               { return t.name }
func (t *undeclaredResumeTool) Description() string        { return "undeclared" }
func (t *undeclaredResumeTool) JSONSchema() map[string]any { return nil }
func (t *undeclaredResumeTool) Invoke(context.Context, map[string]any) (types.ToolResult, error) {
	return t.result, nil
}

type namedResumeTool struct {
	name   string
	result types.ToolResult
}

func (t *namedResumeTool) Name() string               { return t.name }
func (t *namedResumeTool) Description() string        { return "named" }
func (t *namedResumeTool) JSONSchema() map[string]any { return nil }
func (t *namedResumeTool) Invoke(context.Context, map[string]any) (types.ToolResult, error) {
	return t.result, nil
}
func (t *namedResumeTool) ResumeSpec() types.ToolResumeSpec {
	return types.ToolResumeSpec{Mode: types.ToolResumeModeCheckpoint, SafePoints: []string{"after-upload"}}
}

func resumableResult(safePoint string) types.ToolResult {
	return types.ToolResult{PendingAction: &types.DynamicActionReference{
		Token: "token", Kind: "prepare", Resumable: true, RunID: "run", SessionID: "session",
		Iteration: 1, CallID: "call", Source: "test", Digest: "digest", SafePoint: safePoint, EffectKey: "effect-1",
	}}
}

func TestDispatchAdmitsDeclaredResume(t *testing.T) {
	reg := NewRegistry()
	name, err := reg.Register(&namedResumeTool{name: "pause", result: resumableResult("after-upload")})
	if err != nil {
		t.Fatal(err)
	}
	outcomes, err := NewDispatcher(reg).Dispatch(context.Background(), []types.ToolCall{{CallID: "c1", Name: name}}, DispatchConfig{MaxCalls: 1, Concurrency: 1})
	if err != nil {
		t.Fatal(err)
	}
	if outcomes[0].Result.Error != nil || outcomes[0].Result.PendingAction == nil {
		t.Fatalf("declared resume not admitted: %#v err=%v", outcomes[0].Result, outcomes[0].Result.Error)
	}
}

func TestDispatchFailsClosedOnUndeclaredResume(t *testing.T) {
	reg := NewRegistry()
	tool := &undeclaredResumeTool{name: "pause", result: resumableResult("")}
	name, err := reg.Register(tool)
	if err != nil {
		t.Fatal(err)
	}
	outcomes, err := NewDispatcher(reg).Dispatch(context.Background(), []types.ToolCall{{CallID: "c1", Name: name}}, DispatchConfig{MaxCalls: 1, Concurrency: 1})
	if err != nil {
		t.Fatal(err)
	}
	assertResumeUnsupported(t, outcomes[0])
}

func TestDispatchFailsClosedOnUndeclaredSafePoint(t *testing.T) {
	reg := NewRegistry()
	tool := &namedResumeTool{name: "pause", result: resumableResult("after-index")}
	name, err := reg.Register(tool)
	if err != nil {
		t.Fatal(err)
	}
	outcomes, err := NewDispatcher(reg).Dispatch(context.Background(), []types.ToolCall{{CallID: "c1", Name: name}}, DispatchConfig{MaxCalls: 1, Concurrency: 1})
	if err != nil {
		t.Fatal(err)
	}
	assertResumeUnsupported(t, outcomes[0])
}

func TestDispatchKeepsNonResumablePendingAction(t *testing.T) {
	reg := NewRegistry()
	tool := &undeclaredResumeTool{name: "pause", result: types.ToolResult{PendingAction: &types.DynamicActionReference{
		Token: "token", Kind: "prepare", RunID: "run", SessionID: "session", Iteration: 1, CallID: "call", Source: "test", Digest: "digest",
	}}}
	name, err := reg.Register(tool)
	if err != nil {
		t.Fatal(err)
	}
	outcomes, err := NewDispatcher(reg).Dispatch(context.Background(), []types.ToolCall{{CallID: "c1", Name: name}}, DispatchConfig{MaxCalls: 1, Concurrency: 1})
	if err != nil {
		t.Fatal(err)
	}
	if outcomes[0].Result.Error != nil || outcomes[0].Result.PendingAction == nil {
		t.Fatalf("non-resumable pending action must pass through: %#v", outcomes[0].Result)
	}
}

func assertResumeUnsupported(t *testing.T, outcome types.ToolCallOutcome) {
	t.Helper()
	if outcome.Result.PendingAction != nil {
		t.Fatalf("fail-closed outcome must not carry a pending action: %#v", outcome.Result.PendingAction)
	}
	if outcome.Result.Error == nil {
		t.Fatal("fail-closed outcome must carry an error")
	}
	if got := outcome.Result.Error.Details["reason_code"]; got != types.ToolResumeReasonUnsupported {
		t.Fatalf("reason_code=%#v, want %q", got, types.ToolResumeReasonUnsupported)
	}
	if !errors.Is(types.ErrToolResumeUnsupported, types.ErrToolResumeUnsupported) {
		t.Fatal("sentinel must be comparable")
	}
}