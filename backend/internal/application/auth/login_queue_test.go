package auth

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"
)

func TestLoginQueueRejectsWhenWaitingLimitReached(t *testing.T) {
	queue := NewLoginQueue(1, 1, time.Second)
	release, err := queue.Acquire(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	defer release()

	waiting := make(chan error, 1)
	go func() {
		nextRelease, err := queue.Acquire(context.Background())
		if err == nil {
			nextRelease()
		}
		waiting <- err
	}()
	time.Sleep(20 * time.Millisecond)

	_, err = queue.Acquire(context.Background())
	if !errors.Is(err, ErrLoginQueueFull) {
		t.Fatalf("expected queue full, got %v", err)
	}
}

func TestLoginQueueTimeoutDoesNotConsumeSlot(t *testing.T) {
	queue := NewLoginQueue(1, 1, 20*time.Millisecond)
	release, err := queue.Acquire(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	defer release()

	_, err = queue.Acquire(context.Background())
	if !errors.Is(err, ErrLoginQueueTimeout) {
		t.Fatalf("expected timeout, got %v", err)
	}

	release()
	nextRelease, err := queue.Acquire(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	nextRelease()
}

func TestLoginQueueFIFO(t *testing.T) {
	queue := NewLoginQueue(1, 3, time.Second)
	firstRelease, err := queue.Acquire(context.Background())
	if err != nil {
		t.Fatal(err)
	}

	var mu sync.Mutex
	order := make([]int, 0, 3)
	var wg sync.WaitGroup
	for i := 1; i <= 3; i++ {
		wg.Add(1)
		index := i
		go func() {
			defer wg.Done()
			release, err := queue.Acquire(context.Background())
			if err != nil {
				t.Errorf("acquire: %v", err)
				return
			}
			mu.Lock()
			order = append(order, index)
			mu.Unlock()
			release()
		}()
		time.Sleep(10 * time.Millisecond)
	}
	firstRelease()
	wg.Wait()
	if len(order) != 3 || order[0] != 1 || order[1] != 2 || order[2] != 3 {
		t.Fatalf("unexpected order: %v", order)
	}
}
