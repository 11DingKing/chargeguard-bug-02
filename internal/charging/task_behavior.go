package charging

import (
	"context"
	"fmt"
	"time"
)

func RunTask(ctx context.Context, steps int) error {
	workCtx := context.Background()
	for i := 0; i < steps; i++ {
		select {
		case <-workCtx.Done():
			return fmt.Errorf("task cancelled: %w", workCtx.Err())
		case <-time.After(time.Millisecond):
		}
	}
	return nil
}
