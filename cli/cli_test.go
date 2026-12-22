// TODO: Validate
package cli

import (
	"encoding/json"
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
// readFileEntries returns the file entries of a JSON file the importer wrote.
func readFileEntries(t *testing.T, jsonFile string) []importer.FileEntry {
	t.Helper()
	jsonText, readError := os.ReadFile(jsonFile)
	if readError != nil {
		t.Fatal(readError)
	}
	return decodeFileEntries(t, string(jsonText))
}

// TODO: Validate
// decodeFileEntries returns the file entries of the importer's JSON.
func decodeFileEntries(t *testing.T, jsonText string) []importer.FileEntry {
	t.Helper()
	var importerJSON struct {
		Files []importer.FileEntry `json:"files"`
	}
	if decodeError := json.Unmarshal([]byte(jsonText), &importerJSON); decodeError != nil {
		t.Fatalf("%v in %q", decodeError, jsonText)
	}
	return importerJSON.Files
}

// TODO: Validate
// runCommand runs the command line with the arguments and standard input, and returns
// its exit code, standard output, and standard error.
func runCommand(arguments []string, standardInputText string) (int, string, string) {
	var standardOutput, standardError strings.Builder
	exitCode := Run(arguments, strings.NewReader(standardInputText), &standardOutput, &standardError)
	return exitCode, standardOutput.String(), standardError.String()
}

// TODO: Validate
// movieTitleEntry is the entry for the movie createMovieLibrary creates, with the given
// path.
func movieTitleEntry(path string) importer.FileEntry {
	return importer.FileEntry{Path: path, Type: "movie", Title: "Movie Title", Year: 2009}
}

// TODO: Validate
func TestAsksTheQuestionsAndUsesTheDefaultAnswers(t *testing.T) {
	moviesFolder := filepath.Join(t.TempDir(), "Movies")
	createMovieLibrary(t, moviesFolder)
	t.Chdir(moviesFolder)
	currentFolder, _ := os.Getwd()

	exitCode, standardOutput, _ := runCommand(nil, "\n\n\n")

	if exitCode != 0 {
		t.Fatalf("exit code = %d\n%s", exitCode, standardOutput)
	}
	for _, expectedPrompt := range []string{
		"Folder to scan [" + currentFolder + "]: ",
		"Prefix (leave empty for none): ",
		"Output JSON file [custom-media.json]: ",
	} {
		if !strings.Contains(standardOutput, expectedPrompt) {
			t.Errorf("the output does not ask %q:\n%s", expectedPrompt, standardOutput)
		}
	}
	outputFile := filepath.Join(currentFolder, importer.DefaultOutputFileName)
	fileEntries := readFileEntries(t, outputFile)
	if !reflect.DeepEqual(fileEntries, []importer.FileEntry{movieTitleEntry("Movie Title (2009)/Movie Title (2009).mkv")}) {
		t.Errorf("file entries = %+v", fileEntries)
	}
	for _, expectedLine := range []string{
		"Wrote 1 files to " + outputFile,
		"Left out 2 files:",
		"  Movie Title (2009)/Movie Title (2009).en.srt: not a video file",
		"  Movie Title (2009)/Teaser-trailer.mp4: an extra, such as a trailer",
	} {
		if !strings.Contains(standardOutput, expectedLine+"\n") {
			t.Errorf("the output does not have %q:\n%s", expectedLine, standardOutput)
		}
	}
}

// TODO: Validate
func TestUsesTypedAnswersAndURLEncodesAfterAWebAddressPrefix(t *testing.T) {
	moviesFolder := filepath.Join(t.TempDir(), "Movies")
	createMovieLibrary(t, moviesFolder)

	exitCode, standardOutput, _ := runCommand(nil, moviesFolder+"\nhttps://example.com/Movies/\n\nlist.json\n")

	if exitCode != 0 {
		t.Fatalf("exit code = %d\n%s", exitCode, standardOutput)
	}
	fileEntries := readFileEntries(t, filepath.Join(moviesFolder, "list.json"))
	expectedFileEntries := []importer.FileEntry{movieTitleEntry("https://example.com/Movies/Movie%20Title%20(2009)/Movie%20Title%20(2009).mkv")}
	if !reflect.DeepEqual(fileEntries, expectedFileEntries) {
		t.Errorf("file entries = %+v", fileEntries)
	}
}

// TODO: Validate
func TestDoesNotURLEncodeAfterALocalPrefix(t *testing.T) {
	for _, localPrefix := range []string{"", "/mnt/media/Movies/", "D:\\Movies\\"} {
		moviesFolder := filepath.Join(t.TempDir(), "Movies")
		createMovieLibrary(t, moviesFolder)

		runCommand(nil, moviesFolder+"\n"+localPrefix+"\n\n\n")

		fileEntries := readFileEntries(t, filepath.Join(moviesFolder, importer.DefaultOutputFileName))
		if expectedPath := localPrefix + "Movie Title (2009)/Movie Title (2009).mkv"; fileEntries[0].Path != expectedPath {
			t.Errorf("%q: path = %q, want %q", localPrefix, fileEntries[0].Path, expectedPath)
		}
	}
}

// TODO: Validate
// TestAsksForTheTextThePrefixReplacesOnlyAfterAPrefix checks that the question is
// asked when a prefix is typed, and that its answer is replaced by the prefix.
func TestAsksForTheTextThePrefixReplacesOnlyAfterAPrefix(t *testing.T) {
	mediaFolder := filepath.Join(t.TempDir(), "media")
	moviesFolder := filepath.Join(mediaFolder, "Movies")
	createMovieLibrary(t, moviesFolder)
	replacedPathStart := filepath.ToSlash(mediaFolder) + "/"

	exitCode, standardOutput, _ := runCommand(nil, moviesFolder+"\n/srv/\n"+replacedPathStart+"\n\n")

	if exitCode != 0 {
		t.Fatalf("exit code = %d\n%s", exitCode, standardOutput)
	}
	fileEntries := readFileEntries(t, filepath.Join(moviesFolder, importer.DefaultOutputFileName))
	if expectedPath := "/srv/Movies/Movie Title (2009)/Movie Title (2009).mkv"; fileEntries[0].Path != expectedPath {
		t.Errorf("path = %q, want %q", fileEntries[0].Path, expectedPath)
	}
	if _, noPrefixOutput, _ := runCommand(nil, moviesFolder+"\n\n\n"); strings.Contains(noPrefixOutput, "Text the prefix replaces") {
		t.Errorf("it asked for the text the prefix replaces without a prefix:\n%s", noPrefixOutput)
	}
}

// TODO: Validate
func TestScanCommandReplacesThePathStartWithThePrefix(t *testing.T) {
	mediaFolder := filepath.Join(t.TempDir(), "media")
	moviesFolder := filepath.Join(mediaFolder, "Movies")
	createMovieLibrary(t, moviesFolder)

	exitCode, standardOutput, standardError := runCommand(
		[]string{"scan", "--prefix", "https://example.com/", "--replace", filepath.ToSlash(mediaFolder) + "/", "--output", "-", moviesFolder},
		"",
	)

	if exitCode != 0 {
		t.Fatalf("exit code = %d\n%s", exitCode, standardError)
	}
	expectedFileEntries := []importer.FileEntry{movieTitleEntry("https://example.com/Movies/Movie%20Title%20(2009)/Movie%20Title%20(2009).mkv")}
	if fileEntries := decodeFileEntries(t, standardOutput); !reflect.DeepEqual(fileEntries, expectedFileEntries) {
		t.Errorf("file entries = %+v", fileEntries)
	}
}

// TODO: Validate
func TestWritesTheJSONToAnAbsoluteOutputPath(t *testing.T) {
	moviesFolder := filepath.Join(t.TempDir(), "Movies")
	createMovieLibrary(t, moviesFolder)
	outputFile := filepath.Join(t.TempDir(), "elsewhere.json")

	runCommand(nil, moviesFolder+"\n\n"+outputFile+"\n")

	if fileEntries := readFileEntries(t, outputFile); fileEntries[0].Title != "Movie Title" {
		t.Errorf("file entries = %+v", fileEntries)
	}
}

// TODO: Validate
func TestStopsWhenTheFolderDoesNotExistOrIsAFile(t *testing.T) {
	missingFolder := filepath.Join(t.TempDir(), "missing")
	textFile := filepath.Join(t.TempDir(), "paths.txt")
	if writeError := os.WriteFile(textFile, []byte("/Movies/Movie Title (2009).mkv\n"), 0o644); writeError != nil {
		t.Fatal(writeError)
	}

	for _, notAFolder := range []string{missingFolder, textFile} {
		exitCode, standardOutput, _ := runCommand(nil, notAFolder+"\n")

		if exitCode != 1 {
			t.Errorf("%q: exit code = %d, want 1", notAFolder, exitCode)
		}
		if !strings.Contains(standardOutput, notAFolder+" is not a folder.") {
			t.Errorf("%q: output = %q", notAFolder, standardOutput)
		}
		if strings.Contains(standardOutput, "Prefix") {
			t.Errorf("%q: it asked more questions:\n%s", notAFolder, standardOutput)
		}
	}
}

// TODO: Validate
func TestExitsQuietlyWhenTheInputEnds(t *testing.T) {
	for _, standardInputText := range []string{"", "/\n"} {
		if exitCode, _, _ := runCommand(nil, standardInputText); exitCode != 130 {
			t.Errorf("%q: exit code = %d, want 130", standardInputText, exitCode)
		}
	}
}

// TODO: Validate
func TestReadsALastAnswerWithoutALineBreak(t *testing.T) {
	moviesFolder := filepath.Join(t.TempDir(), "Movies")
	createMovieLibrary(t, moviesFolder)

	exitCode, standardOutput, _ := runCommand(nil, moviesFolder+"\n\nlast.json")

	if exitCode != 0 {
		t.Fatalf("exit code = %d\n%s", exitCode, standardOutput)
	}
	readFileEntries(t, filepath.Join(moviesFolder, "last.json"))
}

// TODO: Validate
func TestScanCommandTakesFlagsBeforeOrAfterTheFolder(t *testing.T) {
	for _, flagsComeFirst := range []bool{true, false} {
		moviesFolder := filepath.Join(t.TempDir(), "Movies")
		createMovieLibrary(t, moviesFolder)
		outputFile := filepath.Join(t.TempDir(), "out.json")
		flags := []string{"--prefix", "https://example.com/", "--output", outputFile}
		arguments := append([]string{"scan"}, append(flags, moviesFolder)...)
		if !flagsComeFirst {
			arguments = append([]string{"scan", moviesFolder}, flags...)
		}

		exitCode, _, standardError := runCommand(arguments, "")

		if exitCode != 0 {
			t.Fatalf("exit code = %d\n%s", exitCode, standardError)
		}
		expectedFileEntries := []importer.FileEntry{movieTitleEntry("https://example.com/Movie%20Title%20(2009)/Movie%20Title%20(2009).mkv")}
		if fileEntries := readFileEntries(t, outputFile); !reflect.DeepEqual(fileEntries, expectedFileEntries) {
			t.Errorf("file entries = %+v", fileEntries)
		}
		if !strings.Contains(standardError, "Wrote 1 files to "+outputFile) || !strings.Contains(standardError, "Left out 2 files:") {
			t.Errorf("standard error = %q", standardError)
		}
	}
}

// TODO: Validate
func TestScanCommandWritesToTheFolderByDefault(t *testing.T) {
	moviesFolder := filepath.Join(t.TempDir(), "Movies")
	createMovieLibrary(t, moviesFolder)

	exitCode, standardOutput, standardError := runCommand([]string{"scan", moviesFolder}, "")

	if exitCode != 0 || standardOutput != "" {
		t.Fatalf("exit code = %d, standard output = %q\n%s", exitCode, standardOutput, standardError)
	}
	readFileEntries(t, filepath.Join(moviesFolder, importer.DefaultOutputFileName))
}

// TODO: Validate
func TestScanCommandWritesToStandardOutput(t *testing.T) {
	moviesFolder := filepath.Join(t.TempDir(), "Movies")
	createMovieLibrary(t, moviesFolder)

	exitCode, standardOutput, standardError := runCommand([]string{"scan", "--output", "-", moviesFolder}, "")

	if exitCode != 0 {
		t.Fatalf("exit code = %d\n%s", exitCode, standardError)
	}
	if fileEntries := decodeFileEntries(t, standardOutput); !reflect.DeepEqual(fileEntries, []importer.FileEntry{movieTitleEntry("Movie Title (2009)/Movie Title (2009).mkv")}) {
		t.Errorf("file entries = %+v", fileEntries)
	}
	if !strings.Contains(standardError, "Wrote 1 files to standard output") {
		t.Errorf("standard error = %q", standardError)
	}
	if _, statError := os.Stat(filepath.Join(moviesFolder, importer.DefaultOutputFileName)); statError == nil {
		t.Error("a JSON file was written to the folder")
	}
}

// TODO: Validate
func TestScanCommandFailsOnAFolderThatDoesNotExist(t *testing.T) {
	exitCode, _, standardError := runCommand([]string{"scan", filepath.Join(t.TempDir(), "missing")}, "")

	if exitCode != 1 || !strings.Contains(standardError, "is not a folder") {
		t.Errorf("exit code = %d, standard error = %q", exitCode, standardError)
	}
}

// TODO: Validate
func TestRejectsWrongArguments(t *testing.T) {
	testCases := []struct {
		arguments         []string
		expectedExitCode  int
		expectedErrorText string
	}{
		{[]string{"unknown"}, 2, `Unknown command "unknown".`},
		{[]string{"scan"}, 2, "scan needs one folder."},
		{[]string{"scan", "a", "b"}, 2, "scan needs one folder."},
		{[]string{"scan", "--unknown", "a"}, 2, "flag provided but not defined: -unknown"},
		{[]string{"list", "a"}, 2, `Unknown command "list".`},
	}
	for _, testCase := range testCases {
		exitCode, _, standardError := runCommand(testCase.arguments, "")

		if exitCode != testCase.expectedExitCode || !strings.Contains(standardError, testCase.expectedErrorText) {
			t.Errorf("%q: exit code = %d, standard error = %q", testCase.arguments, exitCode, standardError)
		}
	}
}

// TODO: Validate
func TestShowsTheVersionAndTheUsage(t *testing.T) {
	if exitCode, standardOutput, _ := runCommand([]string{"--version"}, ""); exitCode != 0 || standardOutput != Version+"\n" {
		t.Errorf("--version: exit code = %d, output = %q", exitCode, standardOutput)
	}
	if exitCode, standardOutput, _ := runCommand([]string{"--help"}, ""); exitCode != 0 || !strings.Contains(standardOutput, "Usage:") {
		t.Errorf("--help: exit code = %d, output = %q", exitCode, standardOutput)
	}
}
