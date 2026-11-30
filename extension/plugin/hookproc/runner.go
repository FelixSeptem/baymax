// Package hookproc runs out-of-process plugin hooks with bounded I/O.
package hookproc

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"sync"
	"time"

	"github.com/FelixSeptem/baymax/extension"
)

const (
	ProfileV1 = "plugin_hook_process.v1"

	DecisionAllow  = "allow"
	DecisionDeny   = "deny"
	DecisionModify = "modify"
)

const (
	DefaultTimeout        = 2 * time.Second
	MaxTimeout            = 30 * time.Second
	DefaultMaxOutputBytes = 64 << 10
	MaxMaxOutputBytes     = 1 << 20
)

const (
	reasonInvalidResponse = "plugin.invalid_response"
	reasonOutputOverflow  = "plugin.output_overflow"
)

const maxStderrBytes = 4 << 10

// Config configures one hook process profile.
type Config struct {
	Argv           []string
	Env            []string
	Timeout        time.Duration
	FailurePolicy  extension.FailurePolicy
	MaxOutputBytes int
}

// Request is the single-line JSON payload written to the hook process stdin.
type Request struct {
	Plugin    string         `json:"plugin"`
	Hook      string         `json:"hook"`
	Phase     string         `json:"phase"`
	RunID     string         `json:"run_id,omitempty"`
	Iteration int            `json:"iteration,omitempty"`
	Stream    bool           `json:"stream,omitempty"`
	Payload   map[string]any `json:"payload,omitempty"`
}

// Response is the hook process decision.
type Response struct {
	Decision string `json:"decision"`
	Output   string `json:"output,omitempty"`
	Reason   string `json:"reason,omitempty"`
}

// Runner owns one validated hook process configuration.
type Runner struct {
	cfg Config
}

// CallError reports a non-succeeded hook execution outcome.
type CallError struct {
	Outcome extension.ExecutionOutcome
	Reason  string
}

func (e *CallError) Error() string {
	if e == nil {
		return "plugin hook call failed"
	}
	return fmt.Sprintf("plugin hook call: outcome=%s reason=%s", e.Outcome, e.Reason)
}

type contractError struct {
	code  string
	field string
	msg   string
}

func (e *contractError) Error() string {
	return fmt.Sprintf("[%s] %s: %s", e.code, e.field, e.msg)
}

type cappedWriter struct {
	buf      bytes.Buffer
	limit    int
	overflow bool
}

func (w *cappedWriter) Write(p []byte) (int, error) {
	remaining := w.limit - w.buf.Len()
	if remaining <= 0 {
		w.overflow = true
		return len(p), nil
	}
	if len(p) > remaining {
		_, _ = w.buf.Write(p[:remaining])
		w.overflow = true
		return len(p), nil
	}
	_, _ = w.buf.Write(p)
	return len(p), nil
}

// NewRunner validates and normalizes a hook process configuration.
func NewRunner(cfg Config) (*Runner, error) {
	if len(cfg.Argv) == 0 {
		return nil, &contractError{code: "plugin.missing_field", field: "argv", msg: "argv must not be empty"}
	}
	argv := make([]string, 0, len(cfg.Argv))
	for i, arg := range cfg.Argv {
		field := fmt.Sprintf("argv[%d]", i)
		if arg == "" {
			return nil, &contractError{code: "plugin.missing_field", field: field, msg: "argv entry must not be empty"}
		}
		if strings.IndexByte(arg, 0) >= 0 {
			return nil, &contractError{code: "plugin.invalid_field", field: field, msg: "argv entry contains a NUL byte"}
		}
		argv = append(argv, arg)
	}
	env := make([]string, 0, len(cfg.Env))
	for i, entry := range cfg.Env {
		if !strings.Contains(entry, "=") {
			return nil, &contractError{code: "plugin.invalid_field", field: fmt.Sprintf("env[%d]", i), msg: "env entry must use KEY=VALUE form"}
		}
		env = append(env, entry)
	}
	timeout := cfg.Timeout
	if timeout <= 0 {
		timeout = DefaultTimeout
	}
	if timeout > MaxTimeout {
		return nil, &contractError{code: "plugin.invalid_field", field: "timeout", msg: "timeout exceeds maximum"}
	}
	maxOutput := cfg.MaxOutputBytes
	if maxOutput <= 0 {
		maxOutput = DefaultMaxOutputBytes
	}
	if maxOutput > MaxMaxOutputBytes {
		return nil, &contractError{code: "plugin.invalid_field", field: "max_output_bytes", msg: "max output bytes exceeds maximum"}
	}
	policy := cfg.FailurePolicy
	if policy == "" {
		policy = extension.FailurePolicyDeny
	}
	switch policy {
	case extension.FailurePolicySkip, extension.FailurePolicyDeny, extension.FailurePolicyDegrade:
	default:
		return nil, &contractError{code: "plugin.invalid_field", field: "failure_policy", msg: "failure policy must be skip, deny or degrade"}
	}
	return &Runner{cfg: Config{
		Argv:           argv,
		Env:            env,
		Timeout:        timeout,
		FailurePolicy:  policy,
		MaxOutputBytes: maxOutput,
	}}, nil
}

