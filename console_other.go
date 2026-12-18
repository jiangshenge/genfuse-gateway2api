//go:build !windows

package main

import (
	"bufio"
	"errors"
)

func consoleAvailable() bool { return false }
func readSecret(_ *bufio.Reader) (string, error) {
	return "", errors.New("setup is not available on this platform")
}
