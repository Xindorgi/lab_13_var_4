package main

import (
	"context"
	"encoding/json"
	"log"
	"os"

	"github.com/Xindorgi/lab_13_var_4/internal/models"
	"github.com/Xindorgi/lab_13_var_4/internal/natsutil"
	"github.com/Xindorgi/lab_13_var_4/internal/redis"
	"github.com/Xindorgi/lab_13_var_4/internal/tracing"
	"github.com/nats-io/nats.go"
)

func main() {
	serviceName := env("OTEL_SERVICE_NAME", "evaluator")
	natsURL := env("NATS_URL", nats.DefaultURL)
	otelEndpoint := env("OTEL_EXPORTER_OTLP_ENDPOINT", "localhost:4317")
	redisAddr := env("REDIS_ADDR", "localhost:6379")

	tp, err := tracing.InitTracer(serviceName, otelEndpoint)
	if err != nil {
		log.Fatalf("failed to init tracer: %v", err)
	}
	defer tp.Shutdown(context.Background())

	redis.Init(redisAddr)

	agent, err := natsutil.NewAgent(serviceName, natsURL)
	if err != nil {
		log.Fatalf("failed to connect to NATS: %v", err)
	}
	defer agent.Conn.Close()

	agent.SubscribeMiddleware("tasks.evaluate", func(ctx context.Context, msg *nats.Msg) {
		var task models.Task
		if err := json.Unmarshal(msg.Data, &task); err != nil {
			log.Printf("evaluator: unmarshal error: %v", err)
			return
		}
		log.Printf("Evaluator received task %s, status: %s", task.ID, task.Status)

		count, _ := redis.Client.Incr(ctx, "tasks_evaluated").Result()
		log.Printf("Total tasks evaluated: %d", count)
		redis.Client.Set(ctx, "last_task_id", task.ID, 0)

		if err := agent.Publish(ctx, "tasks.llm.process", msg.Data); err != nil {
			log.Printf("evaluator: publish to llm error: %v", err)
		}
	})

	agent.SubscribeMiddleware("tasks.llm.result", func(ctx context.Context, msg *nats.Msg) {
		var res struct {
			TaskID    string `json:"task_id"`
			LLMOutput string `json:"llm_output"`
		}
		if err := json.Unmarshal(msg.Data, &res); err != nil {
			log.Printf("evaluator: llm result unmarshal error: %v", err)
			return
		}
		log.Printf("Evaluator received LLM result for task %s", res.TaskID)
		redis.Client.Set(ctx, "last_llm_output", res.LLMOutput, 0)

		finalMsg := map[string]interface{}{
			"task_id":    res.TaskID,
			"status":     "completed",
			"llm_output": res.LLMOutput,
		}
		finalData, _ := json.Marshal(finalMsg)
		agent.Publish(ctx, "tasks.result", finalData)
	})

	log.Printf("Evaluator started, listening on tasks.result")
	select {}
}

func env(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
