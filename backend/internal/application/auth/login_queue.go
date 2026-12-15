package auth

import (
	"context"
	"errors"
	"sync"
	"time"
)

var (
	ErrLoginQueueFull    = errors.New("login queue is full")
	ErrLoginQueueTimeout = errors.New("login queue wait timeout")
)

type queueWaiter struct {
	ready   chan struct{}
	granted bool
}

// LoginQueue выдаёт ограниченное число слотов в порядке FIFO.
type LoginQueue struct {
	mu        sync.Mutex
	active    int
	maxActive int
	maxWaiting int
	waiters   []*queueWaiter
	waitTime  time.Duration
}

func NewLoginQueue(maxActive, maxWaiting int, waitTime time.Duration) *LoginQueue {
	return &LoginQueue{
		maxActive: maxActive,
		maxWaiting: maxWaiting,
		waitTime: waitTime,
	}
}

func (q *LoginQueue) Acquire(ctx context.Context) (func(), error) {
	q.mu.Lock()
	if q.active < q.maxActive && len(q.waiters) == 0 {
		q.active++
		q.mu.Unlock()
		return q.releaseFunc(), nil
	}
	if len(q.waiters) >= q.maxWaiting {
		q.mu.Unlock()
		return nil, ErrLoginQueueFull
	}

	waiter := &queueWaiter{ready: make(chan struct{})}
	q.waiters = append(q.waiters, waiter)
	q.mu.Unlock()

	timer := time.NewTimer(q.waitTime)
	defer timer.Stop()

	select {
	case <-waiter.ready:
		return q.releaseFunc(), nil
	case <-ctx.Done():
		q.cancelWaiter(waiter)
		return nil, ctx.Err()
	case <-timer.C:
		q.cancelWaiter(waiter)
		return nil, ErrLoginQueueTimeout
	}
}

func (q *LoginQueue) cancelWaiter(target *queueWaiter) {
	q.mu.Lock()
	defer q.mu.Unlock()

	if target.granted {
		q.active--
		q.dispatchLocked()
		return
	}

	for i, waiter := range q.waiters {
		if waiter == target {
			q.waiters = append(q.waiters[:i], q.waiters[i+1:]...)
			return
		}
	}
}

func (q *LoginQueue) releaseFunc() func() {
	var once sync.Once
	return func() {
		once.Do(func() {
			q.mu.Lock()
			q.active--
			q.dispatchLocked()
			q.mu.Unlock()
		})
	}
}

func (q *LoginQueue) dispatchLocked() {
	for q.active < q.maxActive && len(q.waiters) > 0 {
		waiter := q.waiters[0]
		q.waiters = q.waiters[1:]
		waiter.granted = true
		q.active++
		close(waiter.ready)
	}
}
