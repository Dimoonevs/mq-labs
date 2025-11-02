package main

import (
	"log"
	"os"

	amqp "github.com/rabbitmq/amqp091-go"
	pb "example.com/mq-lab/shared/pb"
	"google.golang.org/protobuf/proto"
)

func main() {
	url := getenv("RABBIT_URL", "amqp://guest:guest@localhost:5672/")
	queue := getenv("RABBIT_QUEUE", "orders.q")
	bindEx := getenv("RABBIT_BIND_EXCHANGE", "orders.fanout")

	conn, err := amqp.Dial(url)
	if err != nil {
		log.Fatalf("dial: %v", err)
	}
	defer conn.Close()

	ch, err := conn.Channel()
	if err != nil {
		log.Fatalf("channel: %v", err)
	}
	defer ch.Close()

	if _, err := ch.QueueDeclare(queue, true, false, false, false, nil); err != nil {
		log.Fatalf("queue: %v", err)
	}
	if err := ch.QueueBind(queue, "", bindEx, false, nil); err != nil {
		log.Fatalf("bind: %v", err)
	}

	msgs, err := ch.Consume(queue, "", true, false, false, false, nil)
	if err != nil {
		log.Fatalf("consume: %v", err)
	}
	log.Printf("worker-rabbit: consuming queue=%s", queue)

	for msg := range msgs {
		var o pb.Order
		if err := proto.Unmarshal(msg.Body, &o); err != nil {
			log.Printf("unmarshal err: %v", err)
			continue
		}
		log.Printf("[RABBIT] order id=%s user=%s amount=%d created=%d",
			o.Id, o.UserId, o.AmountCents, o.CreatedUnix)
	}
}

func getenv(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}