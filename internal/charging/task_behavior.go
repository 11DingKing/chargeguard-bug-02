package charging

import (
	"context"
	"fmt"
	"time"
)

func RunTask(ctx context.Context, steps int) error {
	if steps <= 0 {
		return nil
	}
	for i := 0; i < steps; i++ {
		select {
		case <-ctx.Done():
			return fmt.Errorf("task cancelled: %w", ctx.Err())
		case <-time.After(time.Millisecond):
		}
	}
	return nil
}
