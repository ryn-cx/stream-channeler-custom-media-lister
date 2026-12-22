// TODO: Validate
package cli

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/ryn-cx/stream-channeler-custom-media-importer/importer"
)

// TODO: Validate
// createMovieLibrary creates a movie, a subtitle, and a trailer under the folder.
func createMovieLibrary(t *testing.T, moviesFolder string) {
	t.Helper()
	movieFolder := filepath.Join(moviesFolder, "Movie Title (2009)")
	if makeError := os.MkdirAll(movieFolder, 0o755); makeError != nil {
		t.Fatal(makeError)
	}
	for _, fileName := range []string{"Movie Title (2009).mkv", "Movie Title (2009).en.srt", "Teaser-trailer.mp4"} {
		if writeError := os.WriteFile(filepath.Join(movieFolder, fileName), nil, 0o644); writeError != nil {
			t.Fatal(writeError)
		}
	}
}

// TODO: Validate
// readListedPaths returns the paths in a file list the lister wrote.
func readListedPaths(t *testing.T, listFile string) []string {
	t.Helper()
	listText, readError := os.ReadFile(listFile)
	if readError != nil {
		t.Fatal(readError)
	}
	return splitListedPaths(t, string(listText))
}

// TODO: Validate
// splitListedPaths returns the paths in the lister's output, which has one path on
// each line and ends with a line break.
func splitListedPaths(t *testing.T, listText string) []string {
	t.Helper()
	if !strings.HasSuffix(listText, "\n") {
		t.Fatalf("the list does not end with a line break: %q", listText)
	}
	return strings.Split(strings.TrimSuffix(listText, "\n"), "\n")
}

// TODO: Validate
// runCommand runs the command line with the arguments, and returns its exit code,
// standard output, and standard error.
func runCommand(arguments ...string) (int, string, string) {
	var standardOutput, standardError strings.Builder
	exitCode := Run(arguments, &standardOutput, &standardError)
	return exitCode, standardOutput.String(), standardError.String()
}

// TODO: Validate
// movieLibraryListedPaths returns the listed paths of the two video files
// createMovieLibrary creates, with the prefix in front of each path relative to the
// movies folder.
func movieLibraryListedPaths(prefix string) []string {
	return []string{prefix + "Movie Title (2009)/Movie Title (2009).mkv", prefix + "Movie Title (2009)/Teaser-trailer.mp4"}
}

// TODO: Validate
// encodedMovieLibraryListedPaths returns the listed paths of the two video files
// createMovieLibrary creates, URL encoded after the web address prefix.
func encodedMovieLibraryListedPaths(webAddressPrefix string) []string {
	return []string{
		webAddressPrefix + "Movie%20Title%20(2009)/Movie%20Title%20(2009).mkv",
		webAddressPrefix + "Movie%20Title%20(2009)/Teaser-trailer.mp4",
	}
}

// TODO: Validate
// assertListedPaths fails the test when the listed paths differ from the expected ones.
func assertListedPaths(t *testing.T, listedPaths []string, expectedListedPaths []string) {
	t.Helper()
	if !reflect.DeepEqual(listedPaths, expectedListedPaths) {
		t.Errorf("listed paths = %q, want %q", listedPaths, expectedListedPaths)
	}
}

// TODO: Validate
func TestWritesTheListToTheFolderByDefault(t *testing.T) {
	moviesFolder := filepath.Join(t.TempDir(), "Movies")
	createMovieLibrary(t, moviesFolder)

	exitCode, standardOutput, standardError := runCommand(moviesFolder)

	if exitCode != 0 || standardOutput != "" {
		t.Fatalf("exit code = %d, standard output = %q\n%s", exitCode, standardOutput, standardError)
	}
	outputFile := filepath.Join(moviesFolder, importer.DefaultOutputFileName)
	assertListedPaths(t, readListedPaths(t, outputFile), movieLibraryListedPaths(""))
	for _, expectedLine := range []string{
		"Wrote 2 files to " + outputFile,
		"Left out 1 files:",
		"  Movie Title (2009)/Movie Title (2009).en.srt: not a video file",
	} {
		if !strings.Contains(standardError, expectedLine+"\n") {
			t.Errorf("standard error does not have %q:\n%s", expectedLine, standardError)
		}
	}
}

