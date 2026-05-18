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
	serviceName := os.Getenv("OTEL_SERVICE_NAME")
	if serviceName == "" {
		serviceName = "collector"
	}
	natsURL := os.Getenv("NATS_URL")
	if natsURL == "" {
		natsURL = "nats://localhost:4222"
	}
	otelEndpoint := os.Getenv("OTEL_EXPORTER_OTLP_ENDPOINT")
	if otelEndpoint == "" {
		otelEndpoint = "localhost:4317"
	}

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

	agent.SubscribeMiddleware("tasks.collect", func(ctx context.Context, msg *nats.Msg) {
		var task models.Task
		if err := json.Unmarshal(msg.Data, &task); err != nil {
			log.Printf("unmarshal error: %v", err)
			return
		}
		log.Printf("Collector received task %s for user %s", task.ID, task.UserID)

		task.Profile = "fake_profile_" + task.UserID

		nextData, err := json.Marshal(task)
		if err != nil {
			log.Printf("marshal error: %v", err)
			return
		}
		if err := agent.Publish(ctx, "tasks.collected", nextData); err != nil {
			log.Printf("collector: publish collected error: %v", err)
		}
	})

	log.Printf("Collector started, listening on tasks.collect")
	select {}
}
