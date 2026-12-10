//go:build linux && !baremetal && !tinygo.wasm

package net

import "syscall"

func dupTo(oldfd, newfd int) error { return syscall.Dup3(oldfd, newfd, 0) }
