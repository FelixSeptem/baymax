// Package outbounddelivery defines a reference-only outbound notification
// descriptor and a minimal webhook delivery sink implemented by the host.
//
// The package does not own a notification service, a delivery ledger or the
// task lifecycle. A scheduler terminal or mailbox acknowledgement never counts
// as delivery, and delivery retries are separate from task retries or mailbox
// redelivery. Delivery is at best at-least-once per call: receivers must
// deduplicate by idempotency key because repeated calls can deliver the same
// payload more than once.
package outbounddelivery

import (
	"errors"
	"fmt"
	"net/url"
	"unicode"
)

const (
	MaxIdempotencyKeyBytes = 256
	MaxTargetBytes         = 2048
	MaxTitleBytes          = 256
	MaxBodyBytes           = 64 << 10
)

var (
	ErrInvalidDescriptor  = errors.New("invalid outbound descriptor")
	ErrUnsupportedChannel = errors.New("unsupported outbound channel")
	ErrInvalidConfig      = errors.New("invalid outbound delivery config")
)

const redacted = "[redacted]"

// Channel identifies the outbound transport class. The descriptor only
// references the channel; provider payload rendering and egress policy stay
// with the host sink.
type Channel string

const (
	ChannelWebhook Channel = "webhook"
	ChannelIM      Channel = "im"
)

// Descriptor is a reference-only outbound notification. It carries no
// credentials and no provider-specific envelope, and it is never a durable
// delivery record.
type Descriptor struct {
	IdempotencyKey string
	Channel        Channel
	Target         string
	Title          string
	Body           string
}

// Validate enforces bounded fields and a fail-closed channel/target shape.
// Errors wrap ErrInvalidDescriptor or ErrUnsupportedChannel and never echo the
// target or payload.
func (d Descriptor) Validate() error {
	if err := boundedToken("idempotency_key", d.IdempotencyKey, MaxIdempotencyKeyBytes); err != nil {
		return err
	}
	switch d.Channel {
	case ChannelWebhook:
		if err := validateWebhookTarget(d.Target); err != nil {
			return err
		}
	case ChannelIM:
		if err := boundedToken("target", d.Target, MaxTargetBytes); err != nil {
			return err
		}
	default:
		return fmt.Errorf("%w: %q", ErrUnsupportedChannel, d.Channel)
	}
	if len(d.Body) > MaxBodyBytes {
		return fmt.Errorf("%w: body exceeds %d bytes", ErrInvalidDescriptor, MaxBodyBytes)
	}
	if d.Body == "" {
		return fmt.Errorf("%w: body must not be empty", ErrInvalidDescriptor)
	}
	if len(d.Title) > MaxTitleBytes {
		return fmt.Errorf("%w: title exceeds %d bytes", ErrInvalidDescriptor, MaxTitleBytes)
	}
	return nil
}

// Redacted returns a copy suitable for logs and diagnostics. The target keeps
// only scheme and host; title and body are replaced entirely.
func (d Descriptor) Redacted() Descriptor {
	out := d
	out.Target = RedactedTarget(d.Target)
	out.Title = redacted
	out.Body = redacted
	return out
}

// RedactedTarget keeps scheme and host of a URL target and drops userinfo,
// path, query and fragment.
func RedactedTarget(raw string) string {
	u, err := url.Parse(raw)
	if err != nil || u.Scheme == "" || u.Host == "" {
		return redacted
	}
	return u.Scheme + "://" + u.Host + "/" + redacted
}

// String renders a log-safe summary; it never includes path, query or payload.
func (d Descriptor) String() string {
	return fmt.Sprintf("descriptor{channel=%s idempotency_key=%s target=%s}", d.Channel, d.IdempotencyKey, RedactedTarget(d.Target))
}

func boundedToken(name, value string, limit int) error {
	if value == "" || len(value) > limit {
		return fmt.Errorf("%w: %s must be a bounded token", ErrInvalidDescriptor, name)
	}
	for _, r := range value {
		if unicode.IsSpace(r) || unicode.IsControl(r) {
			return fmt.Errorf("%w: %s must not contain whitespace or control characters", ErrInvalidDescriptor, name)
		}
	}
	return nil
}

func validateWebhookTarget(raw string) error {
	if raw == "" || len(raw) > MaxTargetBytes {
		return fmt.Errorf("%w: target must be a bounded URL", ErrInvalidDescriptor)
	}
	u, err := url.Parse(raw)
	if err != nil || !u.IsAbs() || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return fmt.Errorf("%w: target must be an absolute http(s) URL", ErrInvalidDescriptor)
	}
	if u.User != nil {
		return fmt.Errorf("%w: target must not embed credentials", ErrInvalidDescriptor)
	}
	if u.Fragment != "" {
		return fmt.Errorf("%w: target must not include a fragment", ErrInvalidDescriptor)
	}
	return nil
}
