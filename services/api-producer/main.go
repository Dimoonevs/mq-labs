package main

import (
	"encoding/json"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/segmentio/kafka-go"
	amqp "github.com/rabbitmq/amqp091-go"

	pb "example.com/mq-lab/shared/pb"
	"google.golang.org/protobuf/proto"
)

type OrderIn struct {
	ID          string `json:"id"`
	UserID      string `json:"user_id"`
	AmountCents int64  `json:"amount_cents"`
}

func main() {
	kWriter := &kafka.Writer{
		Addr:         kafka.TCP(getenv("KAFKA_BROKERS", "localhost:9092")),
		Topic:        getenv("KAFKA_TOPIC", "orders"),
		Balancer:     &kafka.LeastBytes{},
		RequiredAcks: kafka.RequireAll,
	}
	defer kWriter.Close()

	conn, err := amqp.Dial(getenv("RABBIT_URL", "amqp://guest:guest@localhost:5672/"))
	if err != nil {
		log.Fatalf("rabbit dial: %v", err)
	}
	defer conn.Close()

	ch, err := conn.Channel()
	if err != nil {
		log.Fatalf("rabbit channel: %v", err)
	}
	defer ch.Close()

	ex := getenv("RABBIT_EXCHANGE", "orders.fanout")
	kind := getenv("RABBIT_KIND", "fanout")
	if err := ch.ExchangeDeclare(ex, kind, true, false, false, false, nil); err != nil {
		log.Fatalf("declare exchange: %v", err)
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/publish", func(w http.ResponseWriter, r *http.Request) {
		var in OrderIn
		if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
			http.Error(w, "bad json", http.StatusBadRequest)
			return
		}
		msg := &pb.Order{
			Id:          in.ID,
			UserId:      in.UserID,
			AmountCents: in.AmountCents,
			CreatedUnix: time.Now().Unix(),
		}
		payload, err := proto.Marshal(msg)
		if err != nil {
			http.Error(w, "proto marshal error", http.StatusInternalServerError)
			return
		}

		if err := kWriter.WriteMessages(r.Context(), kafka.Message{Value: payload}); err != nil {
			log.Printf("kafka write error: %v", err)
		}

		if err := ch.PublishWithContext(r.Context(), ex, "", false, false, amqp.Publishing{
			ContentType: "application/x-protobuf",
			Body:        payload,
		}); err != nil {
			log.Printf("rabbit publish error: %v", err)
		}

		w.WriteHeader(http.StatusAccepted)
		_, _ = w.Write([]byte(`{"status":"ok"}`))
	})

	addr := ":8080"
	log.Printf("api-producer listening on %s", addr)
	log.Fatal(http.ListenAndServe(addr, mux))
}

func getenv(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}