package main

import (
	"context"
	"encoding/json"
	"log"
	"os"

	"github.com/Xindorgi/lab_13_var_4/internal/models"
	"github.com/Xindorgi/lab_13_var_4/internal/natsutil"
	"github.com/Xindorgi/lab_13_var_4/internal/tracing"
	"github.com/nats-io/nats.go"
)

func main() {
	serviceName := env("OTEL_SERVICE_NAME", "similarity")
	natsURL := env("NATS_URL", nats.DefaultURL)
	otelEndpoint := env("OTEL_EXPORTER_OTLP_ENDPOINT", "localhost:4317")

	tp, err := tracing.InitTracer(serviceName, otelEndpoint)
	if err != nil {
		log.Fatalf("failed to init tracer: %v", err)
	}
	defer tp.Shutdown(context.Background())

	agent, err := natsutil.NewAgent(serviceName, natsURL)
	if err != nil {
		log.Fatalf("failed to connect to NATS: %v", err)
	}
	defer agent.Conn.Close()

	agent.SubscribeMiddleware("tasks.similar", func(ctx context.Context, msg *nats.Msg) {
		var task models.Task
		if err := json.Unmarshal(msg.Data, &task); err != nil {
			log.Printf("similarity: unmarshal error: %v", err)
			return
		}
		log.Printf("Similarity received task %s (user %s)", task.ID, task.UserID)

		task.SimilarUsers = []string{"user_42", "user_77", "user_99"}
		task.Status = "similarity_processed"

		nextData, err := json.Marshal(task)
		if err != nil {
			log.Printf("similarity: marshal error: %v", err)
			return
		}

		if err := agent.Publish(ctx, "tasks.result", nextData); err != nil {
			log.Printf("similarity: publish error: %v", err)
		}
	})

	log.Printf("Similarity agent started, listening on tasks.similar")
	select {}
}

func env(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
