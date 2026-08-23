package idempotency

import (
	"context"
	"errors"
	"sync"
	"time"
)

var ErrInProgress = errors.New("idempotency key is in progress")

type Result struct {
	Status int
	Body   []byte
}

type Store interface {
	Begin(context.Context, string, time.Duration) (bool, error)
	Commit(context.Context, string, Result) error
	Get(context.Context, string) (Result, bool, error)
	Abort(context.Context, string) error
}

type entry struct {
	result    Result
	committed bool
	expiresAt time.Time
}

type Memory struct {
	mu      sync.Mutex
	entries map[string]entry
}

func NewMemory() *Memory { return &Memory{entries: make(map[string]entry)} }

func (m *Memory) Begin(ctx context.Context, key string, ttl time.Duration) (bool, error) {
	if err := ctx.Err(); err != nil {
		return false, err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if current, ok := m.entries[key]; ok && current.expiresAt.After(time.Now()) {
		return false, nil
	}
	m.entries[key] = entry{expiresAt: time.Now().Add(ttl)}
	return true, nil
}

func (m *Memory) Commit(ctx context.Context, key string, result Result) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	current, ok := m.entries[key]
	if !ok {
		return ErrInProgress
	}
	current.result = Result{Status: result.Status, Body: append([]byte(nil), result.Body...)}
	current.committed = true
	m.entries[key] = current
	return nil
}

func (m *Memory) Get(ctx context.Context, key string) (Result, bool, error) {
	if err := ctx.Err(); err != nil {
		return Result{}, false, err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	current, ok := m.entries[key]
	if !ok || !current.committed || current.expiresAt.Before(time.Now()) {
		return Result{}, false, nil
	}
	return Result{Status: current.result.Status, Body: append([]byte(nil), current.result.Body...)}, true, nil
}

func (m *Memory) Abort(ctx context.Context, key string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.entries, key)
	return nil
}
