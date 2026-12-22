// TODO: Validate
package main

import (
	"bufio"
	"fmt"
	"io"
	"syscall"
	"unsafe"
)

// TODO: Validate
// waitBeforeClosingOwnWindow waits for Enter when the program has a console window of
// its own, as it does when it is opened from File Explorer, so the window does not
// close before its output is read. A console opened from a terminal is shared with the
// terminal, so the program does not wait there.
func waitBeforeClosingOwnWindow(standardInput io.Reader, standardOutput io.Writer) {
	getConsoleProcessList := syscall.NewLazyDLL("kernel32.dll").NewProc("GetConsoleProcessList")
	// Room for two process ids is enough to tell whether another process, such as a
	// terminal, shares the console.
	consoleProcessIDs := make([]uint32, 2)
	consoleProcessCount, _, _ := getConsoleProcessList.Call(
		uintptr(unsafe.Pointer(&consoleProcessIDs[0])),
		uintptr(len(consoleProcessIDs)),
	)
	// A count of 1 means only this program uses the console, so Windows opened the
	// console for it.
	if consoleProcessCount != 1 {
		return
	}
	fmt.Fprint(standardOutput, "\nPress Enter to close.")
	_, _ = bufio.NewReader(standardInput).ReadString('\n')
}
