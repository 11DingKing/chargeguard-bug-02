package charging

import (
	"context"
	"errors"
	"testing"
)

func TestTaskBehavior(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	err := RunTask(ctx, 100)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected cancellation, got %v", err)
	}
}
