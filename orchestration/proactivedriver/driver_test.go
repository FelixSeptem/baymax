package proactivedriver

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/FelixSeptem/baymax/orchestration/wakeuprouting"
)

type sliceTriggers struct {
	events []wakeuprouting.Event
	index  int
}

func (s *sliceTriggers) Next(context.Context) (wakeuprouting.Event, bool, error) {
	if s.index >= len(s.events) {
		return wakeuprouting.Event{}, false, nil
	}
	event := s.events[s.index]
	s.index++
	return event, true, nil
}

type plannerFunc func(context.Context, wakeuprouting.Event) (wakeuprouting.AdmissionIntent, error)

func (f plannerFunc) Plan(ctx context.Context, event wakeuprouting.Event) (wakeuprouting.AdmissionIntent, error) {
	return f(ctx, event)
}

type admissionFunc func(context.Context, wakeuprouting.AdmissionIntent) (AdmitOutcome, error)

func (f admissionFunc) Admit(ctx context.Context, intent wakeuprouting.AdmissionIntent) (AdmitOutcome, error) {
	return f(ctx, intent)
}

type executorFunc func(context.Context, wakeuprouting.AdmissionIntent) error

func (f executorFunc) Execute(ctx context.Context, intent wakeuprouting.AdmissionIntent) error {
	return f(ctx, intent)
}

func testEvent(id, session string) wakeuprouting.Event {
	return wakeuprouting.Event{
		EventID: id, SourceID: "source-a",
		Key:        wakeuprouting.RoutingKey{SessionID: session},
		ReceivedAt: time.Date(2026, 11, 27, 0, 0, 0, 0, time.UTC),
	}
}

func testIntent(key, session string) wakeuprouting.AdmissionIntent {
	return wakeuprouting.AdmissionIntent{
		EventID: "event-1", SourceID: "source-a", SessionID: session,
		InstanceID: "instance-1", Endpoint: "grpc://instance-1", IdempotencyKey: key,
	}
}

func fixedNow() time.Time { return time.Date(2026, 11, 27, 1, 0, 0, 0, time.UTC) }

func TestStepExecutesOnceAndDeduplicates(t *testing.T) {
	triggers := &sliceTriggers{events: []wakeuprouting.Event{testEvent("event-1", "session-a"), testEvent("event-1", "session-a")}}
	planner := plannerFunc(func(context.Context, wakeuprouting.Event) (wakeuprouting.AdmissionIntent, error) {
		return testIntent("wakeup:k1", "session-a"), nil
	})
	admissions := 0
	admission := admissionFunc(func(context.Context, wakeuprouting.AdmissionIntent) (AdmitOutcome, error) {
		admissions++
		return AdmitAdmitted, nil
	})
	executions := 0
	executor := executorFunc(func(context.Context, wakeuprouting.AdmissionIntent) error {
		executions++
		return nil
	})
	ledger := NewMemoryLedger()
	driver, err := New(triggers, planner, admission, executor, ledger, Config{Now: fixedNow, MaxRunsPerWindow: 10})
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()

	first, err := driver.Step(ctx)
	if err != nil || first.Outcome != StepExecuted || !first.Processed {
		t.Fatalf("first step = %+v, err=%v", first, err)
	}
	second, err := driver.Step(ctx)
	if err != nil || second.Outcome != StepDuplicate || second.Processed {
		t.Fatalf("second step = %+v, err=%v", second, err)
	}
	if admissions != 1 || executions != 1 {
		t.Fatalf("admissions=%d executions=%d", admissions, executions)
	}
	begin, err := ledger.Begin(ctx, "wakeup:k1", fixedNow())
	if err != nil || begin.Fresh || begin.State != LedgerSucceeded {
		t.Fatalf("ledger state = %+v, err=%v", begin, err)
	}
	stats := driver.Stats()
	if stats.Executions != 1 || stats.Duplicates != 1 {
		t.Fatalf("stats = %+v", stats)
	}
}

