package http

import (
	"context"
	"io"
	"net"
	"sync"
	"time"
)

// A netdev dial can outlive the context. Close any connection returned late.
func dialRequest(ctx context.Context, dial func() (net.Conn, error)) (net.Conn, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if !asyncCancel || ctx.Done() == nil {
		return dial()
	}
	type result struct {
		conn net.Conn
		err  error
	}
	ready := make(chan result)
	go func() {
		conn, err := dial()
		if err != nil {
			// A netdev dial failure may return a typed nil *net.TCPConn.
			conn = nil
		}
		select {
		case ready <- result{conn, err}:
		case <-ctx.Done():
			if conn != nil {
				conn.Close()
			}
		}
	}()
	select {
	case r := <-ready:
		if err := ctx.Err(); err != nil {
			if r.conn != nil {
				r.conn.Close()
			}
			return nil, err
		}
		return r.conn, r.err
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

type onceCloseBody struct {
	io.ReadCloser
	once sync.Once
	err  error
}

func (b *onceCloseBody) Close() error {
	b.once.Do(func() { b.err = b.ReadCloser.Close() })
	return b.err
}

type clientTimeoutError struct{}

func (clientTimeoutError) Error() string {
	return "context deadline exceeded (Client.Timeout exceeded while awaiting headers)"
}
func (clientTimeoutError) Timeout() bool { return true }
func (clientTimeoutError) Unwrap() error { return context.DeadlineExceeded }

func requestError(req *Request, deadline time.Time) error {
	if err := req.Context().Err(); err != nil {
		return err
	}
	if req.Cancel != nil {
		select {
		case <-req.Cancel:
			return context.Canceled
		default:
		}
	}
	if !asyncCancel && !deadline.IsZero() && !time.Now().Before(deadline) {
		return context.DeadlineExceeded
	}
	return nil
}

type cancelBody struct {
	io.ReadCloser
	req         *Request
	deadline    time.Time
	stop        func()
	cancelTimer context.CancelFunc
	err         error
}

func (b *cancelBody) finish() {
	b.stop()
	if b.cancelTimer != nil {
		b.cancelTimer()
	}
}

func (b *cancelBody) Read(p []byte) (n int, err error) {
	if b.err != nil {
		return 0, b.err
	}
	if err = requestError(b.req, b.deadline); err == nil {
		n, err = b.ReadCloser.Read(p)
		if err != nil {
			if cause := requestError(b.req, b.deadline); cause != nil {
				err = cause
			}
		}
	}
	if err != nil {
		b.err = err
		b.finish()
	}
	return n, err
}

func (b *cancelBody) Close() error {
	b.finish()
	return b.ReadCloser.Close()
}
