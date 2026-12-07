//go:build !windows

package main

// enableColors does nothing here: these terminals understand ANSI escape codes
// already.
func enableColors() (restore func(), err error) {
	return func() {}, nil
}
