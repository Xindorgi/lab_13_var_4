package main

import (
	"fmt"
	"log"
	"os"
	"os/exec"
	"strings"
	"sync"
	"time"

	"github.com/nats-io/nats.go"
)

var (
	mu            sync.Mutex
	requestCount  int
	lastScaleTime time.Time
	scaleCooldown = 30 * time.Second
	maxInstances  = 3
	threshold     = 2
	networkName   string
	imageName     string
)

func main() {
	imageName = env("SIMILARITY_IMAGE", "lab_13-similarity")
	networkName = env("NETWORK_NAME", "lab_13_default")
	checkInterval := 15 * time.Second

	natsURL := env("NATS_URL", "nats://localhost:4222")
	nc, err := nats.Connect(natsURL)
	if err != nil {
		log.Fatalf("autoscaler: failed to connect to NATS: %v", err)
	}
	defer nc.Close()

	nc.Subscribe("auction.request", func(msg *nats.Msg) {
		mu.Lock()
		requestCount++
		mu.Unlock()
	})

	log.Printf("Autoscaler started, monitoring auction.request")

	ticker := time.NewTicker(checkInterval)
	defer ticker.Stop()

	for range ticker.C {
		mu.Lock()
		count := requestCount
		requestCount = 0
		mu.Unlock()

		running, err := countRunningContainers()
		if err != nil {
			log.Printf("autoscaler: failed to get running containers: %v", err)
			continue
		}

		log.Printf("Requests in last %v: %d, running instances: %d", checkInterval, count, running)

		if count > threshold && running < maxInstances && time.Since(lastScaleTime) > scaleCooldown {
			log.Printf("Scaling UP: launching new similarity container")
			err := launchContainer()
			if err != nil {
				log.Printf("autoscaler: failed to launch container: %v", err)
			} else {
				lastScaleTime = time.Now()
			}
		}
	}
}

func countRunningContainers() (int, error) {
	cmd := exec.Command("docker", "ps", "--filter", "ancestor="+imageName, "--format", "{{.ID}}")
	out, err := cmd.Output()
	if err != nil {
		return 0, err
	}
	ids := strings.Split(strings.TrimSpace(string(out)), "\n")
	count := 0
	for _, id := range ids {
		if id != "" {
			count++
		}
	}
	return count, nil
}

func launchContainer() error {

	name := fmt.Sprintf("similarity-autoscale-%d", time.Now().UnixNano())
	cmd := exec.Command("docker", "run",
		"-d",
		"--network", networkName,
		"--name", name,
		"-e", "AGENT_ID="+name,
		"-e", "NATS_URL=nats://nats:4222",
		"-e", "OTEL_EXPORTER_OTLP_ENDPOINT=jaeger:4317",
		"-e", "OTEL_SERVICE_NAME=similarity-"+name,
		imageName,
	)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

func env(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
