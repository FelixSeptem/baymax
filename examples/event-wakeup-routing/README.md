# Event wakeup routing example

Status: offline composition example. It needs no provider, Redis or live endpoint.

Run from the repository root: `go run ./examples/event-wakeup-routing`.

## Semantic anchor

`wakeup.plan.ready` / `wakeup.plan.rejected`. An external event carries only a
bounded event/source identity and a deterministic session/thread routing key.
The router resolves the session's owning instance through the existing
`instanceregistry` affinity contract and returns an admission intent for the
host. It never calls an executor, acknowledges the event, advances a source
cursor or submits the intent itself.

## Runtime path

`event -> wakeuprouting.Router -> instanceregistry.ResolveSession + List ->
AdmissionIntent -> host (AdmitHostPlan or runtime input admission)`.

The host owns submission, idempotency CAS and business commit. `IdempotencyKey`
is derived deterministically from source, event, session and thread so the same
wakeup can be replayed without inventing a second identity.

## Expected markers

- Bound session: `wakeup.plan.ready session=session-a thread=main instance=instance-1 endpoint=grpc://instance-1 ...`
- Unbound session: `wakeup.plan.rejected session=session-b reason=no_affinity`
- Always: `wakeup.side_effects none: handler=not_invoked ack=not_sent cursor=unchanged`

## Boundaries

- No global dispatcher, message bus or cross-tenant scheduler.
- A wakeup is not execution, acknowledgement or business commit.
- No affinity/liveness evidence means fail-closed (`no_affinity`, `affinity_lost`, `affinity_unavailable`); the router never picks an arbitrary live instance.
- Cross-machine routing still requires the registry/fencing evidence described in the Redis coordination guide.

Rollback: remove the example and the `orchestration/wakeuprouting` package; no
runtime configuration, diagnostics or persisted state changes are involved.