// TODO: Validate
func TestURLEncodesAfterAWebAddressPrefix(t *testing.T) {
	moviesFolder := filepath.Join(t.TempDir(), "Movies")
	createMovieLibrary(t, moviesFolder)

	exitCode, _, standardError := runCommand("--prefix", "https://example.com/Movies/", moviesFolder)

	if exitCode != 0 {
		t.Fatalf("exit code = %d\n%s", exitCode, standardError)
	}
	listedPaths := readListedPaths(t, filepath.Join(moviesFolder, importer.DefaultOutputFileName))
	assertListedPaths(t, listedPaths, encodedMovieLibraryListedPaths("https://example.com/Movies/"))
}

// TODO: Validate
func TestDoesNotURLEncodeAfterALocalPrefix(t *testing.T) {
	for _, localPrefix := range []string{"", "/mnt/media/Movies/", "D:\\Movies\\"} {
		moviesFolder := filepath.Join(t.TempDir(), "Movies")
		createMovieLibrary(t, moviesFolder)

		runCommand("--prefix", localPrefix, moviesFolder)

		listedPaths := readListedPaths(t, filepath.Join(moviesFolder, importer.DefaultOutputFileName))
		assertListedPaths(t, listedPaths, movieLibraryListedPaths(localPrefix))
	}
}

// TODO: Validate
// TestReplacesThePathStartWithThePrefixOrRemovesIt checks that --replace replaces the
// start of each absolute path with the prefix, and removes it when there is no prefix.
func TestReplacesThePathStartWithThePrefixOrRemovesIt(t *testing.T) {
	testCases := []struct {
		prefix              string
		expectedListedPaths func(string) []string
		expectedPathsPrefix string
	}{
		{"https://example.com/", encodedMovieLibraryListedPaths, "https://example.com/Movies/"},
		{"/srv/", movieLibraryListedPaths, "/srv/Movies/"},
		{"", movieLibraryListedPaths, "Movies/"},
	}
	for _, testCase := range testCases {
		mediaFolder := filepath.Join(t.TempDir(), "media")
		moviesFolder := filepath.Join(mediaFolder, "Movies")
		createMovieLibrary(t, moviesFolder)

		exitCode, standardOutput, standardError := runCommand(
			"--prefix", testCase.prefix, "--replace", filepath.ToSlash(mediaFolder)+"/", "--output", "-", moviesFolder,
		)

		if exitCode != 0 {
			t.Fatalf("%q: exit code = %d\n%s", testCase.prefix, exitCode, standardError)
		}
		assertListedPaths(t, splitListedPaths(t, standardOutput), testCase.expectedListedPaths(testCase.expectedPathsPrefix))
	}
}

// TODO: Validate
func TestFailsWhenTheFolderDoesNotStartWithTheReplacedText(t *testing.T) {
	moviesFolder := filepath.Join(t.TempDir(), "Movies")
	createMovieLibrary(t, moviesFolder)

	exitCode, _, standardError := runCommand("--replace", "/somewhere/else/", moviesFolder)

	if exitCode != 1 || !strings.Contains(standardError, "does not start with") {
		t.Errorf("exit code = %d, standard error = %q", exitCode, standardError)
	}
}

// TODO: Validate
func TestWritesTheListToARelativeOrAbsoluteOutputPath(t *testing.T) {
	moviesFolder := filepath.Join(t.TempDir(), "Movies")
	createMovieLibrary(t, moviesFolder)
	absoluteOutputFile := filepath.Join(t.TempDir(), "elsewhere.txt")

	for outputFile, expectedOutputFilePath := range map[string]string{
		"list.txt":         filepath.Join(moviesFolder, "list.txt"),
		absoluteOutputFile: absoluteOutputFile,
	} {
		if exitCode, _, standardError := runCommand("--output", outputFile, moviesFolder); exitCode != 0 {
			t.Fatalf("%q: exit code = %d\n%s", outputFile, exitCode, standardError)
		}
		assertListedPaths(t, readListedPaths(t, expectedOutputFilePath), movieLibraryListedPaths(""))
	}
}

