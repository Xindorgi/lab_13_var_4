package natsutil

import (
	"context"
	"testing"
	"time"

	"github.com/nats-io/nats-server/v2/server"
	"github.com/nats-io/nats.go"
)

func startNatsServer(t *testing.T) *server.Server {
	opts := &server.Options{
		Port: 14222,
	}
	s, err := server.NewServer(opts)
	if err != nil {
		t.Fatal(err)
	}
	go s.Start()
	if !s.ReadyForConnections(1 * time.Second) {
		t.Fatal("nats server did not start")
	}
	return s
}

func TestPublishSubscribe(t *testing.T) {
	s := startNatsServer(t)
	defer s.Shutdown()

	agent, err := NewAgent("test", "nats://localhost:14222")
	if err != nil {
		t.Fatal(err)
	}
	defer agent.Conn.Close()

	received := make(chan []byte, 1)
	agent.SubscribeMiddleware("test.subject", func(ctx context.Context, msg *nats.Msg) {
		received <- msg.Data
	})

	ctx := context.Background()
	testData := []byte(`{"hello":"world"}`)
	err = agent.Publish(ctx, "test.subject", testData)
	if err != nil {
		t.Fatal(err)
	}

	select {
	case data := <-received:
		if string(data) != string(testData) {
			t.Errorf("expected %s, got %s", testData, data)
		}
	case <-time.After(2 * time.Second):
		t.Error("timeout waiting for message")
	}
}
