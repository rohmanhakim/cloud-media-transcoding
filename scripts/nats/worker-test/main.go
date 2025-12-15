package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/nats-io/nats.go"
)

// scripts/nats/worker-test/main.go
func main() {
	natsurl := "nats://localhost:4222"
	subjects := []string{"jobs.transcode.*"}
	durable := "worker-test"

	nc := Connect(natsurl)

	defer nc.Close()

	js, err := nc.JetStream(nats.PublishAsyncMaxPending(256))
	if err != nil {
		log.Fatal(err)
	}

	sub, err := js.PullSubscribe(subjects[0], durable, nats.PullMaxWaiting(128))
	if err != nil {
		log.Fatal(err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	for {
		select {
		case <-ctx.Done():
			return
		default:
		}

		msgs, err := sub.Fetch(1, nats.Context(ctx))
		if err != nil {
			log.Fatal(err)
		}

		for _, msg := range msgs {
			fmt.Printf("Received message: %s\n", msg.Data)
			msg.Ack()
		}
	}
}

func Connect(natsUrl string) *nats.Conn {
	nc, err := nats.Connect(natsUrl)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("Connected to NATS")
	return nc
}
