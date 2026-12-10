//go:build linux && !baremetal && !nintendoswitch && !wasm_unknown && !tinygo.wasm

package net

import (
	"syscall"
	"time"
)

type pollState struct {
	inEpoll bool
}

func pollCreate() (int, error) {
	return syscall.EpollCreate1(syscall.EPOLL_CLOEXEC)
}

func pollDisarm(epfd, fd int, pd *pollDesc) {
	if pd.inEpoll {
		syscall.EpollCtl(epfd, syscall.EPOLL_CTL_DEL, fd, nil)
		pd.inEpoll = false
	}
}

func pollArm(epfd, fd int, pd *pollDesc) error {
	var ev uint32
	if len(pd.readers) != 0 {
		ev |= syscall.EPOLLIN | syscall.EPOLLRDHUP
	}
	if len(pd.writers) != 0 {
		ev |= syscall.EPOLLOUT
	}
	if ev == 0 {
		pollDisarm(epfd, fd, pd)
		return nil
	}
	op := syscall.EPOLL_CTL_ADD
	if pd.inEpoll {
		op = syscall.EPOLL_CTL_MOD
	}
	err := syscall.EpollCtl(epfd, op, fd, &syscall.EpollEvent{Events: ev | syscall.EPOLLONESHOT, Fd: int32(fd)})
	if err == nil {
		pd.inEpoll = true
	}
	return err
}

func (p *netPoller) loop(epfd int) {
	events := make([]syscall.EpollEvent, 64)
	for {
		n, err := syscall.EpollWait(epfd, events, pollWaitMsec)
		if err == syscall.EINTR {
			continue
		}
		if err != nil {
			return
		}
		if n == 0 {
			time.Sleep(pollIdle)
			continue
		}
		p.mu.Lock()
		for _, e := range events[:n] {
			// On an error or hangup, wake everyone so they see the real result.
			hup := e.Events&(syscall.EPOLLERR|syscall.EPOLLHUP|syscall.EPOLLRDHUP) != 0
			p.ready(int(e.Fd), hup || e.Events&syscall.EPOLLIN != 0, hup || e.Events&syscall.EPOLLOUT != 0)
		}
		p.mu.Unlock()
	}
}
