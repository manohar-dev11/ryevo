package bot

import (
	"context"
	"encoding/json"
	"sync"
	"time"
)

const (
	Workers       = 2
	queueCapacity = 32
	cheapDecision = 8 * time.Millisecond

	// ProductionSearchPerSecond reserves headroom on the Free instance.
	ProductionSearchPerSecond = 60 * time.Millisecond
)

type job struct {
	ctx   context.Context
	plan  Plan
	reply func(json.RawMessage)
}

type Pool struct {
	ctx    context.Context
	cancel context.CancelFunc
	queue  chan job
	wg     sync.WaitGroup
	search searchBudget
}

func NewPool(parent context.Context, searchPerSecond time.Duration) *Pool {
	ctx, cancel := context.WithCancel(parent)
	pool := &Pool{
		ctx: ctx, cancel: cancel, queue: make(chan job, queueCapacity),
		search: searchBudget{perSecond: searchPerSecond, available: searchPerSecond, updated: time.Now()},
	}
	for range Workers {
		pool.wg.Go(pool.work)
	}
	return pool
}

// TrySubmit returns immediately when the queue is full. The reply must be
// nonblocking and must not access game state.
func (p *Pool) TrySubmit(ctx context.Context, plan Plan, reply func(json.RawMessage)) bool {
	if ctx.Err() != nil || p.ctx.Err() != nil {
		return false
	}
	select {
	case p.queue <- job{ctx, plan, reply}:
		return true
	default:
		return false
	}
}

func (p *Pool) work() {
	for p.ctx.Err() == nil {
		select {
		case <-p.ctx.Done():
			return
		case work := <-p.queue:
			p.decide(work)
		}
	}
}

func (p *Pool) decide(work job) {
	if work.ctx.Err() != nil || p.ctx.Err() != nil {
		return
	}
	// Pool shutdown also cancels a caller that has not yet stopped.
	ctx, cancel := context.WithCancel(work.ctx)
	defer cancel()
	stop := context.AfterFunc(p.ctx, cancel)
	defer stop()
	action := work.plan.Fallback
	start := time.Now()
	limited := p.search.perSecond > 0 && work.plan.Time > cheapDecision
	if !limited || p.search.reserve(start, work.plan.Time) {
		action = work.plan.Decide(ctx)
		if limited {
			p.search.refund(max(0, work.plan.Time-time.Since(start)))
		}
	}
	if ctx.Err() == nil && p.ctx.Err() == nil {
		work.reply(action)
	}
}

// Reserve the maximum search time before a worker starts and return unused
// time afterward. Counting elapsed time also charges time spent preempted.
type searchBudget struct {
	mu        sync.Mutex
	perSecond time.Duration
	available time.Duration
	updated   time.Time
}

func (b *searchBudget) reserve(now time.Time, cost time.Duration) bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	if elapsed := min(now.Sub(b.updated), time.Second); elapsed > 0 {
		b.available = min(b.perSecond, b.available+elapsed*b.perSecond/time.Second)
		b.updated = now
	}
	if b.available < cost {
		return false
	}
	b.available -= cost
	return true
}

func (b *searchBudget) refund(unused time.Duration) {
	b.mu.Lock()
	b.available = min(b.perSecond, b.available+unused)
	b.mu.Unlock()
}

func (p *Pool) Close() {
	p.cancel()
	p.wg.Wait()
	for {
		select {
		case <-p.queue:
		default:
			return
		}
	}
}
