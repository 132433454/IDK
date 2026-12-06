//go:build !windows

package main

import "errors"

func createLockedDummyFiles() error {
	return errors.New("createLockedDummyFiles is only supported on Windows")
}

func showMessageAndBeep(message, title string) error {
	return errors.New("showMessageAndBeep is only supported on Windows")
}
