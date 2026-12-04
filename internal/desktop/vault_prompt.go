package desktop

import (
	"context"
	"sync"
	"time"
)

type vaultPromptBroker[T any] struct {
	emit       func(string, any)
	requestEv  string
	doneEv     string
	timeout    time.Duration
	timeoutErr error
	cancelErr  error
	accepted   func(T) bool

	mu      sync.Mutex
	pending map[string]chan T
}

func newVaultPromptBroker[T any](
	emit func(string, any),
	requestEv, doneEv string,
	timeout time.Duration,
	timeoutErr, cancelErr error,
	accepted func(T) bool,
) *vaultPromptBroker[T] {
	return &vaultPromptBroker[T]{
		emit:       emit,
		requestEv:  requestEv,
		doneEv:     doneEv,
		timeout:    timeout,
		timeoutErr: timeoutErr,
		cancelErr:  cancelErr,
		accepted:   accepted,
		pending:    map[string]chan T{},
	}
}

func (b *vaultPromptBroker[T]) ask(ctx context.Context, id string, payload any) (T, error) {
	var zero T
	ch := make(chan T, 1)
	b.mu.Lock()
	b.pending[id] = ch
	b.mu.Unlock()
	defer func() {
		b.mu.Lock()
		delete(b.pending, id)
		b.mu.Unlock()
		b.emit(b.doneEv, newVaultPromptDone(id))
	}()

	b.emit(b.requestEv, payload)
	timer := time.NewTimer(b.timeout)
	defer timer.Stop()
	select {
	case value := <-ch:
		if b.accepted != nil && !b.accepted(value) {
			return value, b.cancelErr
		}
		return value, nil
	case <-timer.C:
		return zero, b.timeoutErr
	case <-ctx.Done():
		return zero, ctx.Err()
	}
}

func (b *vaultPromptBroker[T]) answer(id string, value T) {
	b.mu.Lock()
	ch := b.pending[id]
	b.mu.Unlock()
	if ch == nil {
		return
	}
	select {
	case ch <- value:
	default:
	}
}

func (b *vaultPromptBroker[T]) cancel(id string, zero T) {
	b.answer(id, zero)
}

type vaultPromptDonePayload struct {
	ID string `json:"id"`
}

func newVaultPromptDone(id string) vaultPromptDonePayload {
	return vaultPromptDonePayload{ID: id}
}
