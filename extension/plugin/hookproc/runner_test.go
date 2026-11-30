package hookproc

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/FelixSeptem/baymax/extension"
)

func TestHelperProcess(t *testing.T) {
	if os.Getenv("GO_WANT_PLUGIN_HOOK") != "1" {
		return
	}
	_, _ = bufio.NewReader(os.Stdin).ReadString('\n')
	switch os.Getenv("PLUGIN_HOOK_MODE") {
	case "allow":
		fmt.Println(`{"decision":"allow"}`)
	case "deny":
		fmt.Println(`{"decision":"deny","reason":"blocked"}`)
	case "modify":
		fmt.Println(`{"decision":"modify","output":"patched","reason":"tweak"}`)
	case "invalid_json":
		fmt.Println("not-json")
	case "unknown_decision":
		fmt.Println(`{"decision":"maybe"}`)
	case "nonzero":
		fmt.Fprintln(os.Stderr, "boom")
		os.Exit(1)
	case "overflow":
		fmt.Println(`{"decision":"allow","output":"` + strings.Repeat("x", 128) + `"}`)
	case "slow":
		time.Sleep(2 * time.Second)
		fmt.Println(`{"decision":"allow"}`)
	}
	os.Exit(0)
}

func newTestRunner(t *testing.T, mode string, mutate func(*Config)) *Runner {
	t.Helper()
	cfg := Config{
		Argv: []string{os.Args[0], "-test.run=TestHelperProcess", "--"},
		Env:  []string{"GO_WANT_PLUGIN_HOOK=1", "PLUGIN_HOOK_MODE=" + mode},
	}
	if mutate != nil {
		mutate(&cfg)
	}
	runner, err := NewRunner(cfg)
	if err != nil {
		t.Fatalf("NewRunner() error = %v", err)
	}
	return runner
}

func testRequest() Request {
	return Request{Plugin: "demo", Hook: "audit", Phase: "pre"}
}

func call(t *testing.T, runner *Runner) error {
	t.Helper()
	_, err := runner.Call(context.Background(), testRequest())
	return err
}

func requireCallError(t *testing.T, err error, reason string) *CallError {
	t.Helper()
	var callErr *CallError
	if !errors.As(err, &callErr) {
		t.Fatalf("error = %v, want *CallError", err)
	}
	if callErr.Reason != reason {
		t.Fatalf("reason = %q, want %q", callErr.Reason, reason)
	}
	return callErr
}

func TestCallAllow(t *testing.T) {
	runner := newTestRunner(t, "allow", nil)
	response, err := runner.Call(context.Background(), testRequest())
	if err != nil {
		t.Fatalf("Call() error = %v", err)
	}
	if response.Decision != DecisionAllow {
		t.Fatalf("decision = %q", response.Decision)
	}
}

func TestCallDeny(t *testing.T) {
	runner := newTestRunner(t, "deny", nil)
	response, err := runner.Call(context.Background(), testRequest())
	if err != nil {
		t.Fatalf("Call() error = %v", err)
	}
	if response.Decision != DecisionDeny || response.Reason != "blocked" {
		t.Fatalf("response = %+v", response)
	}
}

func TestCallModify(t *testing.T) {
	runner := newTestRunner(t, "modify", nil)
	response, err := runner.Call(context.Background(), testRequest())
	if err != nil {
		t.Fatalf("Call() error = %v", err)
	}
	if response.Decision != DecisionModify || response.Output != "patched" || response.Reason != "tweak" {
		t.Fatalf("response = %+v", response)
	}
}

func TestCallInvalidJSON(t *testing.T) {
	runner := newTestRunner(t, "invalid_json", nil)
	response, err := runner.Call(context.Background(), testRequest())
	_ = requireCallError(t, err, reasonInvalidResponse)
	if response != (Response{}) {
		t.Fatalf("response should be zero value: %+v", response)
	}
}

func TestCallUnknownDecision(t *testing.T) {
	runner := newTestRunner(t, "unknown_decision", nil)
	_ = requireCallError(t, call(t, runner), reasonInvalidResponse)
}

func TestCallNonZeroExit(t *testing.T) {
	runner := newTestRunner(t, "nonzero", nil)
	callErr := requireCallError(t, call(t, runner), extension.ReasonExecutionFailed)
	if callErr.Outcome != extension.ExecutionDenied {
		t.Fatalf("outcome = %q", callErr.Outcome)
	}
}

func TestCallOutputOverflow(t *testing.T) {
	runner := newTestRunner(t, "overflow", func(cfg *Config) {
		cfg.MaxOutputBytes = 16
	})
	_ = requireCallError(t, call(t, runner), reasonOutputOverflow)
}

func TestCallTimeout(t *testing.T) {
	runner := newTestRunner(t, "slow", func(cfg *Config) {
		cfg.Timeout = 50 * time.Millisecond
	})
	_ = requireCallError(t, call(t, runner), extension.ReasonTimeout)
}

func TestNewRunnerArgvEmpty(t *testing.T) {
	_, err := NewRunner(Config{})
	if err == nil || !strings.Contains(err.Error(), "plugin.missing_field") {
		t.Fatalf("error = %v", err)
	}
}

func TestNewRunnerInvalidConfig(t *testing.T) {
	cases := []Config{
		{Argv: []string{""}},
		{Argv: []string{"hook", "bad\x00arg"}},
		{Argv: []string{"hook"}, Env: []string{"NOEQUALS"}},
		{Argv: []string{"hook"}, Timeout: MaxTimeout + time.Second},
		{Argv: []string{"hook"}, MaxOutputBytes: MaxMaxOutputBytes + 1},
		{Argv: []string{"hook"}, FailurePolicy: "abort"},
	}
	for i, cfg := range cases {
		if _, err := NewRunner(cfg); err == nil || !strings.Contains(err.Error(), "plugin.") {
			t.Fatalf("case %d: error = %v", i, err)
		}
	}
}

func TestCallMissingField(t *testing.T) {
	runner := newTestRunner(t, "allow", nil)
	if _, err := runner.Call(context.Background(), Request{Hook: "audit", Phase: "pre"}); err == nil ||
		!strings.Contains(err.Error(), "plugin.missing_field") {
		t.Fatalf("error = %v", err)
	}
}

func TestCallInvalidFieldLength(t *testing.T) {
	runner := newTestRunner(t, "allow", nil)
	req := testRequest()
	req.Plugin = strings.Repeat("p", 129)
	if _, err := runner.Call(context.Background(), req); err == nil ||
		!strings.Contains(err.Error(), "plugin.invalid_field") {
		t.Fatalf("error = %v", err)
	}
}
