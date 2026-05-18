package main

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"os"

	"github.com/Xindorgi/lab_13_var_4/internal/models"
	"github.com/Xindorgi/lab_13_var_4/internal/natsutil"
	"github.com/Xindorgi/lab_13_var_4/internal/tracing"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/nats-io/nats.go"
)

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

	subscribeToResults(agent)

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

func subscribeToResults(agent *natsutil.Agent) {
	agent.SubscribeMiddleware("tasks.result", func(ctx context.Context, msg *nats.Msg) {
		var task models.Task
		if err := json.Unmarshal(msg.Data, &task); err != nil {
			log.Printf("orchestrator: result unmarshal error: %v", err)
			return
		}
		log.Printf("Task %s completed with status: %s, similar users: %v",
			task.ID, task.Status, task.SimilarUsers)
	})
}

func env(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
