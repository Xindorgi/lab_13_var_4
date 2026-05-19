package redis

import (
	"context"
	"testing"

	"github.com/alicebob/miniredis/v2"
)

func TestInitAndOperations(t *testing.T) {
	s, err := miniredis.Run()
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()

	Init(s.Addr())

	ctx := context.Background()
	val, err := Client.Incr(ctx, "test_counter").Result()
	if err != nil || val != 1 {
		t.Errorf("expected counter 1, got %d, err: %v", val, err)
	}
	Client.Set(ctx, "key", "hello", 0)
	got, _ := Client.Get(ctx, "key").Result()
	if got != "hello" {
		t.Errorf("expected 'hello', got %s", got)
	}
}
