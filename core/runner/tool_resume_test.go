package runner

import (
	"context"
	"testing"

	"github.com/FelixSeptem/baymax/core/types"
	"github.com/FelixSeptem/baymax/tool/local"
)

// fakeTool opts into whole-invocation resume so existing pause fixtures keep
// their behavior under capability negotiation.
func (t *fakeTool) ResumeSpec() types.ToolResumeSpec {
	return types.ToolResumeSpec{Mode: types.ToolResumeModeCheckpoint}
}

type undeclaredPauseTool struct{}

func (undeclaredPauseTool) Name() string               { return "pause" }
func (undeclaredPauseTool) Description() string        { return "undeclared" }
func (undeclaredPauseTool) JSONSchema() map[string]any { return nil }
func (undeclaredPauseTool) Invoke(context.Context, map[string]any) (types.ToolResult, error) {
	return types.ToolResult{PendingAction: &types.DynamicActionReference{
		Token: "token", Kind: "prepare", Resumable: true, RunID: "run-undeclared", SessionID: "session-undeclared",
		Iteration: 1, CallID: "call-1", Source: "test", Digest: "digest",
	}}, nil
}

func TestUndeclaredToolResumeFailsClosedWithoutPausing(t *testing.T) {
	reg := local.NewRegistry()
	name, err := reg.Register(undeclaredPauseTool{})
	if err != nil {
		t.Fatal(err)
	}
	model := &fakeModel{generate: func(_ context.Context, req types.ModelRequest) (types.ModelResponse, error) {
		if len(req.ToolResult) == 0 {
			return types.ModelResponse{ToolCalls: []types.ToolCall{{CallID: "call-1", Name: name}}}, nil
		}
		outcome := req.ToolResult[0].Result
		if outcome.PendingAction != nil {
			t.Fatalf("undeclared resume surfaced a pending action: %#v", outcome.PendingAction)
		}
		if outcome.Error == nil || outcome.Error.Details["reason_code"] != types.ToolResumeReasonUnsupported {
			t.Fatalf("undeclared resume did not fail closed: %#v", outcome.Error)
		}
		return types.ModelResponse{FinalAnswer: "recovered"}, nil
	}}
	result, err := New(model, WithLocalRegistry(reg)).Run(context.Background(), types.RunRequest{
		RunID: "run-undeclared", SessionID: "session-undeclared", Input: "x",
	}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if result.TerminalOutcome != nil && result.TerminalOutcome.State == types.RunStateInputRequired {
		t.Fatal("run paused on an undeclared resumable tool")
	}
	if len(result.ToolCalls) != 1 {
		t.Fatalf("expected one tool outcome, got %#v", result.ToolCalls)
	}
}