func TestStepRejectedAdmissionDoesNotExecute(t *testing.T) {
	triggers := &sliceTriggers{events: []wakeuprouting.Event{testEvent("event-1", "session-a"), testEvent("event-1", "session-a")}}
	planner := plannerFunc(func(context.Context, wakeuprouting.Event) (wakeuprouting.AdmissionIntent, error) {
		return testIntent("wakeup:k2", "session-a"), nil
	})
	admissions := 0
	admission := admissionFunc(func(context.Context, wakeuprouting.AdmissionIntent) (AdmitOutcome, error) {
		admissions++
		return AdmitRejected, nil
	})
	executions := 0
	executor := executorFunc(func(context.Context, wakeuprouting.AdmissionIntent) error {
		executions++
		return nil
	})
	ledger := NewMemoryLedger()
	driver, err := New(triggers, planner, admission, executor, ledger, Config{Now: fixedNow})
	if err != nil {
		t.Fatal(err)
	}
	result, err := driver.Step(context.Background())
	if err != nil || result.Outcome != StepRejected || !result.Processed {
		t.Fatalf("step = %+v, err=%v", result, err)
	}
	if executions != 0 {
		t.Fatalf("executions = %d", executions)
	}
	begin, err := ledger.Begin(context.Background(), "wakeup:k2", fixedNow())
	if err != nil || begin.Fresh || begin.State != LedgerFailed {
		t.Fatalf("ledger state = %+v, err=%v", begin, err)
	}
	second, err := driver.Step(context.Background())
	if err != nil || second.Outcome != StepDuplicate {
		t.Fatalf("second step = %+v, err=%v", second, err)
	}
	if admissions != 1 {
		t.Fatalf("admissions = %d", admissions)
	}
}

func TestPlannerErrorDoesNotClaimOrAdmit(t *testing.T) {
	triggers := &sliceTriggers{events: []wakeuprouting.Event{testEvent("event-1", "session-a")}}
	planner := plannerFunc(func(context.Context, wakeuprouting.Event) (wakeuprouting.AdmissionIntent, error) {
		return wakeuprouting.AdmissionIntent{}, wakeuprouting.ErrNoAffinity
	})
	admissions := 0
	admission := admissionFunc(func(context.Context, wakeuprouting.AdmissionIntent) (AdmitOutcome, error) {
		admissions++
		return AdmitAdmitted, nil
	})
	executions := 0
	executor := executorFunc(func(context.Context, wakeuprouting.AdmissionIntent) error {
		executions++
		return nil
	})
	ledger := NewMemoryLedger()
	driver, err := New(triggers, planner, admission, executor, ledger, Config{Now: fixedNow})
	if err != nil {
		t.Fatal(err)
	}
	_, err = driver.Step(context.Background())
	if !errors.Is(err, wakeuprouting.ErrNoAffinity) {
		t.Fatalf("err = %v", err)
	}
	if admissions != 0 || executions != 0 {
		t.Fatalf("admissions=%d executions=%d", admissions, executions)
	}
	begin, err := ledger.Begin(context.Background(), "wakeup:k3", fixedNow())
	if err != nil || !begin.Fresh {
		t.Fatalf("ledger claimed despite planner error: %+v, err=%v", begin, err)
	}
}

func TestInvalidIntentFailsBeforeAdmission(t *testing.T) {
	triggers := &sliceTriggers{events: []wakeuprouting.Event{testEvent("event-1", "session-a")}}
	planner := plannerFunc(func(context.Context, wakeuprouting.Event) (wakeuprouting.AdmissionIntent, error) {
		return testIntent("", "session-a"), nil
	})
	admissions := 0
	admission := admissionFunc(func(context.Context, wakeuprouting.AdmissionIntent) (AdmitOutcome, error) {
		admissions++
		return AdmitAdmitted, nil
	})
	driver, err := New(triggers, planner, admission, executorFunc(func(context.Context, wakeuprouting.AdmissionIntent) error { return nil }), NewMemoryLedger(), Config{Now: fixedNow})
	if err != nil {
		t.Fatal(err)
	}
	_, err = driver.Step(context.Background())
	if !errors.Is(err, ErrInvalidIntent) {
		t.Fatalf("err = %v", err)
	}
	if admissions != 0 {
		t.Fatalf("admissions = %d", admissions)
	}
}

