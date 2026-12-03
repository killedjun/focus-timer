//go:build windows

package main

import (
	"fmt"
	"os"
	"syscall"
	"unsafe"

	"github.com/killedjun/focus-timer/internal/ipc"
	"github.com/killedjun/focus-timer/internal/store"
)

func run() error {
	kernel := syscall.NewLazyDLL("kernel32.dll")
	name := syscall.StringToUTF16Ptr("Local\\FocusTimerAgent")
	mutex, _, err := kernel.NewProc("CreateMutexW").Call(0, 0, uintptr(unsafe.Pointer(name)))
	if mutex == 0 {
		return fmt.Errorf("CreateMutexW: %w", err)
	}
	defer kernel.NewProc("CloseHandle").Call(mutex)
	if err == syscall.Errno(183) {
		return nil
	}
	portPath, err := ipc.PortPath()
	if err != nil {
		return err
	}
	savePath, err := store.Path()
	if err != nil {
		return err
	}
	server, err := ipc.Listen(portPath, savePath)
	if err != nil {
		return err
	}
	defer server.Close()
	return server.Serve()
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "FocusAgent:", err)
		os.Exit(1)
	}
}
