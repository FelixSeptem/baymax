// Package proactivedriver runs one bounded host-side loop that turns planned
// wakeups into admissions and executions. It owns no queue, scheduler, retry
// state machine or terminal state: admission remains with the host's existing
// admission path and execution remains with the existing runner entry.
//
// The driver is deliberately single-worker and process-local. The ledger and
// budget are narrow ports so a host can inject a durable implementation; the
// built-in memory ledger only provides at-most-once admission attempts for one
// process. A duplicate or previously failed key is never re-admitted.
package proactivedriver

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"
	"unicode"

	"github.com/FelixSeptem/baymax/orchestration/wakeuprouting"
)

const (
	MaxIdempotencyKeyBytes = 256
	MaxSessionIDBytes      = 256
)

var (
	// ErrInvalidDriver means a required port or config value is missing.
	ErrInvalidDriver = errors.New("proactive driver: invalid driver")
	// ErrInvalidIntent means the planner returned an intent that cannot be
	// idempotently admitted.
	ErrInvalidIntent = errors.New("proactive driver: invalid intent")
	// ErrInvalidAdmissionOutcome means the admission port returned a value
	// outside the bounded vocabulary.
	ErrInvalidAdmissionOutcome = errors.New("proactive driver: invalid admission outcome")
	// ErrBudgetExhausted means the process-local run budget for the current
	// window is used up; no trigger is consumed.
	ErrBudgetExhausted = errors.New("proactive driver: budget exhausted")
)

// AdmitOutcome is the bounded admission vocabulary the host projects from its
// existing admission path (for example AdmitHostPlan or runtime input
// admission). The driver never invents admission semantics.
type AdmitOutcome string

const (
	AdmitAdmitted  AdmitOutcome = "admitted"
	AdmitDuplicate AdmitOutcome = "duplicate"
	AdmitRejected  AdmitOutcome = "rejected"
)

// Planner is satisfied by wakeuprouting.Router. It must remain read-only.
type Planner interface {
	Plan(context.Context, wakeuprouting.Event) (wakeuprouting.AdmissionIntent, error)
}

// Triggers yields bounded events. Next blocks or returns ok=false when idle.
type Triggers interface {
	Next(context.Context) (wakeuprouting.Event, bool, error)
}

// Admission submits the intent through the host's existing admission owner.
type Admission interface {
	Admit(context.Context, wakeuprouting.AdmissionIntent) (AdmitOutcome, error)
}

// Executor executes an admitted intent through the host's existing runner
// entry. It must not be called for duplicate or rejected admissions.
type Executor interface {
	Execute(context.Context, wakeuprouting.AdmissionIntent) error
}

// LedgerState is the bounded per-key state kept by the driver's ledger.
type LedgerState string

const (
	LedgerPending   LedgerState = "pending"
	LedgerSucceeded LedgerState = "succeeded"
	LedgerFailed    LedgerState = "failed"
)

// BeginResult reports whether the key is fresh. A non-fresh key must not be
// admitted again.
type BeginResult struct {
	State LedgerState
	Fresh bool
}

// Ledger records one admission attempt per idempotency key. A host that needs
// cross-process or restart guarantees injects a durable implementation; the
// driver itself never claims exactly-once delivery.
type Ledger interface {
	Begin(ctx context.Context, key string, now time.Time) (BeginResult, error)
	Finish(ctx context.Context, key string, state LedgerState, reason string) error
}

// Config bounds one driver instance. MaxRunsPerWindow <= 0 disables the
// process-local budget; Window defaults to one hour.
type Config struct {
	MaxRunsPerWindow int
	Window           time.Duration
	Now              func() time.Time
}

// StepOutcome is the bounded result of one Step call.
type StepOutcome string

const (
	StepIdle      StepOutcome = "idle"
	StepDuplicate StepOutcome = "duplicate"
	StepSkipped   StepOutcome = "skipped"
	StepExecuted  StepOutcome = "executed"
	StepRejected  StepOutcome = "rejected"
)

// StepResult is a detached projection of one Step call.
type StepResult struct {
	Processed      bool
	Outcome        StepOutcome
	EventID        string
	SessionID      string
	InstanceID     string
	IdempotencyKey string
	Reason         string
}

// Stats reports process-local counters for diagnostics and examples.
type Stats struct {
	Admissions  int
	Executions  int
	Duplicates  int
	Rejections  int
	BudgetRuns  int
	WindowStart time.Time
}