// Call runs one hook process invocation without retries.
func (r *Runner) Call(ctx context.Context, req Request) (Response, error) {
	fields := []struct {
		name  string
		value string
	}{
		{"plugin", req.Plugin}, {"hook", req.Hook}, {"phase", req.Phase},
	}
	for _, field := range fields {
		if field.value == "" {
			return Response{}, &contractError{code: "plugin.missing_field", field: field.name, msg: "required field is missing"}
		}
		if len(field.value) > 128 {
			return Response{}, &contractError{code: "plugin.invalid_field", field: field.name, msg: "field exceeds byte bound"}
		}
	}
	payload, err := json.Marshal(req)
	if err != nil {
		return Response{}, &contractError{code: "plugin.invalid_field", field: "request", msg: "request is not encodable"}
	}
	var (
		mu            sync.Mutex
		failureReason string
	)
	action := func(ctx context.Context) (any, error) {
		response, reason, err := r.invoke(ctx, payload)
		if reason != "" {
			mu.Lock()
			failureReason = reason
			mu.Unlock()
		}
		if err != nil {
			return nil, err
		}
		return response, nil
	}
	result := extension.Execute(ctx, extension.ExecutionOptions{
		Timeout:       r.cfg.Timeout,
		FailurePolicy: r.cfg.FailurePolicy,
	}, action)
	if result.Outcome != extension.ExecutionSucceeded {
		mu.Lock()
		reason := failureReason
		mu.Unlock()
		if reason == "" {
			reason = result.Reason
		}
		return Response{}, &CallError{Outcome: result.Outcome, Reason: reason}
	}
	response, ok := result.Value.(Response)
	if !ok {
		return Response{}, &CallError{Outcome: extension.ExecutionDenied, Reason: reasonInvalidResponse}
	}
	return response, nil
}

func (r *Runner) invoke(ctx context.Context, payload []byte) (Response, string, error) {
	cmd := exec.CommandContext(ctx, r.cfg.Argv[0], r.cfg.Argv[1:]...)
	cmd.Env = append(os.Environ(), r.cfg.Env...)
	cmd.Stdin = bytes.NewReader(append(payload, '\n'))
	stdout := &cappedWriter{limit: r.cfg.MaxOutputBytes + 1}
	stderr := &cappedWriter{limit: maxStderrBytes}
	cmd.Stdout = stdout
	cmd.Stderr = stderr
	if err := cmd.Run(); err != nil {
		if ctx.Err() != nil {
			return Response{}, "", ctx.Err()
		}
		return Response{}, "", err
	}
	if stdout.overflow || stdout.buf.Len() > r.cfg.MaxOutputBytes {
		return Response{}, reasonOutputOverflow, fmt.Errorf("hook output exceeded %d bytes", r.cfg.MaxOutputBytes)
	}
	lines := make([]string, 0, 2)
	for _, line := range strings.Split(stdout.buf.String(), "\n") {
		if strings.TrimSpace(line) != "" {
			lines = append(lines, line)
		}
	}
	if len(lines) != 1 {
		return Response{}, reasonInvalidResponse, fmt.Errorf("hook output must contain exactly one non-empty line")
	}
	var response Response
	if err := json.Unmarshal([]byte(strings.TrimSpace(lines[0])), &response); err != nil {
		return Response{}, reasonInvalidResponse, err
	}
	switch response.Decision {
	case DecisionAllow, DecisionDeny, DecisionModify:
	default:
		return Response{}, reasonInvalidResponse, fmt.Errorf("hook decision is not recognized")
	}
	if len(response.Output) > r.cfg.MaxOutputBytes {
		return Response{}, reasonInvalidResponse, fmt.Errorf("hook output field exceeded %d bytes", r.cfg.MaxOutputBytes)
	}
	return response, "", nil
}
