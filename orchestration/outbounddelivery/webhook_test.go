package outbounddelivery

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func newTestSink(t *testing.T, client *http.Client, attempts int) *WebhookSink {
	t.Helper()
	sink, err := NewWebhookSink(WebhookConfig{
		Client:      client,
		MaxAttempts: attempts,
		Backoff:     func(int) time.Duration { return 0 },
	})
	if err != nil {
		t.Fatalf("NewWebhookSink() error = %v", err)
	}
	return sink
}

func TestWebhookSinkDelivers(t *testing.T) {
	var (
		method      string
		key         string
		contentType string
		payload     webhookPayload
	)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		method = r.Method
		key = r.Header.Get("Idempotency-Key")
		contentType = r.Header.Get("Content-Type")
		body, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(body, &payload)
		w.WriteHeader(http.StatusAccepted)
	}))
	defer server.Close()

	d := validDescriptor()
	d.Target = server.URL + "/hooks/agent"
	receipt, err := newTestSink(t, server.Client(), 3).Deliver(context.Background(), d)
	if err != nil {
		t.Fatalf("Deliver() error = %v", err)
	}
	if !receipt.Delivered || receipt.Attempts != 1 || receipt.StatusCode != http.StatusAccepted {
		t.Fatalf("receipt = %+v", receipt)
	}
	if method != http.MethodPost || key != d.IdempotencyKey || contentType != "application/json" {
		t.Fatalf("request method=%q key=%q content-type=%q", method, key, contentType)
	}
	if payload.IdempotencyKey != d.IdempotencyKey || payload.Title != d.Title || payload.Body != d.Body {
		t.Fatalf("payload = %+v", payload)
	}
}

func TestWebhookSinkRetriesServerError(t *testing.T) {
	var calls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if calls.Add(1) == 1 {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	defer server.Close()

	d := validDescriptor()
	d.Target = server.URL + "/hook"
	receipt, err := newTestSink(t, server.Client(), 3).Deliver(context.Background(), d)
	if err != nil {
		t.Fatalf("Deliver() error = %v", err)
	}
	if calls.Load() != 2 || !receipt.Delivered || receipt.Attempts != 2 || receipt.StatusCode != http.StatusNoContent {
		t.Fatalf("calls=%d receipt=%+v", calls.Load(), receipt)
	}
}

func TestWebhookSinkTerminalClientError(t *testing.T) {
	var calls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		w.WriteHeader(http.StatusBadRequest)
	}))
	defer server.Close()

	d := validDescriptor()
	d.Target = server.URL + "/hook"
	receipt, err := newTestSink(t, server.Client(), 3).Deliver(context.Background(), d)
	var deliveryErr *DeliveryError
	if !errors.As(err, &deliveryErr) {
		t.Fatalf("Deliver() error = %v, want *DeliveryError", err)
	}
	if deliveryErr.Code != "http_terminal" || deliveryErr.StatusCode != http.StatusBadRequest || deliveryErr.Retryable {
		t.Fatalf("delivery error = %+v", deliveryErr)
	}
	if calls.Load() != 1 || receipt.Attempts != 1 || receipt.Delivered {
		t.Fatalf("calls=%d receipt=%+v", calls.Load(), receipt)
	}
}

func TestWebhookSinkRetriesRateLimit(t *testing.T) {
	var calls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if calls.Add(1) == 1 {
			w.WriteHeader(http.StatusTooManyRequests)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	defer server.Close()

	d := validDescriptor()
	d.Target = server.URL + "/hook"
	receipt, err := newTestSink(t, server.Client(), 3).Deliver(context.Background(), d)
	if err != nil {
		t.Fatalf("Deliver() error = %v", err)
	}
	if calls.Load() != 2 || !receipt.Delivered || receipt.Attempts != 2 {
		t.Fatalf("calls=%d receipt=%+v", calls.Load(), receipt)
	}
}

func TestWebhookSinkRetryExhausted(t *testing.T) {
	var calls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		w.WriteHeader(http.StatusServiceUnavailable)
	}))
	defer server.Close()

	d := validDescriptor()
	d.Target = server.URL + "/hook"
	receipt, err := newTestSink(t, server.Client(), 3).Deliver(context.Background(), d)
	var deliveryErr *DeliveryError
	if !errors.As(err, &deliveryErr) {
		t.Fatalf("Deliver() error = %v, want *DeliveryError", err)
	}
	if deliveryErr.Code != "retry_exhausted" || !deliveryErr.Retryable {
		t.Fatalf("delivery error = %+v", deliveryErr)
	}
	if calls.Load() != 3 || receipt.Attempts != 3 || receipt.StatusCode != http.StatusServiceUnavailable || receipt.Delivered {
		t.Fatalf("calls=%d receipt=%+v", calls.Load(), receipt)
	}
}