// Driver runs one bounded proactive loop. Step is not safe for concurrent use.
type Driver struct {
	triggers  Triggers
	planner   Planner
	admission Admission
	executor  Executor
	ledger    Ledger
	maxRuns   int
	window    time.Duration
	now       func() time.Time

	mu          sync.Mutex
	windowStart time.Time
	windowRuns  int
	stats       Stats
}

// New validates the ports and returns a driver. No goroutine is started; the
// host calls Run or Step on its own schedule.
func New(triggers Triggers, planner Planner, admission Admission, executor Executor, ledger Ledger, cfg Config) (*Driver, error) {
	if triggers == nil || planner == nil || admission == nil || executor == nil || ledger == nil {
		return nil, fmt.Errorf("%w: triggers, planner, admission, executor and ledger are required", ErrInvalidDriver)
	}
	if cfg.MaxRunsPerWindow < 0 {
		return nil, fmt.Errorf("%w: max runs per window must be >= 0", ErrInvalidDriver)
	}
	window := cfg.Window
	if window <= 0 {
		window = time.Hour
	}
	now := cfg.Now
	if now == nil {
		now = func() time.Time { return time.Now().UTC() }
	}
	return &Driver{
		triggers: triggers, planner: planner, admission: admission, executor: executor, ledger: ledger,
		maxRuns: cfg.MaxRunsPerWindow, window: window, now: now,
	}, nil
}

// Step consumes at most one trigger and drives it through plan, admission and
// execution. A planner or transport error leaves the ledger untouched so the
// host can retry the same trigger; once a key is claimed it is never re-admitted
// in this process.
func (d *Driver) Step(ctx context.Context) (StepResult, error) {
	if d == nil {
		return StepResult{}, ErrInvalidDriver
	}
	if err := ctx.Err(); err != nil {
		return StepResult{}, err
	}
	if d.budgetExhausted(d.now()) {
		return StepResult{}, ErrBudgetExhausted
	}
	event, ok, err := d.triggers.Next(ctx)
	if err != nil {
		return StepResult{}, err
	}
	if !ok {
		return StepResult{Outcome: StepIdle}, nil
	}
	intent, err := d.planner.Plan(ctx, event)
	if err != nil {
		return StepResult{EventID: event.EventID, SessionID: event.Key.SessionID}, err
	}
	if err := validateIntent(intent); err != nil {
		return StepResult{EventID: event.EventID, SessionID: intent.SessionID}, err
	}
	now := d.now()
	begin, err := d.ledger.Begin(ctx, intent.IdempotencyKey, now)
	if err != nil {
		return StepResult{EventID: event.EventID, SessionID: intent.SessionID, IdempotencyKey: intent.IdempotencyKey}, err
	}
	if !begin.Fresh {
		d.record(StepDuplicate, string(begin.State))
		return StepResult{
			Outcome: StepDuplicate, EventID: event.EventID, SessionID: intent.SessionID,
			InstanceID: intent.InstanceID, IdempotencyKey: intent.IdempotencyKey, Reason: string(begin.State),
		}, nil
	}
	d.consumeBudget(now)

	outcome, err := d.admission.Admit(ctx, intent)
	if err != nil {
		_ = d.ledger.Finish(context.WithoutCancel(ctx), intent.IdempotencyKey, LedgerFailed, "admission_error")
		return StepResult{EventID: event.EventID, SessionID: intent.SessionID, IdempotencyKey: intent.IdempotencyKey}, err
	}
	switch outcome {
	case AdmitRejected:
		_ = d.ledger.Finish(context.WithoutCancel(ctx), intent.IdempotencyKey, LedgerFailed, "admission_rejected")
		d.record(StepRejected, "")
		return StepResult{
			Outcome: StepRejected, Processed: true, EventID: event.EventID, SessionID: intent.SessionID,
			InstanceID: intent.InstanceID, IdempotencyKey: intent.IdempotencyKey, Reason: "admission_rejected",
		}, nil
	case AdmitDuplicate:
		_ = d.ledger.Finish(context.WithoutCancel(ctx), intent.IdempotencyKey, LedgerSucceeded, "admission_duplicate")
		d.record(StepSkipped, "")
		return StepResult{
			Outcome: StepSkipped, Processed: true, EventID: event.EventID, SessionID: intent.SessionID,
			InstanceID: intent.InstanceID, IdempotencyKey: intent.IdempotencyKey, Reason: "admission_duplicate",
		}, nil
	case AdmitAdmitted:
	default:
		_ = d.ledger.Finish(context.WithoutCancel(ctx), intent.IdempotencyKey, LedgerFailed, "unknown_admission_outcome")
		return StepResult{EventID: event.EventID, SessionID: intent.SessionID, IdempotencyKey: intent.IdempotencyKey}, ErrInvalidAdmissionOutcome
	}

	if err := d.executor.Execute(ctx, intent); err != nil {
		_ = d.ledger.Finish(context.WithoutCancel(ctx), intent.IdempotencyKey, LedgerFailed, "execution_error")
		return StepResult{EventID: event.EventID, SessionID: intent.SessionID, IdempotencyKey: intent.IdempotencyKey}, err
	}
	_ = d.ledger.Finish(context.WithoutCancel(ctx), intent.IdempotencyKey, LedgerSucceeded, "")
	d.record(StepExecuted, "")
	return StepResult{
		Outcome: StepExecuted, Processed: true, EventID: event.EventID, SessionID: intent.SessionID,
		InstanceID: intent.InstanceID, IdempotencyKey: intent.IdempotencyKey,
	}, nil
}

