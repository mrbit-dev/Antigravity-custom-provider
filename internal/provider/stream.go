package provider

import (
	"arg-luna/internal/protocol"
	"context"
	"io"
	"sync"
)

type Stream interface {
	Recv() (protocol.StreamEvent, error)
	Close() error
}
type StreamingProvider interface {
	Provider
	Stream(context.Context, protocol.ChatRequest) (Stream, error)
}
type eventStream struct {
	ctx    context.Context
	cancel context.CancelFunc
	events chan protocol.StreamEvent
	done   chan struct{}
	once   sync.Once
}

func (s *eventStream) Recv() (protocol.StreamEvent, error) {
	select {
	case <-s.ctx.Done():
		return protocol.StreamEvent{}, s.ctx.Err()
	case e, ok := <-s.events:
		if !ok {
			return protocol.StreamEvent{}, io.EOF
		}
		return e, nil
	}
}
func (s *eventStream) Close() error {
	s.once.Do(func() {
		if s.cancel != nil {
			s.cancel()
		}
	})
	return nil
}
