package main

import (
	"context"
	"log"
	"os"
	"time"

	"github.com/segmentio/kafka-go"
	pb "example.com/mq-lab/shared/pb"
	"google.golang.org/protobuf/proto"
)

func main() {
	brokers := getenv("KAFKA_BROKERS", "localhost:9092")
	topic := getenv("KAFKA_TOPIC", "orders")
	group := getenv("KAFKA_GROUP", "orders-consumer")

	r := kafka.NewReader(kafka.ReaderConfig{
		Brokers:        []string{brokers},
		Topic:          topic,
		GroupID:        group,
		MinBytes:       1,
		MaxBytes:       10e6,
		CommitInterval: time.Second,
	})
	defer r.Close()

	log.Printf("worker-kafka: consuming topic=%s group=%s", topic, group)

	for {
		m, err := r.ReadMessage(context.Background())
		if err != nil {
			log.Printf("read err: %v", err)
			time.Sleep(time.Second)
			continue
		}
		var o pb.Order
		if err := proto.Unmarshal(m.Value, &o); err != nil {
			log.Printf("unmarshal err: %v", err)
			continue
		}
		log.Printf("[KAFKA] order id=%s user=%s amount=%d created=%d",
			o.Id, o.UserId, o.AmountCents, o.CreatedUnix)
	}
}

func getenv(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}