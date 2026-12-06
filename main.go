package main

import (
	"fmt"
	"math/rand"
	"os"
	"time"
)

func main() {
	if err := createLockedDummyFiles(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	if err := showMessageAndBeep("WARNING: Simulation Started", "IDK.exe"); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	testMessages := []string{
		"Error 0x00A1B2C3",
		"System Failure",
		"Uploading data...",
	}
	for i := 0; i < 10; i++ {
		message := testMessages[rand.Intn(len(testMessages))]
		if err := showMessageAndBeep(message, "IDK.exe"); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		time.Sleep(2 * time.Second)
	}
}
