//go:build darwin && !baremetal && !nintendoswitch && !wasm_unknown && !tinygo.wasm

package net

import (
	"syscall"
	"time"
)

// kqueue keeps a read and a write filter per fd. Each is added one-shot, so the
// kernel drops it when it fires.
type pollState struct {
	kqRead  bool
	kqWrite bool
}

func pollCreate() (int, error) {
	kq, err := syscall.Kqueue()
	if err == nil {
		syscall.CloseOnExec(kq)
	}
	return kq, err
}

func kqChange(kq, fd int, filter int16, flags uint16) error {
	ch := [1]syscall.Kevent_t{{Ident: uint64(fd), Filter: filter, Flags: flags}}
	_, err := syscall.Kevent(kq, ch[:], nil, nil)
	return err
}

// pollDisarm drops the filters on fd. One that already fired is gone, so an
// ENOENT here is expected and ignored.
func pollDisarm(kq, fd int, pd *pollDesc) {
	if pd.kqRead {
		kqChange(kq, fd, syscall.EVFILT_READ, syscall.EV_DELETE)
		pd.kqRead = false
	}
	if pd.kqWrite {
		kqChange(kq, fd, syscall.EVFILT_WRITE, syscall.EV_DELETE)
		pd.kqWrite = false
	}
}

func pollArm(kq, fd int, pd *pollDesc) error {
	if err := kqArm(kq, fd, syscall.EVFILT_READ, len(pd.readers) != 0, &pd.kqRead); err != nil {
		return err
	}
	return kqArm(kq, fd, syscall.EVFILT_WRITE, len(pd.writers) != 0, &pd.kqWrite)
}

func kqArm(kq, fd int, filter int16, want bool, armed *bool) error {
	switch {
	case want && !*armed:
		if err := kqChange(kq, fd, filter, syscall.EV_ADD|syscall.EV_ONESHOT); err != nil {
			return err
		}
		*armed = true
	case !want && *armed:
		kqChange(kq, fd, filter, syscall.EV_DELETE)
		*armed = false
	}
	return nil
}

func (p *netPoller) loop(kq int) {
	events := make([]syscall.Kevent_t, 64)
	var timeout *syscall.Timespec
	if pollWaitMsec >= 0 {
		ts := syscall.NsecToTimespec(int64(pollWaitMsec) * int64(time.Millisecond))
		timeout = &ts
	}
	for {
		n, err := syscall.Kevent(kq, nil, events, timeout)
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
			fd := int(e.Ident)
			pd := p.fds[fd]
			if pd == nil {
				continue
			}
			// EV_EOF and EV_ERROR need no special case: the woken call retries
			// and sees the real result.
			switch e.Filter {
			case syscall.EVFILT_READ:
				pd.kqRead = false
				p.ready(fd, true, false)
			case syscall.EVFILT_WRITE:
				pd.kqWrite = false
				p.ready(fd, false, true)
			}
		}
		p.mu.Unlock()
	}
}
