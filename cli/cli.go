// TODO: Validate

// Package cli is the command line of the custom media importer: the `scan` command,
// and the questions it asks when it is run without a command.
package cli

import (
	"flag"
	"fmt"
	"io"
	"path/filepath"

	"github.com/ryn-cx/stream-channeler-custom-media-importer/importer"
)

// Version is the version shown by `--version`. Release builds set it.
var Version = "dev"

// The exit codes.
const (
	exitCodeSuccess = 0
	exitCodeFailure = 1
	exitCodeUsage   = 2
)

const usageText = `List the video files under a folder, one path per line, in the file that
Stream Channeler's custom media import reads.

Usage:
  stream-channeler-custom-media-importer [options] FOLDER
      List the video files under FOLDER. The options can come before or after
      FOLDER.

      --prefix TEXT   Text added to the start of every path, such as the URL the
                      folder is served at. When the prefix starts with
                      http:// or https://, the paths after it are URL encoded,
                      so a space is written as %20.
      --replace TEXT  The start of each file's absolute path that the prefix
                      replaces, such as /mnt/media/. Without a prefix, it is
                      removed. Without it, the prefix is put in front of each
                      path relative to FOLDER.
      --output FILE   Where to write the file list. Defaults to custom-media.txt in
                      FOLDER. Use - to write it to standard output.

  stream-channeler-custom-media-importer --version
`

// TODO: Validate
// Run runs the command line with the arguments after the program name, and returns the
// exit code.
func Run(arguments []string, standardOutput io.Writer, standardError io.Writer) int {
	if len(arguments) == 1 {
		switch arguments[0] {
		case "--version", "-version":
			fmt.Fprintln(standardOutput, Version)
			return exitCodeSuccess
		case "--help", "-help", "-h":
			fmt.Fprint(standardOutput, usageText)
			return exitCodeSuccess
		}
	}
	return runScan(arguments, standardOutput, standardError)
}

// TODO: Validate
// parseFlagsAndArguments parses the flags, which can come before or after the other
// arguments, and returns the other arguments.
func parseFlagsAndArguments(flagSet *flag.FlagSet, arguments []string) ([]string, error) {
	otherArguments := []string{}
	for {
		if parseError := flagSet.Parse(arguments); parseError != nil {
			return nil, parseError
		}
		if flagSet.NArg() == 0 {
			return otherArguments, nil
		}
		otherArguments = append(otherArguments, flagSet.Arg(0))
		arguments = flagSet.Args()[1:]
	}
}

// TODO: Validate
// newFlagSet returns a flag set that reports a mistake with the usage text.
func newFlagSet(commandName string, standardError io.Writer) *flag.FlagSet {
	flagSet := flag.NewFlagSet(commandName, flag.ContinueOnError)
	flagSet.SetOutput(standardError)
	flagSet.Usage = func() { fmt.Fprint(standardError, "\n"+usageText) }
	return flagSet
}

// TODO: Validate
// runScan lists the video files under the folder in the arguments, with the options in
// the arguments.
func runScan(arguments []string, standardOutput io.Writer, standardError io.Writer) int {
	flagSet := newFlagSet("scan", standardError)
	prefix := flagSet.String("prefix", "", "")
	replacedPathStart := flagSet.String("replace", "", "")
	outputFile := flagSet.String("output", "", "")
	folders, parseError := parseFlagsAndArguments(flagSet, arguments)
	if parseError != nil {
		return exitCodeUsage
	}
	if len(folders) != 1 {
		fmt.Fprintf(standardError, "Give one folder to scan.\n\n%s", usageText)
		return exitCodeUsage
	}
	folder := importer.ExpandHomeFolder(folders[0])

	if *outputFile == "-" {
		listing, scanError := importer.ScanFolder(folder, *prefix, *replacedPathStart)
		if scanError != nil {
			fmt.Fprintln(standardError, scanError)
			return exitCodeFailure
		}
		if writeError := importer.WriteList(standardOutput, listing.ListedPaths); writeError != nil {
			fmt.Fprintln(standardError, writeError)
			return exitCodeFailure
		}
		writeSummary(standardError, listing, "standard output")
		return exitCodeSuccess
	}

	outputFilePath := importer.OutputFileIn(folder, *outputFile)
	listing, scanError := importer.ScanFolderToFile(folder, *prefix, *replacedPathStart, outputFilePath)
	if scanError != nil {
		fmt.Fprintln(standardError, scanError)
		return exitCodeFailure
	}
	writeSummary(standardError, listing, absolutePath(outputFilePath))
	return exitCodeSuccess
}

// TODO: Validate
// absolutePath returns the absolute form of a path, or the path itself when it cannot
// be made absolute.
func absolutePath(path string) string {
	if absolute, absoluteError := filepath.Abs(path); absoluteError == nil {
		return absolute
	}
	return path
}

// TODO: Validate
// writeSummary writes how many files were written and where, the files left out with
// why, and a warning when there are more files than one import links.
func writeSummary(writer io.Writer, listing importer.Listing, outputDescription string) {
	fmt.Fprintf(writer, "Wrote %d files to %s\n", len(listing.ListedPaths), outputDescription)
	if len(listing.SkippedFiles) > 0 {
		fmt.Fprintf(writer, "Left out %d files:\n", len(listing.SkippedFiles))
		for _, skippedFile := range listing.SkippedFiles {
			fmt.Fprintf(writer, "  %s: %s\n", skippedFile.Path, skippedFile.Reason)
		}
	}
}