// TODO: Validate
func TestTakesTheOptionsBeforeOrAfterTheFolder(t *testing.T) {
	for _, optionsComeFirst := range []bool{true, false} {
		moviesFolder := filepath.Join(t.TempDir(), "Movies")
		createMovieLibrary(t, moviesFolder)
		outputFile := filepath.Join(t.TempDir(), "out.txt")
		options := []string{"--prefix", "https://example.com/", "--output", outputFile}
		arguments := append(options, moviesFolder)
		if !optionsComeFirst {
			arguments = append([]string{moviesFolder}, options...)
		}

		exitCode, _, standardError := runCommand(arguments...)

		if exitCode != 0 {
			t.Fatalf("exit code = %d\n%s", exitCode, standardError)
		}
		assertListedPaths(t, readListedPaths(t, outputFile), encodedMovieLibraryListedPaths("https://example.com/"))
	}
}

// TODO: Validate
func TestWritesToStandardOutput(t *testing.T) {
	moviesFolder := filepath.Join(t.TempDir(), "Movies")
	createMovieLibrary(t, moviesFolder)

	exitCode, standardOutput, standardError := runCommand("--output", "-", moviesFolder)

	if exitCode != 0 {
		t.Fatalf("exit code = %d\n%s", exitCode, standardError)
	}
	assertListedPaths(t, splitListedPaths(t, standardOutput), movieLibraryListedPaths(""))
	if !strings.Contains(standardError, "Wrote 2 files to standard output") {
		t.Errorf("standard error = %q", standardError)
	}
	if _, statError := os.Stat(filepath.Join(moviesFolder, importer.DefaultOutputFileName)); statError == nil {
		t.Error("a file list was written to the folder")
	}
}

// TODO: Validate
func TestFailsOnAFolderThatDoesNotExistOrIsAFile(t *testing.T) {
	textFile := filepath.Join(t.TempDir(), "paths.txt")
	if writeError := os.WriteFile(textFile, []byte("/Movies/Movie Title (2009).mkv\n"), 0o644); writeError != nil {
		t.Fatal(writeError)
	}

	for _, notAFolder := range []string{filepath.Join(t.TempDir(), "missing"), textFile} {
		exitCode, _, standardError := runCommand(notAFolder)

		if exitCode != 1 || !strings.Contains(standardError, "is not a folder") {
			t.Errorf("%q: exit code = %d, standard error = %q", notAFolder, exitCode, standardError)
		}
	}
}

// TODO: Validate
func TestRejectsWrongArguments(t *testing.T) {
	testCases := []struct {
		arguments         []string
		expectedErrorText string
	}{
		{[]string{}, "Give one folder to scan."},
		{[]string{"a", "b"}, "Give one folder to scan."},
		{[]string{"--unknown", "a"}, "flag provided but not defined: -unknown"},
		{[]string{"--prefix"}, "flag needs an argument: -prefix"},
	}
	for _, testCase := range testCases {
		exitCode, _, standardError := runCommand(testCase.arguments...)

		if exitCode != 2 || !strings.Contains(standardError, testCase.expectedErrorText) || !strings.Contains(standardError, "Usage:") {
			t.Errorf("%q: exit code = %d, standard error = %q", testCase.arguments, exitCode, standardError)
		}
	}
}

// TODO: Validate
func TestShowsTheVersionAndTheUsage(t *testing.T) {
	if exitCode, standardOutput, _ := runCommand("--version"); exitCode != 0 || standardOutput != Version+"\n" {
		t.Errorf("--version: exit code = %d, output = %q", exitCode, standardOutput)
	}
	if exitCode, standardOutput, _ := runCommand("--help"); exitCode != 0 || !strings.Contains(standardOutput, "Usage:") {
		t.Errorf("--help: exit code = %d, output = %q", exitCode, standardOutput)
	}
}