func TestBudgetExhaustedStopsBeforeTrigger(t *testing.T) {
	triggers := &sliceTriggers{events: []wakeuprouting.Event{testEvent("event-1", "session-a"), testEvent("event-2", "session-a")}}
	plannerCalls := 0
	planner := plannerFunc(func(_ context.Context, event wakeuprouting.Event) (wakeuprouting.AdmissionIntent, error) {
		plannerCalls++
		return testIntent("wakeup:"+event.EventID, "session-a"), nil
	})
	admission := admissionFunc(func(context.Context, wakeuprouting.AdmissionIntent) (AdmitOutcome, error) {
		return AdmitAdmitted, nil
	})
	driver, err := New(triggers, planner, admission, executorFunc(func(context.Context, wakeuprouting.AdmissionIntent) error { return nil }), NewMemoryLedger(), Config{Now: fixedNow, MaxRunsPerWindow: 1})
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	if _, err := driver.Step(ctx); err != nil {
		t.Fatal(err)
	}
	_, err = driver.Step(ctx)
	if !errors.Is(err, ErrBudgetExhausted) {
		t.Fatalf("err = %v", err)
	}
	if plannerCalls != 1 {
		t.Fatalf("planner calls = %d", plannerCalls)
	}
	if triggers.index != 1 {
		t.Fatalf("trigger index = %d", triggers.index)
	}
}

func TestExecutorErrorMarksFailed(t *testing.T) {
	triggers := &sliceTriggers{events: []wakeuprouting.Event{testEvent("event-1", "session-a"), testEvent("event-1", "session-a")}}
	planner := plannerFunc(func(context.Context, wakeuprouting.Event) (wakeuprouting.AdmissionIntent, error) {
		return testIntent("wakeup:k4", "session-a"), nil
	})
	admission := admissionFunc(func(context.Context, wakeuprouting.AdmissionIntent) (AdmitOutcome, error) {
		return AdmitAdmitted, nil
	})
	execErr := errors.New("executor failed")
	driver, err := New(triggers, planner, admission, executorFunc(func(context.Context, wakeuprouting.AdmissionIntent) error {
		return execErr
	}), NewMemoryLedger(), Config{Now: fixedNow})
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	if _, err := driver.Step(ctx); !errors.Is(err, execErr) {
		t.Fatalf("err = %v", err)
	}
	second, err := driver.Step(ctx)
	if err != nil || second.Outcome != StepDuplicate || second.Reason != string(LedgerFailed) {
		t.Fatalf("second step = %+v, err=%v", second, err)
	}
}

func TestAdmissionDuplicateSkipsExecution(t *testing.T) {
	triggers := &sliceTriggers{events: []wakeuprouting.Event{testEvent("event-1", "session-a")}}
	planner := plannerFunc(func(context.Context, wakeuprouting.Event) (wakeuprouting.AdmissionIntent, error) {
		return testIntent("wakeup:k5", "session-a"), nil
	})
	executions := 0
	driver, err := New(triggers, planner, admissionFunc(func(context.Context, wakeuprouting.AdmissionIntent) (AdmitOutcome, error) {
		return AdmitDuplicate, nil
	}), executorFunc(func(context.Context, wakeuprouting.AdmissionIntent) error {
		executions++
		return nil
	}), NewMemoryLedger(), Config{Now: fixedNow})
	if err != nil {
		t.Fatal(err)
	}
	result, err := driver.Step(context.Background())
	if err != nil || result.Outcome != StepSkipped || !result.Processed {
		t.Fatalf("step = %+v, err=%v", result, err)
	}
	if executions != 0 {
		t.Fatalf("executions = %d", executions)
	}
}

