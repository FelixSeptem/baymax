// Package wakeuprouting plans how an external event reaches the instance that
// owns a session, without executing a handler, acknowledging the event or
// advancing a source cursor. It composes the existing instance-registry
// affinity contract with a caller-owned admission step: the host still submits
// the returned intent through AdmitHostPlan or runtime input admission.
package wakeuprouting

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode"

	"github.com/FelixSeptem/baymax/orchestration/instanceregistry"
)

const (
	MaxEventIDBytes   = 256
	MaxSourceIDBytes  = 256
	MaxSessionIDBytes = 256
	MaxThreadIDBytes  = 128
	MaxEndpointBytes  = 2048
)

var (
	// ErrInvalidWakeup means the event or routing key is malformed or oversized.
	ErrInvalidWakeup = errors.New("wakeup routing: invalid event")
	// ErrNoAffinity means the session has no recorded instance affinity; the
	// router never falls back to an arbitrary live instance.
	ErrNoAffinity = errors.New("wakeup routing: session has no affinity binding")
	// ErrAffinityLost means the bound instance is gone; the host decides whether
	// to replay or reject.
	ErrAffinityLost = errors.New("wakeup routing: affinity target is gone")
	// ErrAffinityUnavailable means affinity cannot be answered right now.
	ErrAffinityUnavailable = errors.New("wakeup routing: affinity unavailable")
)

// RoutingKey is the deterministic session/thread identity used for affinity.
// ThreadID is optional; an empty value routes at session scope.
type RoutingKey struct {
	SessionID string
	ThreadID  string
}

func NewRoutingKey(sessionID, threadID string) (RoutingKey, error) {
	k := RoutingKey{SessionID: strings.TrimSpace(sessionID), ThreadID: strings.TrimSpace(threadID)}
	if err := k.Validate(); err != nil {
		return RoutingKey{}, err
	}
	return k, nil
}

func (k RoutingKey) Validate() error {
	if err := wakeupToken("session_id", k.SessionID, MaxSessionIDBytes); err != nil {
		return err
	}
	if k.ThreadID != "" {
		if err := wakeupToken("thread_id", k.ThreadID, MaxThreadIDBytes); err != nil {
			return err
		}
	}
	return nil
}

func (k RoutingKey) String() string {
	if k.ThreadID == "" {
		return "session:" + k.SessionID
	}
	return "session:" + k.SessionID + "/thread:" + k.ThreadID
}

// Event is the bounded, body-free fact an external source emitted. Payload
// bodies and cursor positions stay with the source adapter.
type Event struct {
	EventID    string
	SourceID   string
	Key        RoutingKey
	ReceivedAt time.Time
}

func (e Event) Validate() error {
	if err := wakeupToken("event_id", e.EventID, MaxEventIDBytes); err != nil {
		return err
	}
	if err := wakeupToken("source_id", e.SourceID, MaxSourceIDBytes); err != nil {
		return err
	}
	if err := e.Key.Validate(); err != nil {
		return err
	}
	if e.ReceivedAt.IsZero() {
		return fmt.Errorf("%w: received_at is required", ErrInvalidWakeup)
	}
	return nil
}

// AdmissionIntent is a plan only. The host submits it to AdmitHostPlan or
// runtime input admission; this package never executes, acknowledges or
// advances a cursor.
type AdmissionIntent struct {
	EventID        string
	SourceID       string
	SessionID      string
	ThreadID       string
	InstanceID     string
	Endpoint       string
	IdempotencyKey string
}

// Affinity is satisfied by instanceregistry.Registry; it is narrowed here so
// the router cannot register, bind or unregister instances.
type Affinity interface {
	ResolveSession(ctx context.Context, sessionID string) (string, error)
}

// Instances is satisfied by instanceregistry.Registry; it is read-only.
type Instances interface {
	List(ctx context.Context) ([]instanceregistry.InstanceInfo, error)
}

