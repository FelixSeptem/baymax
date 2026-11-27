# outbound-notification-delivery-port Specification

## Purpose
TBD - created by archiving change outbound-notification-delivery-port. Update Purpose after archive.

## Requirements

### Requirement: Outbound descriptors MUST be reference-only and bounded
`orchestration/outbounddelivery` MUST represent an outbound notification as a reference-only `Descriptor` with a bounded idempotency key, a supported channel, a channel-valid target, a bounded title and a non-empty bounded body. Validation MUST fail closed before any network call, and webhook targets MUST be absolute http(s) URLs without userinfo or fragment.

#### Scenario: oversized body
- **WHEN** a descriptor body exceeds `MaxBodyBytes`
- **THEN** `Validate` returns an error wrapping `ErrInvalidDescriptor` and the sink performs no HTTP call

#### Scenario: credentialed webhook target
- **WHEN** a webhook target embeds userinfo or a fragment
- **THEN** validation fails with `ErrInvalidDescriptor`

### Requirement: Webhook delivery MUST classify outcomes and bound retries
`WebhookSink` MUST send an `Idempotency-Key` on every attempt. It MUST treat 2xx as delivered, 408/429/5xx and network errors as retryable within `MaxAttempts`, and every other status as terminal without retry. Errors MUST expose a stable code, status and retryable flag without embedding the target path, query or payload.

#### Scenario: terminal client error
- **WHEN** the receiver returns 400
- **THEN** `Deliver` makes exactly one attempt and returns a non-retryable `http_terminal` error

#### Scenario: retry exhausted
- **WHEN** every attempt returns 503
- **THEN** `Deliver` stops at `MaxAttempts` and returns a retryable `retry_exhausted` error

#### Scenario: canceled context
- **WHEN** the context is canceled before an attempt
- **THEN** `Deliver` returns `context_canceled` without issuing a request

### Requirement: Delivery MUST NOT own service semantics
The package MUST NOT provide a notification service, a durable delivery ledger or exactly-once delivery, and it MUST NOT treat a scheduler terminal state or mailbox acknowledgement as delivery. Delivery retries MUST remain separate from task retries and mailbox redelivery; receivers must deduplicate by idempotency key.

#### Scenario: non-webhook channel
- **WHEN** a `webhook` sink receives an `im` descriptor
- **THEN** it returns a terminal `unsupported_channel` error and performs no HTTP call

#### Scenario: repeated delivery
- **WHEN** the same descriptor is delivered twice
- **THEN** both calls may reach the receiver and no package-level ledger prevents the second attempt