func TestUnknownAdmissionOutcomeFailsClosed(t *testing.T) {
	triggers := &sliceTriggers{events: []wakeuprouting.Event{testEvent("event-1", "session-a")}}
	planner := plannerFunc(func(context.Context, wakeuprouting.Event) (wakeuprouting.AdmissionIntent, error) {
		return testIntent("wakeup:k6", "session-a"), nil
	})
	ledger := NewMemoryLedger()
	driver, err := New(triggers, planner, admissionFunc(func(context.Context, wakeuprouting.AdmissionIntent) (AdmitOutcome, error) {
		return AdmitOutcome("unknown"), nil
	}), executorFunc(func(context.Context, wakeuprouting.AdmissionIntent) error { return nil }), ledger, Config{Now: fixedNow})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := driver.Step(context.Background()); !errors.Is(err, ErrInvalidAdmissionOutcome) {
		t.Fatalf("err = %v", err)
	}
	begin, err := ledger.Begin(context.Background(), "wakeup:k6", fixedNow())
	if err != nil || begin.Fresh || begin.State != LedgerFailed {
		t.Fatalf("ledger state = %+v, err=%v", begin, err)
	}
}

func TestRunStopsWhenIdle(t *testing.T) {
	triggers := &sliceTriggers{events: []wakeuprouting.Event{testEvent("event-1", "session-a"), testEvent("event-2", "session-b")}}
	planner := plannerFunc(func(_ context.Context, event wakeuprouting.Event) (wakeuprouting.AdmissionIntent, error) {
		return testIntent("wakeup:"+event.EventID, event.Key.SessionID), nil
	})
	executions := 0
	driver, err := New(triggers, planner, admissionFunc(func(context.Context, wakeuprouting.AdmissionIntent) (AdmitOutcome, error) {
		return AdmitAdmitted, nil
	}), executorFunc(func(context.Context, wakeuprouting.AdmissionIntent) error {
		executions++
		return nil
	}), NewMemoryLedger(), Config{Now: fixedNow})
	if err != nil {
		t.Fatal(err)
	}
	if err := driver.Run(context.Background()); err != nil {
		t.Fatal(err)
	}
	if executions != 2 {
		t.Fatalf("executions = %d", executions)
	}
	if err := driver.Run(context.Background()); err != nil {
		t.Fatal(err)
	}
	if executions != 2 {
		t.Fatalf("executions after idle = %d", executions)
	}
}

func TestNewRejectsMissingPorts(t *testing.T) {
	triggers := &sliceTriggers{}
	planner := plannerFunc(func(context.Context, wakeuprouting.Event) (wakeuprouting.AdmissionIntent, error) {
		return wakeuprouting.AdmissionIntent{}, nil
	})
	admission := admissionFunc(func(context.Context, wakeuprouting.AdmissionIntent) (AdmitOutcome, error) {
		return AdmitAdmitted, nil
	})
	executor := executorFunc(func(context.Context, wakeuprouting.AdmissionIntent) error { return nil })
	if _, err := New(nil, planner, admission, executor, NewMemoryLedger(), Config{}); !errors.Is(err, ErrInvalidDriver) {
		t.Fatalf("nil triggers err = %v", err)
	}
	if _, err := New(triggers, planner, admission, executor, nil, Config{}); !errors.Is(err, ErrInvalidDriver) {
		t.Fatalf("nil ledger err = %v", err)
	}
	if _, err := New(triggers, planner, admission, executor, NewMemoryLedger(), Config{MaxRunsPerWindow: -1}); !errors.Is(err, ErrInvalidDriver) {
		t.Fatalf("negative budget err = %v", err)
	}
}
