//go:build linux && !baremetal && !nintendoswitch && !wasm_unknown && !tinygo.wasm && scheduler.none

package net

import (
	"syscall"
	"time"
)

// With no other goroutines, the caller can wait directly in epoll.
type blockingPoller struct{}

var poller blockingPoller

func (blockingPoller) acquire(int) error   { return nil }
func (blockingPoller) release(int)         {}
func (blockingPoller) interrupt(int, bool) {}
func (blockingPoller) close(fd int) error  { return syscall.Close(fd) }

func (blockingPoller) wait(fd int, write bool, deadline time.Time) error {
	epfd, err := syscall.EpollCreate1(syscall.EPOLL_CLOEXEC)
	if err != nil {
		return err
	}
	defer syscall.Close(epfd)
	event := syscall.EpollEvent{Fd: int32(fd), Events: syscall.EPOLLIN}
	if write {
		event.Events = syscall.EPOLLOUT
	}
	if err := syscall.EpollCtl(epfd, syscall.EPOLL_CTL_ADD, fd, &event); err != nil {
		return err
	}
	var events [1]syscall.EpollEvent
	for {
		ms := -1
		if !deadline.IsZero() {
			left := time.Until(deadline)
			if left <= 0 {
				return timeoutError{}
			}
			ms = int(min(1+(left-1)/time.Millisecond, 1<<31-1))
		}
		n, err := syscall.EpollWait(epfd, events[:], ms)
		if err == syscall.EINTR {
			continue
		}
		if err != nil || n > 0 {
			return err
		}
	}
}
