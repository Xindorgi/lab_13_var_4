package main

import (
	"context"
	"encoding/json"
	"log"
	"math/rand"
	"os"
	"time"

	"github.com/Xindorgi/lab_13_var_4/internal/models"
	"github.com/Xindorgi/lab_13_var_4/internal/natsutil"
	"github.com/Xindorgi/lab_13_var_4/internal/tracing"
	"github.com/nats-io/nats.go"
)

func main() {
	serviceName := env("OTEL_SERVICE_NAME", "similarity")
	natsURL := env("NATS_URL", nats.DefaultURL)
	otelEndpoint := env("OTEL_EXPORTER_OTLP_ENDPOINT", "localhost:4317")
	agentID := env("AGENT_ID", randomID())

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

	log.Printf("Similarity agent %s started", agentID)

	agent.SubscribeMiddleware("auction.request", func(ctx context.Context, msg *nats.Msg) {
		var task models.Task
		if err := json.Unmarshal(msg.Data, &task); err != nil {
			log.Printf("sim %s: unmarshal auction request error: %v", agentID, err)
			return
		}
		log.Printf("sim %s received auction request for task %s", agentID, task.ID)

		cost := rand.Intn(100) + 1
		bid := map[string]interface{}{
			"agent_id": agentID,
			"cost":     cost,
			"task_id":  task.ID,
		}
		bidData, _ := json.Marshal(bid)
		subject := "auction.bid." + agentID
		if err := agent.Publish(ctx, subject, bidData); err != nil {
			log.Printf("sim %s: publish bid error: %v", agentID, err)
		} else {
			log.Printf("sim %s bid %d for task %s", agentID, cost, task.ID)
		}
	})

	winSubj := "auction.win." + agentID
	agent.SubscribeMiddleware(winSubj, func(ctx context.Context, msg *nats.Msg) {
		var task models.Task
		if err := json.Unmarshal(msg.Data, &task); err != nil {
			log.Printf("sim %s: unmarshal win task error: %v", agentID, err)
			return
		}
		log.Printf("sim %s WON auction for task %s", agentID, task.ID)

		task.SimilarUsers = []string{"u_sim1", "u_sim2", "u_sim3"}
		task.Status = "similarity_processed_by_" + agentID
		result, _ := json.Marshal(task)
		if err := agent.Publish(ctx, "tasks.generator", result); err != nil {
			log.Printf("sim %s: publish result error: %v", agentID, err)
		}
	})

	select {}
}

func env(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func randomID() string {
	rand.Seed(time.Now().UnixNano())
	letters := "abcdefghijklmnopqrstuvwxyz0123456789"
	b := make([]byte, 6)
	for i := range b {
		b[i] = letters[rand.Intn(len(letters))]
	}
	return "sim-" + string(b)
}