func TestWebhookSinkNetworkErrorIsRetryable(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	target := server.URL + "/hook"
	client := server.Client()
	server.Close()

	d := validDescriptor()
	d.Target = target
	receipt, err := newTestSink(t, client, 2).Deliver(context.Background(), d)
	var deliveryErr *DeliveryError
	if !errors.As(err, &deliveryErr) {
		t.Fatalf("Deliver() error = %v, want *DeliveryError", err)
	}
	if deliveryErr.Code != "retry_exhausted" || !deliveryErr.Retryable {
		t.Fatalf("delivery error = %+v", deliveryErr)
	}
	if receipt.Attempts != 2 || receipt.Delivered {
		t.Fatalf("receipt = %+v", receipt)
	}
}

func TestWebhookSinkStopsOnCanceledContext(t *testing.T) {
	var calls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
	}))
	defer server.Close()

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	d := validDescriptor()
	d.Target = server.URL + "/hook"
	receipt, err := newTestSink(t, server.Client(), 3).Deliver(ctx, d)
	var deliveryErr *DeliveryError
	if !errors.As(err, &deliveryErr) {
		t.Fatalf("Deliver() error = %v, want *DeliveryError", err)
	}
	if deliveryErr.Code != "context_canceled" || !deliveryErr.Retryable {
		t.Fatalf("delivery error = %+v", deliveryErr)
	}
	if calls.Load() != 0 || receipt.Attempts != 0 {
		t.Fatalf("calls=%d receipt=%+v", calls.Load(), receipt)
	}
}

func TestWebhookSinkRejectsNonWebhookChannel(t *testing.T) {
	d := Descriptor{IdempotencyKey: "im:session-a", Channel: ChannelIM, Target: "channel-42", Body: "hi"}
	receipt, err := newTestSink(t, nil, 0).Deliver(context.Background(), d)
	var deliveryErr *DeliveryError
	if !errors.As(err, &deliveryErr) {
		t.Fatalf("Deliver() error = %v, want *DeliveryError", err)
	}
	if deliveryErr.Code != "unsupported_channel" || deliveryErr.Retryable || !errors.Is(err, ErrUnsupportedChannel) {
		t.Fatalf("delivery error = %+v", deliveryErr)
	}
	if receipt.Attempts != 0 || receipt.Delivered {
		t.Fatalf("receipt = %+v", receipt)
	}
}

func TestWebhookSinkValidatesBeforeHTTP(t *testing.T) {
	var calls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
	}))
	defer server.Close()

	d := validDescriptor()
	d.Target = server.URL + "/hook"
	d.Body = ""
	if _, err := newTestSink(t, server.Client(), 3).Deliver(context.Background(), d); !errors.Is(err, ErrInvalidDescriptor) {
		t.Fatalf("Deliver() error = %v, want ErrInvalidDescriptor", err)
	}
	if calls.Load() != 0 {
		t.Fatalf("server calls = %d, want 0", calls.Load())
	}
}

func TestWebhookSinkErrorDoesNotLeakTargetOrPayload(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		_, _ = io.WriteString(w, "receiver-secret")
	}))
	defer server.Close()

	d := validDescriptor()
	d.Target = server.URL + "/hooks/secret-path"
	d.Body = "payload-secret"
	_, err := newTestSink(t, server.Client(), 1).Deliver(context.Background(), d)
	if err == nil {
		t.Fatal("Deliver() error = nil, want terminal failure")
	}
	message := err.Error()
	for _, secret := range []string{"secret-path", "payload-secret", "receiver-secret"} {
		if strings.Contains(message, secret) {
			t.Fatalf("error leaked %q: %s", secret, message)
		}
	}
}

func TestNewWebhookSinkDefaultsAndValidation(t *testing.T) {
	if _, err := NewWebhookSink(WebhookConfig{MaxAttempts: -1}); !errors.Is(err, ErrInvalidConfig) {
		t.Fatalf("NewWebhookSink() error = %v, want ErrInvalidConfig", err)
	}
	sink, err := NewWebhookSink(WebhookConfig{})
	if err != nil {
		t.Fatalf("NewWebhookSink() error = %v", err)
	}
	if sink.maxAttempts != defaultMaxAttempts || sink.client == nil || sink.backoff == nil {
		t.Fatalf("defaults not applied: attempts=%d", sink.maxAttempts)
	}
	if sink.client.Timeout != defaultTimeout {
		t.Fatalf("default timeout = %v, want %v", sink.client.Timeout, defaultTimeout)
	}
}

func TestDefaultBackoffIsBounded(t *testing.T) {
	if got := defaultBackoff(0); got != 100*time.Millisecond {
		t.Fatalf("defaultBackoff(0) = %v", got)
	}
	if got := defaultBackoff(10); got != 5*time.Second {
		t.Fatalf("defaultBackoff(10) = %v", got)
	}
}
