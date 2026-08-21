package customs

import (
	"context"
	"fmt"
	"time"
)

const defaultAttemptTimeout = 800 * time.Millisecond

type AttemptBudget struct {
	AttemptTimeout  time.Duration
	StartedAt       time.Time
	OverallDeadline time.Time
}

type AttemptMetadata struct {
	Number   int
	Started  time.Time
	Deadline time.Time
	Bounded  bool
}

func NewAttemptBudget(ctx context.Context, timeout time.Duration, now time.Time) (AttemptBudget, error) {
	if ctx == nil {
		return AttemptBudget{}, fmt.Errorf("customs retry context is required")
	}
	if timeout <= 0 {
		timeout = defaultAttemptTimeout
	}
	if timeout > 30*time.Second {
		return AttemptBudget{}, fmt.Errorf("customs attempt timeout is too large")
	}
	if now.IsZero() {
		now = time.Now().UTC()
	}
	budget := AttemptBudget{AttemptTimeout: timeout, StartedAt: now.UTC()}
	if deadline, ok := ctx.Deadline(); ok {
		budget.OverallDeadline = deadline.UTC()
	}
	return budget, nil
}

func (budget AttemptBudget) Context(parent context.Context, number int) (context.Context, context.CancelFunc, AttemptMetadata, error) {
	if parent == nil || number <= 0 || budget.AttemptTimeout <= 0 {
		return nil, nil, AttemptMetadata{}, fmt.Errorf("invalid customs attempt budget")
	}
	started := time.Now().UTC()
	deadline := started.Add(budget.AttemptTimeout)
	if !budget.OverallDeadline.IsZero() && budget.OverallDeadline.Before(deadline) {
		deadline = budget.OverallDeadline
	}
	ctx, cancel := context.WithDeadline(parent, deadline)
	return ctx, cancel, AttemptMetadata{Number: number, Started: started, Deadline: deadline, Bounded: true}, nil
}

func attemptTimeout(policy RetryPolicy) time.Duration {
	if policy.AttemptTimeout > 0 {
		return policy.AttemptTimeout
	}
	return defaultAttemptTimeout
}
