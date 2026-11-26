package wakeuprouting

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/FelixSeptem/baymax/orchestration/instanceregistry"
)

type readOnlyAffinity struct {
	owner   string
	err     error
	resolve int
	list    int
}

func (a *readOnlyAffinity) ResolveSession(context.Context, string) (string, error) {
	a.resolve++
	return a.owner, a.err
}

func (a *readOnlyAffinity) List(context.Context) ([]instanceregistry.InstanceInfo, error) {
	a.list++
	return []instanceregistry.InstanceInfo{{InstanceID: a.owner, Endpoint: "grpc://" + a.owner}}, nil
}

func testEvent(t *testing.T, thread string) Event {
	t.Helper()
	key, err := NewRoutingKey("session-a", thread)
	if err != nil {
		t.Fatal(err)
	}
	return Event{EventID: "event-1", SourceID: "source-1", Key: key, ReceivedAt: time.Date(2026, 11, 26, 0, 0, 0, 0, time.UTC)}
}

func TestPlanReturnsDeterministicReadOnlyIntent(t *testing.T) {
	affinity := &readOnlyAffinity{owner: "instance-1"}
	router, err := NewRouter(affinity, affinity)
	if err != nil {
		t.Fatal(err)
	}
	event := testEvent(t, "main")
	first, err := router.Plan(context.Background(), event)
	if err != nil {
		t.Fatal(err)
	}
	second, err := router.Plan(context.Background(), event)
	if err != nil {
		t.Fatal(err)
	}
	if first.InstanceID != "instance-1" || first.Endpoint != "grpc://instance-1" {
		t.Fatalf("intent target=%#v", first)
	}
	if first.IdempotencyKey == "" || first.IdempotencyKey != second.IdempotencyKey {
		t.Fatalf("idempotency key not deterministic: %q vs %q", first.IdempotencyKey, second.IdempotencyKey)
	}
	if affinity.resolve != 2 || affinity.list != 2 {
		t.Fatalf("router must only read affinity/liveness: resolve=%d list=%d", affinity.resolve, affinity.list)
	}
}

func TestPlanThreadScopeChangesIdempotency(t *testing.T) {
	affinity := &readOnlyAffinity{owner: "instance-1"}
	router, _ := NewRouter(affinity, affinity)
	main, err := router.Plan(context.Background(), testEvent(t, "main"))
	if err != nil {
		t.Fatal(err)
	}
	side, err := router.Plan(context.Background(), testEvent(t, "side"))
	if err != nil {
		t.Fatal(err)
	}
	if main.IdempotencyKey == side.IdempotencyKey {
		t.Fatal("thread scope must participate in the idempotency identity")
	}
	if side.ThreadID != "side" {
		t.Fatalf("thread not carried: %#v", side)
	}
}

func TestPlanFailsClosedWithoutAffinity(t *testing.T) {
	cases := []struct {
		name string
		err  error
		want error
	}{
		{"unbound", instanceregistry.ErrSessionUnbound, ErrNoAffinity},
		{"lost", instanceregistry.ErrAffinityLost, ErrAffinityLost},
		{"unavailable", instanceregistry.ErrAffinityUnavailable, ErrAffinityUnavailable},
		{"other", errors.New("boom"), ErrAffinityUnavailable},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			affinity := &readOnlyAffinity{owner: "instance-1", err: tc.err}
			router, _ := NewRouter(affinity, affinity)
			if _, err := router.Plan(context.Background(), testEvent(t, "")); !errors.Is(err, tc.want) {
				t.Fatalf("Plan()=%v, want %v", err, tc.want)
			}
		})
	}
}

func TestPlanRejectsDeadInstance(t *testing.T) {
	affinity := &readOnlyAffinity{owner: "instance-gone"}
	liveness := &readOnlyAffinity{owner: "instance-live"}
	router, _ := NewRouter(affinity, liveness)
	if _, err := router.Plan(context.Background(), testEvent(t, "")); !errors.Is(err, ErrAffinityLost) {
		t.Fatalf("Plan()=%v, want ErrAffinityLost", err)
	}
}

func TestRoutingKeyAndEventBounds(t *testing.T) {
	if _, err := NewRoutingKey(" ", ""); !errors.Is(err, ErrInvalidWakeup) {
		t.Fatalf("empty session err=%v", err)
	}
	if _, err := NewRoutingKey("has space", ""); !errors.Is(err, ErrInvalidWakeup) {
		t.Fatalf("padded session err=%v", err)
	}
	if _, err := NewRoutingKey("session", string(make([]byte, MaxThreadIDBytes+1))); !errors.Is(err, ErrInvalidWakeup) {
		t.Fatalf("oversized thread err=%v", err)
	}
	event := testEvent(t, "")
	event.ReceivedAt = time.Time{}
	if err := event.Validate(); !errors.Is(err, ErrInvalidWakeup) {
		t.Fatalf("missing received_at err=%v", err)
	}
	event = testEvent(t, "main")
	if got := event.Key.String(); got != "session:session-a/thread:main" {
		t.Fatalf("key string=%q", got)
	}
}

func TestPlanMatchesMemoryRegistry(t *testing.T) {
	registry := instanceregistry.NewMemoryRegistry()
	ctx := context.Background()
	if err := registry.Register(ctx, "instance-1", "grpc://instance-1", time.Minute); err != nil {
		t.Fatal(err)
	}
	if err := registry.Register(ctx, "instance-2", "grpc://instance-2", time.Minute); err != nil {
		t.Fatal(err)
	}
	if err := registry.BindSession(ctx, "session-a", "instance-1", time.Minute); err != nil {
		t.Fatal(err)
	}
	router, err := NewRouter(registry, registry)
	if err != nil {
		t.Fatal(err)
	}
	intent, err := router.Plan(ctx, testEvent(t, ""))
	if err != nil {
		t.Fatal(err)
	}
	if intent.InstanceID != "instance-1" || intent.Endpoint != "grpc://instance-1" {
		t.Fatalf("intent=%#v", intent)
	}
	if err := registry.Unregister(ctx, "instance-1"); err != nil {
		t.Fatal(err)
	}
	if _, err := router.Plan(ctx, testEvent(t, "")); !errors.Is(err, ErrNoAffinity) && !errors.Is(err, ErrAffinityLost) {
		t.Fatalf("after unregister Plan()=%v", err)
	}
}
