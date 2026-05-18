package main

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"os"
	"sync"
	"time"

	"github.com/Xindorgi/lab_13_var_4/internal/models"
	"github.com/Xindorgi/lab_13_var_4/internal/natsutil"
	"github.com/Xindorgi/lab_13_var_4/internal/tracing"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/nats-io/nats.go"
)

type bid struct {
	AgentID string `json:"agent_id"`
	Cost    int    `json:"cost"`
	TaskID  string `json:"task_id"`
}

func main() {
	serviceName := env("OTEL_SERVICE_NAME", "orchestrator")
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

	subscribeCollected(agent)
	subscribeResults(agent)

	r := chi.NewRouter()
	r.Use(middleware.Logger)
	r.Post("/task", createTaskHandler(agent))

	log.Printf("Orchestrator listening on :8080")
	log.Fatal(http.ListenAndServe(":8080", r))
}

func createTaskHandler(agent *natsutil.Agent) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx, span := agent.Tracer.Start(r.Context(), "create_task")
		defer span.End()

		var req struct {
			UserID string `json:"user_id"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "invalid request", http.StatusBadRequest)
			return
		}
		task := models.NewTask(req.UserID)
		data, err := json.Marshal(task)
		if err != nil {
			http.Error(w, "marshal error", http.StatusInternalServerError)
			return
		}
		if err := agent.Publish(ctx, "tasks.collect", data); err != nil {
			http.Error(w, "publish error", http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusAccepted)
		json.NewEncoder(w).Encode(map[string]string{"task_id": task.ID})
	}
}

func subscribeCollected(agent *natsutil.Agent) {
	agent.SubscribeMiddleware("tasks.collected", func(ctx context.Context, msg *nats.Msg) {
		var task models.Task
		if err := json.Unmarshal(msg.Data, &task); err != nil {
			log.Printf("orchestrator: unmarshal collected error: %v", err)
			return
		}
		log.Printf("Orchestrator received collected task %s, starting auction", task.ID)

		taskData, _ := json.Marshal(task)
		if err := agent.Publish(ctx, "auction.request", taskData); err != nil {
			log.Printf("orchestrator: publish auction request error: %v", err)
			return
		}

		bids := make(map[string]bid)
		mu := sync.Mutex{}
		sub, err := agent.Conn.Subscribe("auction.bid.*", func(m *nats.Msg) {
			var b bid
			if err := json.Unmarshal(m.Data, &b); err != nil {
				return
			}
			mu.Lock()
			bids[b.AgentID] = b
			mu.Unlock()
		})
		if err != nil {
			log.Printf("orchestrator: subscribe bids error: %v", err)
			return
		}
		defer sub.Unsubscribe()

		time.Sleep(1 * time.Second)

		var best *bid
		for _, b := range bids {
			if b.TaskID != task.ID {
				continue
			}
			if best == nil || b.Cost < best.Cost {
				best = &b
			}
		}

		if best == nil {
			log.Printf("orchestrator: no bids for task %s", task.ID)
			return
		}
		log.Printf("Orchestrator: winner is %s with cost %d", best.AgentID, best.Cost)

		winMsg, _ := json.Marshal(task)
		agent.Publish(ctx, "auction.win."+best.AgentID, winMsg)
	})
}

func subscribeResults(agent *natsutil.Agent) {
	agent.SubscribeMiddleware("tasks.result", func(ctx context.Context, msg *nats.Msg) {
		var task models.Task
		if err := json.Unmarshal(msg.Data, &task); err != nil {
			log.Printf("orchestrator: result unmarshal error: %v", err)
			return
		}
		log.Printf("Task %s completed: status=%s, similar=%v", task.ID, task.Status, task.SimilarUsers)
	})
}

func env(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