// Run calls Step until a trigger is idle, an error occurs or ctx ends.
func (d *Driver) Run(ctx context.Context) error {
	for {
		result, err := d.Step(ctx)
		if err != nil {
			return err
		}
		if !result.Processed {
			return nil
		}
	}
}

// Stats returns a detached snapshot of process-local counters.
func (d *Driver) Stats() Stats {
	if d == nil {
		return Stats{}
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	out := d.stats
	out.BudgetRuns = d.windowRuns
	out.WindowStart = d.windowStart
	return out
}

func (d *Driver) record(outcome StepOutcome, reason string) {
	d.mu.Lock()
	defer d.mu.Unlock()
	switch outcome {
	case StepExecuted:
		d.stats.Admissions++
		d.stats.Executions++
	case StepSkipped:
		d.stats.Admissions++
	case StepRejected:
		d.stats.Admissions++
		d.stats.Rejections++
	case StepDuplicate:
		d.stats.Duplicates++
	}
}

func (d *Driver) budgetExhausted(now time.Time) bool {
	if d.maxRuns <= 0 {
		return false
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.windowStart.IsZero() || now.Sub(d.windowStart) >= d.window {
		return false
	}
	return d.windowRuns >= d.maxRuns
}

func (d *Driver) consumeBudget(now time.Time) {
	if d.maxRuns <= 0 {
		return
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.windowStart.IsZero() || now.Sub(d.windowStart) >= d.window {
		d.windowStart = now
		d.windowRuns = 0
	}
	d.windowRuns++
}

func validateIntent(intent wakeuprouting.AdmissionIntent) error {
	if err := token("session_id", intent.SessionID, MaxSessionIDBytes); err != nil {
		return err
	}
	return token("idempotency_key", intent.IdempotencyKey, MaxIdempotencyKeyBytes)
}

func token(name, value string, limit int) error {
	if value == "" || len(value) > limit {
		return fmt.Errorf("%w: %s must be a bounded token", ErrInvalidIntent, name)
	}
	if value != strings.TrimSpace(value) {
		return fmt.Errorf("%w: %s must not be padded", ErrInvalidIntent, name)
	}
	for _, r := range value {
		if unicode.IsSpace(r) || unicode.IsControl(r) {
			return fmt.Errorf("%w: %s must not contain whitespace or control characters", ErrInvalidIntent, name)
		}
	}
	return nil
}

// MemoryLedger is a process-local ledger for tests, examples and single-process
// hosts. It does not survive restart; a durable guarantee requires host wiring.
type MemoryLedger struct {
	mu      sync.Mutex
	records map[string]memoryRecord
}

type memoryRecord struct {
	state  LedgerState
	reason string
}

func NewMemoryLedger() *MemoryLedger {
	return &MemoryLedger{records: map[string]memoryRecord{}}
}

func (l *MemoryLedger) Begin(_ context.Context, key string, _ time.Time) (BeginResult, error) {
	if l == nil {
		return BeginResult{}, ErrInvalidDriver
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	if record, ok := l.records[key]; ok {
		return BeginResult{State: record.state, Fresh: false}, nil
	}
	l.records[key] = memoryRecord{state: LedgerPending}
	return BeginResult{State: LedgerPending, Fresh: true}, nil
}

func (l *MemoryLedger) Finish(_ context.Context, key string, state LedgerState, reason string) error {
	if l == nil {
		return ErrInvalidDriver
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	if _, ok := l.records[key]; !ok {
		return fmt.Errorf("%w: unknown ledger key", ErrInvalidIntent)
	}
	l.records[key] = memoryRecord{state: state, reason: reason}
	return nil
}
