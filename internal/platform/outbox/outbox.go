package outbox

import (
	"context"
	"errors"
	"math"
	"sync"
	"time"
)

type Message struct {
	ID, Topic   string
	Payload     []byte
	Attempts    int
	AvailableAt time.Time
}
type Handler interface {
	Handle(context.Context, Message) error
}
type Store interface {
	Claim(context.Context, int) ([]Message, error)
	Ack(context.Context, string) error
	Retry(context.Context, Message, time.Time) error
	DeadLetter(context.Context, Message, string) error
}

type Worker struct {
	store       Store
	handlers    map[string]Handler
	maxAttempts int
	baseBackoff time.Duration
	wg          sync.WaitGroup
}

func NewWorker(store Store, handlers map[string]Handler, maxAttempts int, base time.Duration) *Worker {
	return &Worker{store: store, handlers: handlers, maxAttempts: maxAttempts, baseBackoff: base}
}

func (w *Worker) Run(ctx context.Context) error {
	ticker := time.NewTicker(250 * time.Millisecond)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			w.wg.Wait()
			return ctx.Err()
		case <-ticker.C:
			messages, err := w.store.Claim(ctx, 20)
			if err != nil {
				continue
			}
			for _, msg := range messages {
				w.wg.Add(1)
				go w.process(ctx, msg)
			}
		}
	}
}

func (w *Worker) process(ctx context.Context, msg Message) {
	defer w.wg.Done()
	handler, ok := w.handlers[msg.Topic]
	if !ok {
		_ = w.store.DeadLetter(ctx, msg, "unknown topic")
		return
	}
	err := handler.Handle(ctx, msg)
	if err == nil {
		_ = w.store.Ack(ctx, msg.ID)
		return
	}
	msg.Attempts++
	if msg.Attempts >= w.maxAttempts {
		_ = w.store.DeadLetter(ctx, msg, err.Error())
		return
	}
	delay := time.Duration(math.Pow(2, float64(msg.Attempts-1))) * w.baseBackoff
	_ = w.store.Retry(ctx, msg, time.Now().UTC().Add(delay))
}

var ErrWorkerStopped = errors.New("outbox worker stopped")
