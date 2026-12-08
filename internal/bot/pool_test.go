package bot

import (
	"context"
	"encoding/json"
	"sync/atomic"
	"testing"
	"time"
)

func TestPoolBoundsConcurrencyAndCancelsWork(t *testing.T) {
	pool := NewPool(context.Background(), 0)
	defer pool.Close()
	started := make(chan struct{}, Workers)
	finished := make(chan struct{}, Workers)
	var active, peak, replies, executed atomic.Int32
	plan := Plan{selectAction: func(ctx context.Context) json.RawMessage {
		executed.Add(1)
		peak.Store(max(peak.Load(), active.Add(1)))
		started <- struct{}{}
		<-ctx.Done()
		active.Add(-1)
		finished <- struct{}{}
		return json.RawMessage(`{}`)
	}}
	reply := func(json.RawMessage) { replies.Add(1) }
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	for range Workers {
		if !pool.TrySubmit(ctx, plan, reply) {
			t.Fatal("worker rejected a job")
		}
		select {
		case <-started:
		case <-time.After(time.Second):
			t.Fatal("worker did not start")
		}
	}
	for range queueCapacity {
		if !pool.TrySubmit(ctx, plan, reply) {
			t.Fatal("queue filled early")
		}
	}
	if pool.TrySubmit(ctx, plan, reply) {
		t.Fatal("queue exceeded its limit")
	}
	cancel()
	for range Workers {
		select {
		case <-finished:
		case <-time.After(time.Second):
			t.Fatal("work did not exit after cancellation")
		}
	}
	pool.Close()
	if peak.Load() != Workers || executed.Load() != Workers || replies.Load() != 0 || len(pool.queue) != 0 {
		t.Fatalf("peak %d, executed %d, replies %d, retained jobs %d", peak.Load(), executed.Load(), replies.Load(), len(pool.queue))
	}
}

func TestPoolShutdownAndDecisionDeadline(t *testing.T) {
	pool := NewPool(context.Background(), 0)
	defer pool.Close()
	finished := make(chan error, 1)
	started := make(chan struct{}, 1)
	plan := Plan{selectAction: func(ctx context.Context) json.RawMessage {
		started <- struct{}{}
		<-ctx.Done()
		finished <- ctx.Err()
		return nil
	}}
	var replies atomic.Int32
	reply := func(json.RawMessage) { replies.Add(1) }
	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()
	if !pool.TrySubmit(ctx, plan, reply) {
		t.Fatal("worker rejected a deadline")
	}
	<-started
	select {
	case err := <-finished:
		if err != context.DeadlineExceeded {
			t.Fatal(err)
		}
	case <-time.After(time.Second):
		t.Fatal("work did not observe its deadline")
	}
	if !pool.TrySubmit(context.Background(), plan, reply) {
		t.Fatal("worker rejected shutdown fixture")
	}
	<-started
	pool.Close()
	if err := <-finished; err != context.Canceled || replies.Load() != 0 {
		t.Fatalf("shutdown = %v, replies %d", err, replies.Load())
	}
}

func TestDecisionBudgetStopsAfterNodeLimitOrCancel(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	limited := &Budget{Context: ctx, remaining: 2}
	if !limited.Visit() || !limited.Visit() || limited.Visit() {
		t.Fatal("expected two visits")
	}
	unlimited := &Budget{Context: ctx, remaining: 50_000}
	cancel()
	if unlimited.Visit() {
		t.Fatal("cancelled search visited another node")
	}
}

func TestSearchBudgetRefillsAndProtectsCheapDecisions(t *testing.T) {
	now := time.Now()
	pool := NewPool(context.Background(), ProductionSearchPerSecond)
	defer pool.Close()
	budget := searchBudget{perSecond: ProductionSearchPerSecond, available: ProductionSearchPerSecond, updated: now}
	if !budget.reserve(now, 40*time.Millisecond) || budget.reserve(now, 30*time.Millisecond) {
		t.Fatal("search budget did not enforce its burst limit")
	}
	budget.refund(5 * time.Millisecond)
	if !budget.reserve(now.Add(100*time.Millisecond), 30*time.Millisecond) ||
		!budget.reserve(now.Add(70*time.Second), ProductionSearchPerSecond) {
		t.Fatal("unused or elapsed search allowance did not return")
	}
	if !pool.search.reserve(time.Now(), ProductionSearchPerSecond) {
		t.Fatal("could not drain search allowance")
	}
	replies := make(chan json.RawMessage, 1)
	plan := Plan{Time: 55 * time.Millisecond, Fallback: json.RawMessage(`{"fallback":true}`), selectAction: func(context.Context) json.RawMessage {
		return json.RawMessage(`{"fallback":false}`)
	}}
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	for _, mode := range []struct {
		time time.Duration
		want string
	}{{plan.Time, `{"fallback":true}`}, {cheapDecision, `{"fallback":false}`}} {
		plan.Time = mode.time
		if !pool.TrySubmit(ctx, plan, func(action json.RawMessage) { replies <- action }) {
			t.Fatal("the worker rejected a fixture decision")
		}
		select {
		case action := <-replies:
			if string(action) != mode.want {
				t.Fatalf("decision with budget %v returned %s", mode.time, action)
			}
		case <-ctx.Done():
			t.Fatal("worker did not reply")
		}
	}
}
