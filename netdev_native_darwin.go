//go:build darwin && !baremetal && !nintendoswitch && !wasm_unknown && !tinygo.wasm

package net

import "syscall"

// darwin has no SOCK_NONBLOCK, SOCK_CLOEXEC or accept4, so the flags are set
// after the call. SO_NOSIGPIPE stands in for MSG_NOSIGNAL, see setsockopt(2).
func sockOpen(domain, stype, protocol int) (int, error) {
	fd, err := syscall.Socket(domain, stype, protocol)
	if err != nil {
		return -1, err
	}
	if err := sockSetup(fd); err != nil {
		syscall.Close(fd)
		return -1, err
	}
	return fd, nil
}

func sockAccept(fd int) (int, syscall.Sockaddr, error) {
	nfd, sa, err := syscall.Accept(fd)
	if err != nil {
		return -1, nil, err
	}
	if err := sockSetup(nfd); err != nil {
		syscall.Close(nfd)
		return -1, nil, err
	}
	return nfd, sa, nil
}

func sockSetup(fd int) error {
	syscall.CloseOnExec(fd)
	if err := syscall.SetNonblock(fd, true); err != nil {
		return err
	}
	return syscall.SetsockoptInt(fd, syscall.SOL_SOCKET, syscall.SO_NOSIGPIPE, 1)
}
