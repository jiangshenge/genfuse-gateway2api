package main

import (
	"bufio"
	"errors"
	"os"
	"syscall"
	"unsafe"
)

var kernelConsole = syscall.NewLazyDLL("kernel32.dll")
var getConsoleMode = kernelConsole.NewProc("GetConsoleMode")
var setConsoleMode = kernelConsole.NewProc("SetConsoleMode")

func consoleMode() (uintptr, uint32, bool) {
	f := os.Stdin.Fd()
	var mode uint32
	ok, _, _ := getConsoleMode.Call(f, uintptr(unsafe.Pointer(&mode)))
	return f, mode, ok != 0
}
func consoleAvailable() bool { _, _, ok := consoleMode(); return ok }

func readSecret(input *bufio.Reader) (string, error) {
	f, mode, ok := consoleMode()
	if !ok {
		return "", errors.New("no secure console input; run from Windows Terminal or set the upstream key in the environment")
	}
	const enableEchoInput = 0x0004
	changed, _, _ := setConsoleMode.Call(f, uintptr(mode&^enableEchoInput))
	if changed == 0 {
		return "", errors.New("cannot hide input; no API key was read")
	}
	defer setConsoleMode.Call(f, uintptr(mode))
	line, err := input.ReadString('\n')
	if err != nil {
		return "", errors.New("key entry cancelled")
	}
	return line, nil
}
