// TODO: Validate

// The stream-channeler-custom-media-importer command writes the JSON that Stream
// Channeler's custom media import reads, from the video files under a folder.
package main

import (
	"os"
	"os/signal"

	"github.com/ryn-cx/stream-channeler-custom-media-importer/cli"
)

// TODO: Validate
func main() {
	interruptSignals := make(chan os.Signal, 1)
	signal.Notify(interruptSignals, os.Interrupt)
	go func() {
		<-interruptSignals
		// 130 is the exit code shells give a program stopped with Ctrl+C.
		os.Exit(130)
	}()

	exitCode := cli.Run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr)
	if len(os.Args) == 1 {
		waitBeforeClosingOwnWindow(os.Stdin, os.Stdout)
	}
	os.Exit(exitCode)
}
