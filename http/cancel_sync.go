//go:build baremetal || scheduler.none

package http

// Use the driver's I/O deadline without allocating goroutine stacks.
const asyncCancel = false
