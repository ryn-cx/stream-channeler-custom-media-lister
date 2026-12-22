// TODO: Validate

// Package cli is the command line of the custom media importer: the `scan` command,
// and the questions it asks when it is run without a command.
package cli

import (
	"bufio"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/ryn-cx/stream-channeler-custom-media-importer/importer"
)

// Version is the version shown by `--version`. Release builds set it.
var Version = "dev"

// The exit codes.
const (
	exitCodeSuccess     = 0
	exitCodeFailure     = 1
	exitCodeUsage       = 2
	exitCodeInterrupted = 130
)

const usageText = `List the video files under a folder, one path per line, in the file that
Stream Channeler's custom media import reads.

Usage:
  stream-channeler-custom-media-importer
      Ask which folder to scan, and where to write the file list.

  stream-channeler-custom-media-importer scan [options] FOLDER
      List the video files under FOLDER.

      --prefix TEXT   Text added to the start of every path, such as the URL the
                      folder is served at. When the prefix starts with
                      http:// or https://, the paths after it are URL encoded,
                      so a space is written as %20.
      --replace TEXT  The start of each file's absolute path that the prefix
                      replaces, such as /mnt/media/. Without it, the prefix is
                      put in front of each path relative to FOLDER.
      --output FILE   Where to write the file list. Defaults to custom-media.txt in
                      FOLDER. Use - to write it to standard output.

  stream-channeler-custom-media-importer --version
`

// errInputEnded is returned when standard input ends before a question is answered.
var errInputEnded = errors.New("input ended")

// TODO: Validate
// Run runs the command line with the arguments after the program name, and returns the
// exit code.
func Run(arguments []string, standardInput io.Reader, standardOutput io.Writer, standardError io.Writer) int {
	if len(arguments) == 0 {
		return RunInteractive(standardInput, standardOutput)
	}
	switch arguments[0] {
	case "scan":
		return runScan(arguments[1:], standardOutput, standardError)
	case "--version", "-version", "version":
		fmt.Fprintln(standardOutput, Version)
		return exitCodeSuccess
	case "--help", "-help", "-h", "help":
		fmt.Fprint(standardOutput, usageText)
		return exitCodeSuccess
	default:
		fmt.Fprintf(standardError, "Unknown command %q.\n\n%s", arguments[0], usageText)
		return exitCodeUsage
	}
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
// runScan runs the `scan` command.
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
		fmt.Fprintf(standardError, "scan needs one folder.\n\n%s", usageText)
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

// TODO: Validate
// questionAsker asks questions on a writer and reads the answers from a reader.
type questionAsker struct {
	answerReader *bufio.Reader
	writer       io.Writer
}

// TODO: Validate
// ask asks a question and returns the answer without the whitespace around it, or the
// default answer when the answer is empty.
func (asker questionAsker) ask(question string, defaultAnswer string) (string, error) {
	if defaultAnswer != "" {
		fmt.Fprintf(asker.writer, "%s [%s]: ", question, defaultAnswer)
	} else {
		fmt.Fprintf(asker.writer, "%s: ", question)
	}
	answer, readError := asker.answerReader.ReadString('\n')
	// The last answer can end without a line break.
	if readError != nil && (!errors.Is(readError, io.EOF) || answer == "") {
		if errors.Is(readError, io.EOF) {
			return "", errInputEnded
		}
		return "", readError
	}
	if trimmedAnswer := strings.TrimSpace(answer); trimmedAnswer != "" {
		return trimmedAnswer, nil
	}
	return defaultAnswer, nil
}

// TODO: Validate
// RunInteractive asks which folder to scan and where to write the JSON, writes it, and
// returns the exit code.
func RunInteractive(standardInput io.Reader, standardOutput io.Writer) int {
	asker := questionAsker{answerReader: bufio.NewReader(standardInput), writer: standardOutput}
	exitCode, askError := runInteractiveQuestions(asker, standardOutput)
	if errors.Is(askError, errInputEnded) {
		fmt.Fprintln(standardOutput)
		return exitCodeInterrupted
	}
	if askError != nil {
		fmt.Fprintln(standardOutput, askError)
		return exitCodeFailure
	}
	return exitCode
}

// TODO: Validate
// runInteractiveQuestions asks the questions and writes the JSON. It returns an error
// when a question cannot be answered.
func runInteractiveQuestions(asker questionAsker, writer io.Writer) (int, error) {
	fmt.Fprintln(writer, "Stream Channeler custom media lister")
	fmt.Fprintln(writer)
	currentFolder, _ := os.Getwd()
	folder, askError := asker.ask("Folder to scan", currentFolder)
	if askError != nil {
		return exitCodeFailure, askError
	}
	folder = importer.ExpandHomeFolder(folder)
	if folderInfo, statError := os.Stat(folder); statError != nil || !folderInfo.IsDir() {
		fmt.Fprintf(writer, "%s is not a folder.\n", folder)
		return exitCodeFailure, nil
	}
	return runInteractiveScan(asker, writer, folder)
}

// TODO: Validate
// runInteractiveScan asks the questions for scanning a folder and writes its JSON.
func runInteractiveScan(asker questionAsker, writer io.Writer, folder string) (int, error) {
	fmt.Fprintln(writer)
	fmt.Fprintln(writer, "The prefix is added to the start of every path, such as the URL this")
	fmt.Fprintln(writer, "folder is served at. End it with / when it is a folder.")
	prefix, askError := asker.ask("Prefix (leave empty for none)", "")
	if askError != nil {
		return exitCodeFailure, askError
	}
	replacedPathStart := ""
	if prefix != "" {
		fmt.Fprintln(writer)
		fmt.Fprintln(writer, "The prefix can replace the start of each file's absolute path, such as")
		fmt.Fprintln(writer, "/mnt/media/. Leave it empty to put the prefix in front of each path")
		fmt.Fprintln(writer, "relative to the folder.")
		replacedPathStart, askError = asker.ask("Text the prefix replaces (leave empty for none)", "")
		if askError != nil {
			return exitCodeFailure, askError
		}
	}

	fmt.Fprintln(writer)
	outputFile, askError := asker.ask("Output file", importer.DefaultOutputFileName)
	if askError != nil {
		return exitCodeFailure, askError
	}
	outputFilePath := importer.OutputFileIn(folder, outputFile)

	listing, scanError := importer.ScanFolderToFile(folder, prefix, replacedPathStart, outputFilePath)
	if scanError != nil {
		fmt.Fprintln(writer, scanError)
		return exitCodeFailure, nil
	}
	fmt.Fprintln(writer)
	writeSummary(writer, listing, absolutePath(outputFilePath))
	return exitCodeSuccess, nil
}
