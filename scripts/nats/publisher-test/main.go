package main

// scripts/nats/publisher-test/main.go
import (
	"fmt"
	"log"

	"github.com/nats-io/nats.go"
)

func main() {
	natsurl := "nats://localhost:4222"
	message := "Hello World !!!!!!"

	subjects := []string{"jobs.transcode.video"}
	nc := Connect(natsurl)
	js, err := nc.JetStream(nats.PublishAsyncMaxPending(256))
	if err != nil {
		log.Fatal(err)
	}

	js.Publish(subjects[0], []byte(message))
	defer nc.Close()

	fmt.Printf("Message published: %s\n", message)

}

func Connect(natsUrl string) *nats.Conn {
	nc, err := nats.Connect(natsUrl)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("Connected to NATS")
	return nc
}
