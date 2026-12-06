//go:build windows

package main

import (
	"fmt"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

func showMessageAndBeep(message, title string) error {
	text, err := syscall.UTF16PtrFromString(message)
	if err != nil {
		return err
	}
	caption, err := syscall.UTF16PtrFromString(title)
	if err != nil {
		return err
	}

	user32 := windows.NewLazySystemDLL("user32.dll")
	messageBox := user32.NewProc("MessageBoxW")
	if err := messageBox.Find(); err != nil {
		return err
	}
	result, _, callErr := messageBox.Call(
		0,
		uintptr(unsafe.Pointer(text)),
		uintptr(unsafe.Pointer(caption)),
		0,
	)
	if result == 0 {
		return fmt.Errorf("MessageBoxW failed: %v", callErr)
	}

	kernel32 := windows.NewLazySystemDLL("kernel32.dll")
	beep := kernel32.NewProc("Beep")
	if err := beep.Find(); err != nil {
		return err
	}
	result, _, callErr = beep.Call(800, 300)
	if result == 0 {
		return fmt.Errorf("Beep failed: %v", callErr)
	}

	return nil
}
