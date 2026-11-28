package lsp

import (
	"context"
	"time"
)

type Method string

const (
	Complete Method = "textDocument/completion"
	Hover    Method = "textDocument/hover"
)

type Result struct {
	Items []Completion
	Hint  string
}

type work struct {
	text   string
	offset int
	method Method
	reply  func(Result, error)
}

// Session serializes one document's changes and requests on a background
// goroutine. Its producer is the editor event loop. A newer snapshot replaces
// pending work before it goes on the wire.
type Session struct {
	pending chan work
	cancel  context.CancelFunc
	done    chan struct{}
}

func NewSession(path string) *Session {
	ctx, cancel := context.WithCancel(context.Background())
	s := &Session{pending: make(chan work, 1), cancel: cancel, done: make(chan struct{})}
	go s.run(ctx, path)
	return s
}

func (s *Session) Update(text string) { s.enqueue(work{text: text}) }
func (s *Session) Request(text string, offset int, method Method, reply func(Result, error)) {
	s.enqueue(work{text: text, offset: offset, method: method, reply: reply})
}

func (s *Session) enqueue(q work) {
	select {
	case <-s.pending:
	default:
	}
	s.pending <- q
}

// Close cancels outstanding work. The returned channel closes after the
// server process has been reaped.
func (s *Session) Close() <-chan struct{} {
	s.cancel()
	return s.done
}

func (s *Session) run(ctx context.Context, path string) {
	var c *client
	defer close(s.done)
	defer func() {
		if c != nil {
			c.close()
		}
	}()
	for {
		select {
		case <-ctx.Done():
			return
		case q := <-s.pending:
			var err error
			if c == nil {
				if q.reply == nil {
					continue
				}
				c, err = startClient(path)
			}
			var result Result
			if err == nil {
				requestCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
				stop := context.AfterFunc(requestCtx, c.kill)
				result, err = c.query(requestCtx, q)
				stop()
				cancel()
				if err != nil {
					c.close()
					c = nil
				}
			}
			if q.reply != nil && ctx.Err() == nil {
				// UI delivery can wait for a draw. Let the worker keep syncing or close.
				go q.reply(result, err)
			}
		}
	}
}
