//go:build darwin && !baremetal && !tinygo.wasm

package net

import "syscall"

func dupTo(oldfd, newfd int) error { return syscall.Dup2(oldfd, newfd) }
