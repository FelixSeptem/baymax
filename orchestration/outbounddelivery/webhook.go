package outbounddelivery

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

const (
	defaultMaxAttempts = 3
	defaultTimeout     = 10 * time.Second
	maxDrainBytes      = 4 << 10
)

// Receipt records what the sink observed for one Deliver call. Attempts counts
// every HTTP attempt, including the delivered one.
type Receipt struct {
	Delivered  bool
	Attempts   int
	StatusCode int
}

// DeliveryError classifies a failed delivery. Code is a stable reason and
// never embeds the target path, query or payload. Retryable reports whether
// the host may retry the same descriptor.
type DeliveryError struct {
	Code       string
	StatusCode int
	Retryable  bool
	cause      error
}

func (e *DeliveryError) Error() string {
	if e.StatusCode != 0 {
		return fmt.Sprintf("outbound delivery failed: code=%s status=%d retryable=%t", e.Code, e.StatusCode, e.Retryable)
	}
	return fmt.Sprintf("outbound delivery failed: code=%s retryable=%t", e.Code, e.Retryable)
}

// Unwrap exposes the underlying cause for errors.Is/errors.As. Hosts should log
// the DeliveryError summary rather than the unwrapped chain.
func (e *DeliveryError) Unwrap() error { return e.cause }

// DeliverySink delivers one descriptor. Hosts implement this port; WebhookSink
// is the reference implementation.
type DeliverySink interface {
	Deliver(ctx context.Context, d Descriptor) (Receipt, error)
}

// WebhookConfig configures WebhookSink. Zero values select defaults: three
// attempts, a ten second HTTP timeout and exponential backoff.
type WebhookConfig struct {
	Client      *http.Client
	MaxAttempts int
	Backoff     func(attempt int) time.Duration
}

// WebhookSink posts descriptors as JSON to their target URL and sets an
// Idempotency-Key header on every attempt. It performs bounded delivery
// retries only; it is not a task retry or mailbox redelivery mechanism.
type WebhookSink struct {
	client      *http.Client
	maxAttempts int
	backoff     func(int) time.Duration
}

// NewWebhookSink validates config and applies defaults.
func NewWebhookSink(cfg WebhookConfig) (*WebhookSink, error) {
	if cfg.MaxAttempts < 0 {
		return nil, fmt.Errorf("%w: max attempts must be >= 0", ErrInvalidConfig)
	}
	sink := &WebhookSink{
		client:      cfg.Client,
		maxAttempts: cfg.MaxAttempts,
		backoff:     cfg.Backoff,
	}
	if sink.client == nil {
		sink.client = &http.Client{Timeout: defaultTimeout}
	}
	if sink.maxAttempts == 0 {
		sink.maxAttempts = defaultMaxAttempts
	}
	if sink.backoff == nil {
		sink.backoff = defaultBackoff
	}
	return sink, nil
}

type deliveryKind int

const (
	deliveryRetryable deliveryKind = iota
	deliveryDelivered
	deliveryTerminal
)

type webhookPayload struct {
	IdempotencyKey string `json:"idempotency_key"`
	Title          string `json:"title,omitempty"`
	Body           string `json:"body"`
}

// Deliver validates the descriptor, attempts delivery up to MaxAttempts and
// returns a receipt plus a classified error on failure.
func (s *WebhookSink) Deliver(ctx context.Context, d Descriptor) (Receipt, error) {
	if err := d.Validate(); err != nil {
		return Receipt{}, err
	}
	if d.Channel != ChannelWebhook {
		return Receipt{}, &DeliveryError{Code: "unsupported_channel", cause: ErrUnsupportedChannel}
	}
	payload, err := json.Marshal(webhookPayload{IdempotencyKey: d.IdempotencyKey, Title: d.Title, Body: d.Body})
	if err != nil {
		return Receipt{}, &DeliveryError{Code: "encode_payload", cause: err}
	}

	var receipt Receipt
	for attempt := 1; attempt <= s.maxAttempts; attempt++ {
		if err := ctx.Err(); err != nil {
			return receipt, &DeliveryError{Code: "context_canceled", Retryable: true, cause: err}
		}
		kind, status, deliveryErr := s.deliverOnce(ctx, d, payload)
		receipt.Attempts = attempt
		receipt.StatusCode = status
		switch kind {
		case deliveryDelivered:
			receipt.Delivered = true
			return receipt, nil
		case deliveryTerminal:
			return receipt, deliveryErr
		}
		if attempt == s.maxAttempts {
			break
		}
		if wait := s.backoff(attempt); wait > 0 {
			timer := time.NewTimer(wait)
			select {
			case <-ctx.Done():
				timer.Stop()
				return receipt, &DeliveryError{Code: "context_canceled", Retryable: true, cause: ctx.Err()}
			case <-timer.C:
			}
		}
	}
	return receipt, &DeliveryError{Code: "retry_exhausted", StatusCode: receipt.StatusCode, Retryable: true}
}

func (s *WebhookSink) deliverOnce(ctx context.Context, d Descriptor, payload []byte) (deliveryKind, int, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, d.Target, bytes.NewReader(payload))
	if err != nil {
		return deliveryTerminal, 0, &DeliveryError{Code: "build_request", cause: err}
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Idempotency-Key", d.IdempotencyKey)

	resp, err := s.client.Do(req)
	if err != nil {
		return deliveryRetryable, 0, &DeliveryError{Code: "network_error", Retryable: true, cause: err}
	}
	defer func() { _ = resp.Body.Close() }()
	_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, maxDrainBytes))

	status := resp.StatusCode
	switch {
	case status >= 200 && status < 300:
		return deliveryDelivered, status, nil
	case status == http.StatusRequestTimeout || status == http.StatusTooManyRequests || status >= 500:
		return deliveryRetryable, status, &DeliveryError{Code: "http_retryable", StatusCode: status, Retryable: true}
	default:
		return deliveryTerminal, status, &DeliveryError{Code: "http_terminal", StatusCode: status}
	}
}

func defaultBackoff(attempt int) time.Duration {
	if attempt < 1 {
		attempt = 1
	}
	wait := 100 * time.Millisecond << uint(attempt-1)
	if wait > 5*time.Second {
		return 5 * time.Second
	}
	return wait
}

var _ DeliverySink = (*WebhookSink)(nil)
