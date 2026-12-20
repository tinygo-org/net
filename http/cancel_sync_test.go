//go:build (baremetal || scheduler.none) && !js

package http

import (
	"context"
	"errors"
	"io"
	"net"
	"testing"
	"time"
)

type deadlineConn struct {
	net.Conn
	deadline time.Time
	closed   int
}

func (c *deadlineConn) SetDeadline(d time.Time) error { c.deadline = d; return nil }
func (c *deadlineConn) Write(p []byte) (int, error)   { return len(p), nil }
func (c *deadlineConn) Read([]byte) (int, error)      { return 0, io.EOF }
func (c *deadlineConn) Close() error                  { c.closed++; return nil }

func TestClientDriverDeadline(t *testing.T) {
	conn := new(deadlineConn)
	client := &Client{
		Timeout: time.Minute,
		Transport: &Transport{Dial: func(string, string) (net.Conn, error) {
			return conn, nil
		}},
	}
	start := time.Now()
	_, err := client.Get("http://example.test/")
	if err == nil || conn.closed != 1 {
		t.Fatalf("error = %v, closes = %d", err, conn.closed)
	}
	if conn.deadline.Before(start.Add(client.Timeout)) || conn.deadline.After(time.Now().Add(client.Timeout)) {
		t.Fatalf("unexpected connection deadline %v", conn.deadline)
	}
	req, _ := NewRequest("GET", "http://example.test/", nil)
	_, timedOut, err := client.send(req, start.Add(-time.Second))
	if !errors.Is(err, context.DeadlineExceeded) || !timedOut() || conn.closed != 1 {
		t.Fatalf("expired request error = %v, closes = %d", err, conn.closed)
	}
}
