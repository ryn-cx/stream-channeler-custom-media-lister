// TODO: Validate
//go:build !windows

package main

import "io"

// TODO: Validate
// waitBeforeClosingOwnWindow does nothing outside Windows, where a terminal opened for
// the program stays open after it ends.
func waitBeforeClosingOwnWindow(_ io.Reader, _ io.Writer) {}
