package assembler

import (
	"context"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/FelixSeptem/baymax/core/types"
	runtimeconfig "github.com/FelixSeptem/baymax/runtime/config"
)

// auditMessages builds a message set that models the three things compaction must
// treat differently: a plan-notebook carrier, a protected runtime decision, and
// ordinary long content eligible for squashing.
func auditMessages() (string, string, string, []types.Message) {
	planContent := `plan_notebook: {"plan_id":"react-plan","version":3,"status":"active"}`
	protectedContent := "critical: runtime decision must stay immutable"
	longContent := strings.Repeat("long trivial content ", 100)
	return planContent, protectedContent, longContent, []types.Message{
		{Role: "system", Content: planContent},
		{Role: "user", Content: protectedContent},
		{Role: "user", Content: longContent},
	}
}

func auditConfig(t *testing.T) runtimeconfig.ContextAssemblerConfig {
	t.Helper()
	cfg := runtimeconfig.DefaultConfig().ContextAssembler
	cfg.JournalPath = filepath.Join(t.TempDir(), "journal.jsonl")
	stageTwoConfigPointerForTest(t, &cfg).Enabled = false
	pressure := stageThreeConfigPointerForTest(t, &cfg)
	pressure.Enabled = true
	pressure.MaxContextTokens = 100000
	pressure.PercentThresholds = runtimeconfig.ContextAssemblerCA3Thresholds{
		Safe: 1, Comfort: 2, Warning: 3, Danger: 99, Emergency: 99,
	}
	pressure.AbsoluteThresholds = runtimeconfig.ContextAssemblerCA3Thresholds{
		Safe: 10, Comfort: 20, Warning: 30, Danger: 10000, Emergency: 20000,
	}
	pressure.Squash.Enabled = true
	pressure.Squash.MaxContentRunes = 320
	return cfg
}

func TestCompactionRetainsSystemAndProtectedMessages(t *testing.T) {
	cfg := auditConfig(t)
	stageThreeConfigPointerForTest(t, &cfg).Compaction.Mode = "truncate"
	planContent, protectedContent, _, msgs := auditMessages()
	input := "keep input as-is"
	toolResults := []types.ToolCallOutcome{{
		CallID: "call-1",
		Name:   "search",
		Result: types.ToolResult{Content: strings.Repeat("tool output ", 50)},
	}}

	a := New(func() runtimeconfig.ContextAssemblerConfig { return cfg })
	outReq, result, err := a.Assemble(context.Background(), types.ContextAssembleRequest{
		RunID:         "run-compaction-retention-truncate",
		SessionID:     "session-compaction-retention",
		PrefixVersion: semanticPrefixVersion,
		Input:         input,
		Messages:      msgs,
		ToolResult:    toolResults,
	}, types.ModelRequest{
		RunID:      "run-compaction-retention-truncate",
		Input:      input,
		Messages:   msgs,
		ToolResult: toolResults,
	})
	if err != nil {
		t.Fatalf("Assemble failed: %v", err)
	}
	if result.Stage.PressureZone != string(pressureZoneWarning) {
		t.Fatalf("pressure zone = %q, want warning", result.Stage.PressureZone)
	}
	if result.Stage.CompactionMode != "truncate" {
		t.Fatalf("compaction mode = %q, want truncate", result.Stage.CompactionMode)
	}
	if len(outReq.Messages) != len(msgs) {
		t.Fatalf("compaction changed message count: got %d, want %d", len(outReq.Messages), len(msgs))
	}
	if outReq.Messages[0].Content != planContent {
		t.Fatalf("system plan-notebook message was rewritten: %q", outReq.Messages[0].Content)
	}
	if outReq.Messages[1].Content != protectedContent {
		t.Fatalf("protected message was rewritten: %q", outReq.Messages[1].Content)
	}
	if !strings.HasSuffix(outReq.Messages[2].Content, "...[squashed]") {
		t.Fatalf("eligible long message should be squashed, got: %q", outReq.Messages[2].Content)
	}
	if outReq.Input != input {
		t.Fatalf("compaction rewrote model input: %q", outReq.Input)
	}
	if !reflect.DeepEqual(outReq.ToolResult, toolResults) {
		t.Fatalf("compaction rewrote tool results: %#v", outReq.ToolResult)
	}
}

func TestSemanticCompactionSkipsSystemAndProtectedMessages(t *testing.T) {
	cfg := auditConfig(t)
	stageThreeConfigPointerForTest(t, &cfg).Compaction.Mode = "semantic"
	planContent, protectedContent, _, msgs := auditMessages()
	input := "keep input as-is"
	toolResults := []types.ToolCallOutcome{{
		CallID: "call-1",
		Name:   "search",
		Result: types.ToolResult{Content: strings.Repeat("tool output ", 50)},
	}}

	generateCalls := 0
	prompts := make([]string, 0, 1)
	client := modelClientFunc{
		generate: func(_ context.Context, req types.ModelRequest) (types.ModelResponse, error) {
			generateCalls++
			prompts = append(prompts, req.Input)
			return types.ModelResponse{FinalAnswer: "semantic-summary"}, nil
		},
	}

	a := New(func() runtimeconfig.ContextAssemblerConfig { return cfg })
	outReq, result, err := a.Assemble(context.Background(), types.ContextAssembleRequest{
		RunID:         "run-compaction-retention-semantic",
		SessionID:     "session-compaction-retention",
		PrefixVersion: semanticPrefixVersion,
		Input:         input,
		Messages:      msgs,
		ToolResult:    toolResults,
		ModelClient:   client,
	}, types.ModelRequest{
		RunID:      "run-compaction-retention-semantic",
		Input:      input,
		Messages:   msgs,
		ToolResult: toolResults,
	})
	if err != nil {
		t.Fatalf("Assemble failed: %v", err)
	}
	if result.Stage.PressureZone != string(pressureZoneWarning) {
		t.Fatalf("pressure zone = %q, want warning", result.Stage.PressureZone)
	}
	if result.Stage.CompactionMode != "semantic" {
		t.Fatalf("compaction mode = %q, want semantic", result.Stage.CompactionMode)
	}
	if generateCalls != 1 {
		t.Fatalf("semantic compaction calls = %d, want 1 (system/protected must be skipped)", generateCalls)
	}
	for _, prompt := range prompts {
		if strings.Contains(prompt, planContent) || strings.Contains(prompt, protectedContent) {
			t.Fatalf("system/protected content leaked into semantic prompt: %q", prompt)
		}
	}
	if len(outReq.Messages) != len(msgs) {
		t.Fatalf("compaction changed message count: got %d, want %d", len(outReq.Messages), len(msgs))
	}
	if outReq.Messages[0].Content != planContent {
		t.Fatalf("system plan-notebook message was rewritten: %q", outReq.Messages[0].Content)
	}
	if outReq.Messages[1].Content != protectedContent {
		t.Fatalf("protected message was rewritten: %q", outReq.Messages[1].Content)
	}
	if !strings.Contains(outReq.Messages[2].Content, "semantic-summary") {
		t.Fatalf("eligible long message should be summarized, got: %q", outReq.Messages[2].Content)
	}
	if !reflect.DeepEqual(outReq.ToolResult, toolResults) {
		t.Fatalf("compaction rewrote tool results: %#v", outReq.ToolResult)
	}
}
