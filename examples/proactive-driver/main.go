package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"time"

	"github.com/FelixSeptem/baymax/orchestration/instanceregistry"
	"github.com/FelixSeptem/baymax/orchestration/proactivedriver"
	"github.com/FelixSeptem/baymax/orchestration/wakeuprouting"
)

type events struct {
	items []wakeuprouting.Event
	index int
}

func (e *events) Next(context.Context) (wakeuprouting.Event, bool, error) {
	if e.index >= len(e.items) {
		return wakeuprouting.Event{}, false, nil
	}
	event := e.items[e.index]
	e.index++
	return event, true, nil
}

type admitted struct{}

func (admitted) Admit(_ context.Context, intent wakeuprouting.AdmissionIntent) (proactivedriver.AdmitOutcome, error) {
	fmt.Printf("driver.admit session=%s instance=%s idempotency=%s\n", intent.SessionID, intent.InstanceID, intent.IdempotencyKey)
	return proactivedriver.AdmitAdmitted, nil
}

type printer struct{}

func (printer) Execute(_ context.Context, intent wakeuprouting.AdmissionIntent) error {
	fmt.Printf("driver.execute session=%s instance=%s\n", intent.SessionID, intent.InstanceID)
	return nil
}

func main() {
	ctx := context.Background()
	now := time.Date(2026, 11, 27, 0, 0, 0, 0, time.UTC)
	registry := instanceregistry.NewMemoryRegistry()
	if err := registry.Register(ctx, "instance-1", "grpc://instance-1", 5*time.Minute); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if err := registry.BindSession(ctx, "session-a", "instance-1", 5*time.Minute); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	router, err := wakeuprouting.NewRouter(registry, registry)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	trigger := &events{items: []wakeuprouting.Event{
		{EventID: "event-1", SourceID: "inbox", Key: wakeuprouting.RoutingKey{SessionID: "session-a"}, ReceivedAt: now},
		{EventID: "event-2", SourceID: "inbox", Key: wakeuprouting.RoutingKey{SessionID: "session-b"}, ReceivedAt: now},
	}}
	driver, err := proactivedriver.New(trigger, router, admitted{}, printer{}, proactivedriver.NewMemoryLedger(), proactivedriver.Config{
		MaxRunsPerWindow: 2,
		Window:           time.Hour,
		Now:              func() time.Time { return now },
	})
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	first, err := driver.Step(ctx)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Printf("driver.step outcome=%s session=%s budget=%d/%d\n", first.Outcome, first.SessionID, driver.Stats().BudgetRuns, 2)

	second, err := driver.Step(ctx)
	if errors.Is(err, wakeuprouting.ErrNoAffinity) {
		fmt.Printf("driver.step.rejected session=%s reason=no_affinity\n", second.SessionID)
	} else if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	stats := driver.Stats()
	fmt.Printf("driver.side_effects dispatcher=none queue=none ledger=process_local executions=%d duplicates=%d\n", stats.Executions, stats.Duplicates)
}
