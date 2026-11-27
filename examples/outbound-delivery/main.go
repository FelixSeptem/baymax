package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"time"

	"github.com/FelixSeptem/baymax/orchestration/outbounddelivery"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run() error {
	mux := http.NewServeMux()
	mux.HandleFunc("/hooks/ok", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusAccepted)
	})
	mux.HandleFunc("/hooks/reject", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
	})
	server := httptest.NewServer(mux)
	defer server.Close()

	sink, err := outbounddelivery.NewWebhookSink(outbounddelivery.WebhookConfig{
		MaxAttempts: 3,
		Backoff:     func(int) time.Duration { return 0 },
	})
	if err != nil {
		return err
	}

	ok := outbounddelivery.Descriptor{
		IdempotencyKey: "notify:session-a:run-1",
		Channel:        outbounddelivery.ChannelWebhook,
		Target:         server.URL + "/hooks/ok",
		Title:          "Run finished",
		Body:           "session-a run-1 finished",
	}
	receipt, err := sink.Deliver(context.Background(), ok)
	if err != nil {
		return err
	}
	fmt.Printf("outbound.delivery outcome=delivered attempts=%d status=%d target=%s\n",
		receipt.Attempts, receipt.StatusCode, outbounddelivery.RedactedTarget(ok.Target))

	rejected := ok
	rejected.Target = server.URL + "/hooks/reject"
	receipt, err = sink.Deliver(context.Background(), rejected)
	var deliveryErr *outbounddelivery.DeliveryError
	code := "-"
	retryable := false
	if errors.As(err, &deliveryErr) {
		code = deliveryErr.Code
		retryable = deliveryErr.Retryable
	}
	fmt.Printf("outbound.delivery outcome=terminal code=%s status=%d retryable=%t attempts=%d\n",
		code, receipt.StatusCode, retryable, receipt.Attempts)
	fmt.Println("outbound.side_effects notification_service=none ledger=none exactly_once=no retry_owner=host scheduler_terminal=not_delivery")
	return nil
}