// Router resolves affinity and produces an admission intent. It holds no
// mutable state and performs no writes.
type Router struct {
	affinity  Affinity
	instances Instances
}

func NewRouter(affinity Affinity, instances Instances) (*Router, error) {
	if affinity == nil || instances == nil {
		return nil, fmt.Errorf("%w: affinity and instance lookups are required", ErrAffinityUnavailable)
	}
	return &Router{affinity: affinity, instances: instances}, nil
}

// Plan resolves the session's owning instance and returns the admission intent
// for it. It never calls an admission API, an executor, an acknowledgement or
// a cursor writer.
func (r *Router) Plan(ctx context.Context, event Event) (AdmissionIntent, error) {
	if r == nil {
		return AdmissionIntent{}, ErrAffinityUnavailable
	}
	if err := ctx.Err(); err != nil {
		return AdmissionIntent{}, err
	}
	if err := event.Validate(); err != nil {
		return AdmissionIntent{}, err
	}
	owner, err := r.affinity.ResolveSession(ctx, event.Key.SessionID)
	switch {
	case err == nil:
	case errors.Is(err, instanceregistry.ErrSessionUnbound):
		return AdmissionIntent{}, fmt.Errorf("%w: %v", ErrNoAffinity, err)
	case errors.Is(err, instanceregistry.ErrAffinityLost):
		return AdmissionIntent{}, fmt.Errorf("%w: %v", ErrAffinityLost, err)
	case errors.Is(err, instanceregistry.ErrAffinityUnavailable):
		return AdmissionIntent{}, fmt.Errorf("%w: %v", ErrAffinityUnavailable, err)
	default:
		return AdmissionIntent{}, fmt.Errorf("%w: %v", ErrAffinityUnavailable, err)
	}
	instances, err := r.instances.List(ctx)
	if err != nil {
		return AdmissionIntent{}, fmt.Errorf("%w: %v", ErrAffinityUnavailable, err)
	}
	var target instanceregistry.InstanceInfo
	found := false
	for _, instance := range instances {
		if instance.InstanceID == owner {
			target, found = instance, true
			break
		}
	}
	if !found {
		return AdmissionIntent{}, fmt.Errorf("%w: instance %q is not live", ErrAffinityLost, owner)
	}
	if err := wakeupToken("instance_id", target.InstanceID, MaxSessionIDBytes); err != nil {
		return AdmissionIntent{}, err
	}
	if err := wakeupToken("endpoint", target.Endpoint, MaxEndpointBytes); err != nil {
		return AdmissionIntent{}, err
	}
	return AdmissionIntent{
		EventID: event.EventID, SourceID: event.SourceID,
		SessionID: event.Key.SessionID, ThreadID: event.Key.ThreadID,
		InstanceID: target.InstanceID, Endpoint: target.Endpoint,
		IdempotencyKey: eventIdempotencyKey(event),
	}, nil
}

func eventIdempotencyKey(event Event) string {
	sum := sha256.Sum256([]byte(strings.Join([]string{event.SourceID, event.EventID, event.Key.SessionID, event.Key.ThreadID}, "\x00")))
	return "wakeup:" + hex.EncodeToString(sum[:])
}

func wakeupToken(name, value string, max int) error {
	v := strings.TrimSpace(value)
	if v == "" {
		return fmt.Errorf("%w: %s is required", ErrInvalidWakeup, name)
	}
	if len([]byte(v)) > max {
		return fmt.Errorf("%w: %s exceeds %d bytes", ErrInvalidWakeup, name, max)
	}
	if strings.TrimSpace(value) != value {
		return fmt.Errorf("%w: %s must not be padded", ErrInvalidWakeup, name)
	}
	for _, r := range v {
		if unicode.IsSpace(r) || unicode.IsControl(r) {
			return fmt.Errorf("%w: %s contains whitespace or control character", ErrInvalidWakeup, name)
		}
	}
	return nil
}
