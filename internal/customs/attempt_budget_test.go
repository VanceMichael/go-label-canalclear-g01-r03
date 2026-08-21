package customs

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"
)

type timeoutThenAcceptGateway struct {
	mu       sync.Mutex
	attempts int
}

func (gateway *timeoutThenAcceptGateway) Submit(ctx context.Context, _ Declaration) (Decision, error) {
	if err := ctx.Err(); err != nil {
		return Decision{}, err
	}
	gateway.mu.Lock()
	gateway.attempts++
	attempt := gateway.attempts
	gateway.mu.Unlock()
	if attempt == 1 {
		<-ctx.Done()
		return Decision{}, errors.New("temporary gateway timeout")
	}
	return Decision{Reference: "retry-accepted", Status: DecisionAccepted, DecidedAt: time.Now().UTC()}, nil
}

func TestCustomsSubmissionRetriesWithinOverallDeadline(t *testing.T) {
	next := &timeoutThenAcceptGateway{}
	overall, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	gateway := RetryingGateway{
		Next:   next,
		Policy: RetryPolicy{Attempts: 2, Backoff: time.Millisecond, Maximum: time.Millisecond, AttemptTimeout: 30 * time.Millisecond},
		Sleep:  func(context.Context, time.Duration) error { return nil },
	}
	decision, err := gateway.Submit(overall, declaration())
	if err != nil || decision.Reference != "retry-accepted" {
		t.Fatalf("decision=%+v err=%v", decision, err)
	}
	next.mu.Lock()
	attempts := next.attempts
	next.mu.Unlock()
	if attempts != 2 {
		t.Fatalf("gateway attempts=%d, want 2 while overall context remains active", attempts)
	}
	if err := overall.Err(); err != nil {
		t.Fatalf("overall context ended before retry: %v", err)
	}
}
