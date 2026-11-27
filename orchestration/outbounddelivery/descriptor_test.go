package outbounddelivery

import (
	"errors"
	"strings"
	"testing"
)

func validDescriptor() Descriptor {
	return Descriptor{
		IdempotencyKey: "notify:session-a:run-1",
		Channel:        ChannelWebhook,
		Target:         "https://example.com/hooks/agent",
		Title:          "Run finished",
		Body:           "session-a run-1 finished",
	}
}

func TestDescriptorValidate(t *testing.T) {
	tests := []struct {
		name   string
		mutate func(*Descriptor)
		want   error
	}{
		{name: "empty key", mutate: func(d *Descriptor) { d.IdempotencyKey = "" }, want: ErrInvalidDescriptor},
		{name: "oversized key", mutate: func(d *Descriptor) { d.IdempotencyKey = strings.Repeat("a", MaxIdempotencyKeyBytes+1) }, want: ErrInvalidDescriptor},
		{name: "key with space", mutate: func(d *Descriptor) { d.IdempotencyKey = "notify run" }, want: ErrInvalidDescriptor},
		{name: "unknown channel", mutate: func(d *Descriptor) { d.Channel = "email" }, want: ErrUnsupportedChannel},
		{name: "relative target", mutate: func(d *Descriptor) { d.Target = "/hooks/agent" }, want: ErrInvalidDescriptor},
		{name: "non http target", mutate: func(d *Descriptor) { d.Target = "ftp://example.com/hook" }, want: ErrInvalidDescriptor},
		{name: "credentials in target", mutate: func(d *Descriptor) { d.Target = "https://user:pass@example.com/hook" }, want: ErrInvalidDescriptor},
		{name: "target fragment", mutate: func(d *Descriptor) { d.Target = "https://example.com/hook#frag" }, want: ErrInvalidDescriptor},
		{name: "empty body", mutate: func(d *Descriptor) { d.Body = "" }, want: ErrInvalidDescriptor},
		{name: "oversized body", mutate: func(d *Descriptor) { d.Body = strings.Repeat("b", MaxBodyBytes+1) }, want: ErrInvalidDescriptor},
		{name: "oversized title", mutate: func(d *Descriptor) { d.Title = strings.Repeat("t", MaxTitleBytes+1) }, want: ErrInvalidDescriptor},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			d := validDescriptor()
			tt.mutate(&d)
			if err := d.Validate(); !errors.Is(err, tt.want) {
				t.Fatalf("Validate() error = %v, want %v", err, tt.want)
			}
		})
	}

	if err := validDescriptor().Validate(); err != nil {
		t.Fatalf("valid webhook descriptor rejected: %v", err)
	}
	im := Descriptor{IdempotencyKey: "im:session-a", Channel: ChannelIM, Target: "channel-42", Body: "hi"}
	if err := im.Validate(); err != nil {
		t.Fatalf("valid im descriptor rejected: %v", err)
	}
	im.Target = "channel 42"
	if err := im.Validate(); !errors.Is(err, ErrInvalidDescriptor) {
		t.Fatalf("im target with space error = %v", err)
	}
}

func TestDescriptorRedaction(t *testing.T) {
	d := validDescriptor()
	d.Target = "https://user:pass@example.com/hooks/secret-path?token=abc"
	d.Title = "private title"
	d.Body = "private body"

	if got, want := RedactedTarget(d.Target), "https://example.com/"+redacted; got != want {
		t.Fatalf("RedactedTarget() = %q, want %q", got, want)
	}
	redactedDesc := d.Redacted()
	if redactedDesc.Target != "https://example.com/"+redacted || redactedDesc.Title != redacted || redactedDesc.Body != redacted {
		t.Fatalf("Redacted() = %+v", redactedDesc)
	}
	summary := d.String()
	for _, secret := range []string{"secret-path", "token", "private title", "private body", "user", "pass"} {
		if strings.Contains(summary, secret) {
			t.Fatalf("String() leaked %q: %s", secret, summary)
		}
	}
	if !strings.Contains(summary, "example.com") {
		t.Fatalf("String() lost host: %s", summary)
	}
}

func TestRedactedTargetNonURL(t *testing.T) {
	if got := RedactedTarget("channel-42"); got != redacted {
		t.Fatalf("RedactedTarget(non URL) = %q, want %q", got, redacted)
	}
}
