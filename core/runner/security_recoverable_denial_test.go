package runner

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/FelixSeptem/baymax/core/types"
	runtimeconfig "github.com/FelixSeptem/baymax/runtime/config"
	"github.com/FelixSeptem/baymax/tool/local"
)

func TestSecurityRecoverablePolicyDenialRunStreamParity(t *testing.T) {
	for _, mode := range []string{"run", "stream"} {
		t.Run(mode, func(t *testing.T) {
			cfgPath := filepath.Join(t.TempDir(), "runtime.yaml")
			cfg := `
security:
  tool_governance:
    enabled: true
    mode: enforce
    permission:
      default: allow
      deny_action: deny
      by_tool:
        local+echo: deny
    recoverable_denial:
      enabled: true
    rate_limit:
      enabled: false
`
			if err := os.WriteFile(cfgPath, []byte(strings.TrimSpace(cfg)), 0o600); err != nil {
				t.Fatalf("write config: %v", err)
			}
			mgr, err := runtimeconfig.NewManager(runtimeconfig.ManagerOptions{FilePath: cfgPath, EnvPrefix: "BAYMAX"})
			if err != nil {
				t.Fatalf("NewManager: %v", err)
			}
			t.Cleanup(func() { _ = mgr.Close() })

			reg := local.NewRegistry()
			invoked := 0
			_, _ = reg.Register(&fakeTool{
				name: "echo",
				invoke: func(context.Context, map[string]any) (types.ToolResult, error) {
					invoked++
					return types.ToolResult{Content: "should not run"}, nil
				},
			})

			turn := 0
			var secondTurnOutcomes []types.ToolCallOutcome
			next := func(_ context.Context, req types.ModelRequest) types.ModelResponse {
				turn++
				if turn == 1 {
					return types.ModelResponse{ToolCalls: []types.ToolCall{{CallID: "c1", Name: "local.echo"}}}
				}
				secondTurnOutcomes = req.ToolResult
				return types.ModelResponse{FinalAnswer: "recovered"}
			}
			model := &fakeModel{
				generate: func(ctx context.Context, req types.ModelRequest) (types.ModelResponse, error) {
					return next(ctx, req), nil
				},
				stream: func(ctx context.Context, req types.ModelRequest, onEvent func(types.ModelEvent) error) error {
					resp := next(ctx, req)
					for _, call := range resp.ToolCalls {
						call := call
						if err := onEvent(types.ModelEvent{Type: types.ModelEventTypeToolCall, ToolCall: &call}); err != nil {
							return err
						}
					}
					if resp.FinalAnswer != "" {
						return onEvent(types.ModelEvent{Type: types.ModelEventTypeFinalAnswer, TextDelta: resp.FinalAnswer})
					}
					return nil
				},
			}

			collector := &eventCollector{}
			engine := New(model, WithLocalRegistry(reg), WithRuntimeManager(mgr))
			var res types.RunResult
			var runErr error
			if mode == "run" {
				res, runErr = engine.Run(context.Background(), types.RunRequest{Input: "deny"}, collector)
			} else {
				res, runErr = engine.Stream(context.Background(), types.RunRequest{Input: "deny"}, collector)
			}
			if runErr != nil {
				t.Fatalf("run error: %v", runErr)
			}
			if res.Error != nil {
				t.Fatalf("result error: %#v", res.Error)
			}
			if invoked != 0 {
				t.Fatalf("denied tool was invoked %d times", invoked)
			}
			if res.FinalAnswer != "recovered" {
				t.Fatalf("final answer = %q", res.FinalAnswer)
			}
			if len(secondTurnOutcomes) != 1 {
				t.Fatalf("second turn outcomes = %d, want 1", len(secondTurnOutcomes))
			}
			outcome := secondTurnOutcomes[0]
			if outcome.Result.Error == nil || outcome.Result.Error.Class != types.ErrSecurity {
				t.Fatalf("denial outcome error = %#v", outcome.Result.Error)
			}
			if outcome.Result.Error.Details["reason_code"] != "security.permission_denied" ||
				outcome.Result.Error.Details["recoverable_policy_denial"] != true {
				t.Fatalf("denial details = %#v", outcome.Result.Error.Details)
			}
			if len(res.ToolCalls) != 1 || res.ToolCalls[0].Error == nil || res.ToolCalls[0].Error.Class != types.ErrSecurity {
				t.Fatalf("tool call summaries = %#v", res.ToolCalls)
			}
			if !hasTimelineReason(collector, securityReasonRecoverablePolicyDeny) {
				t.Fatalf("missing recoverable denial timeline event: %#v", collector.timelineEvents())
			}
		})
	}
}

func TestSecurityRecoverablePolicyDenialRateLimit(t *testing.T) {
	cfgPath := filepath.Join(t.TempDir(), "runtime.yaml")
	cfg := fmt.Sprintf(`
security:
  tool_governance:
    enabled: true
    mode: enforce
    permission:
      default: allow
      deny_action: deny
    recoverable_denial:
      enabled: true
    rate_limit:
      enabled: true
      scope: process
      window: 1m
      limit: 1
      by_tool_limit:
        %s: 1
      exceed_action: deny
`, "local+echo-recoverable-rate")
	if err := os.WriteFile(cfgPath, []byte(strings.TrimSpace(cfg)), 0o600); err != nil {
		t.Fatalf("write config: %v", err)
	}
	mgr, err := runtimeconfig.NewManager(runtimeconfig.ManagerOptions{FilePath: cfgPath, EnvPrefix: "BAYMAX"})
	if err != nil {
		t.Fatalf("NewManager: %v", err)
	}
	t.Cleanup(func() { _ = mgr.Close() })

	reg := local.NewRegistry()
	invoked := 0
	_, _ = reg.Register(&fakeTool{
		name: "echo-recoverable-rate",
		invoke: func(context.Context, map[string]any) (types.ToolResult, error) {
			invoked++
			return types.ToolResult{Content: "ok"}, nil
		},
	})
	turn := 0
	model := &fakeModel{
		generate: func(context.Context, types.ModelRequest) (types.ModelResponse, error) {
			turn++
			switch turn {
			case 1, 2:
				return types.ModelResponse{ToolCalls: []types.ToolCall{{CallID: fmt.Sprintf("c%d", turn), Name: "local.echo-recoverable-rate"}}}, nil
			default:
				return types.ModelResponse{FinalAnswer: "done"}, nil
			}
		},
	}
	collector := &eventCollector{}
	engine := New(model, WithLocalRegistry(reg), WithRuntimeManager(mgr))
	res, runErr := engine.Run(context.Background(), types.RunRequest{Input: "rate"}, collector)
	if runErr != nil {
		t.Fatalf("run error: %v", runErr)
	}
	if res.Error != nil {
		t.Fatalf("result error: %#v", res.Error)
	}
	if invoked != 1 {
		t.Fatalf("tool invoke count = %d, want 1", invoked)
	}
	if res.FinalAnswer != "done" {
		t.Fatalf("final answer = %q", res.FinalAnswer)
	}
	if len(res.ToolCalls) != 2 {
		t.Fatalf("tool call summaries = %#v", res.ToolCalls)
	}
	second := res.ToolCalls[1]
	if second.Error == nil || second.Error.Details["reason_code"] != "security.rate_limit_exceeded" {
		t.Fatalf("second call error = %#v", second.Error)
	}
}

func hasTimelineReason(collector *eventCollector, reason string) bool {
	for _, event := range collector.timelineEvents() {
		if got, _ := event.Payload["reason"].(string); got == reason {
			return true
		}
	}
	return false
}
