// Command event-wakeup-routing shows the offline composition of an external
// event, session/thread routing key, instance affinity and an admission plan.
// It never executes a handler, acknowledges the event or advances a cursor.
package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"time"

	"github.com/FelixSeptem/baymax/orchestration/instanceregistry"
	"github.com/FelixSeptem/baymax/orchestration/wakeuprouting"
)

func main() {
	ctx := context.Background()
	registry := instanceregistry.NewMemoryRegistry()
	for _, instance := range []struct{ id, endpoint string }{
		{"instance-1", "grpc://instance-1"},
		{"instance-2", "grpc://instance-2"},
	} {
		if err := registry.Register(ctx, instance.id, instance.endpoint, time.Hour); err != nil {
			log.Fatal(err)
		}
	}
	if err := registry.BindSession(ctx, "session-a", "instance-1", time.Hour); err != nil {
		log.Fatal(err)
	}
	router, err := wakeuprouting.NewRouter(registry, registry)
	if err != nil {
		log.Fatal(err)
	}
	key, err := wakeuprouting.NewRoutingKey("session-a", "main")
	if err != nil {
		log.Fatal(err)
	}
	intent, err := router.Plan(ctx, wakeuprouting.Event{
		EventID: "event-1", SourceID: "source-1", Key: key, ReceivedAt: time.Now().UTC(),
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("wakeup.plan.ready session=%s thread=%s instance=%s endpoint=%s idempotency=%s\n",
		intent.SessionID, intent.ThreadID, intent.InstanceID, intent.Endpoint, intent.IdempotencyKey)

	unbound, err := wakeuprouting.NewRoutingKey("session-b", "")
	if err != nil {
		log.Fatal(err)
	}
	if _, err := router.Plan(ctx, wakeuprouting.Event{
		EventID: "event-2", SourceID: "source-1", Key: unbound, ReceivedAt: time.Now().UTC(),
	}); err != nil {
		if errors.Is(err, wakeuprouting.ErrNoAffinity) {
			fmt.Println("wakeup.plan.rejected session=session-b reason=no_affinity")
		} else {
			log.Fatal(err)
		}
	}
	fmt.Println("wakeup.side_effects none: handler=not_invoked ack=not_sent cursor=unchanged")
}
