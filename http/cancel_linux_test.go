//go:build linux && !baremetal && !tinygo.wasm && !scheduler.none

package http

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"net"
	"testing"
	"time"
)

func TestClientTimeoutTCP(t *testing.T) {
	// TinyGo's listener doesn't report the port assigned for :0.
	var ln net.Listener
	var err error
	for port := 18080; port < 18100; port++ {
		ln, err = net.Listen("tcp4", fmt.Sprintf("127.0.0.1:%d", port))
		if err == nil {
			break
		}
	}
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	peerDone := make(chan error, 1)
	go func() {
		conn, err := ln.Accept()
		if err == nil {
			defer conn.Close()
			_, err = ReadRequest(bufio.NewReader(conn))
			if err == nil {
				// Withhold the headers and wait for the client to close.
				_, err = io.Copy(io.Discard, conn)
			}
		}
		peerDone <- err
	}()

	client := &Client{Timeout: 200 * time.Millisecond}
	result := make(chan error, 1)
	go func() {
		resp, err := client.Get("http://" + ln.Addr().String() + "/")
		if resp != nil {
			resp.Body.Close()
		}
		result <- err
	}()
	waitError(t, result, context.DeadlineExceeded)
	waitError(t, peerDone, nil)
}
