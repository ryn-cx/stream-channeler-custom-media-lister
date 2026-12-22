// TODO: Validate
package main

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/ryn-cx/stream-channeler-custom-media-importer/importer"
)

// TODO: Validate
// writeTestFile writes a file and its folders, and fails the test when it cannot.
func writeTestFile(t *testing.T, filePath string, fileText string) {
	t.Helper()
	if makeError := os.MkdirAll(filepath.Dir(filePath), 0o755); makeError != nil {
		t.Fatal(makeError)
	}
	if writeError := os.WriteFile(filePath, []byte(fileText), 0o644); writeError != nil {
		t.Fatal(writeError)
	}
}

// TODO: Validate
func TestScanFolderWritesTheJSONAndReturnsWhatWasLeftOut(t *testing.T) {
	moviesFolder := filepath.Join(t.TempDir(), "Movies")
	writeTestFile(t, filepath.Join(moviesFolder, "Movie Title (2009)", "Movie Title (2009).mkv"), "")
	writeTestFile(t, filepath.Join(moviesFolder, "Movie Title (2009)", "poster.jpg"), "")
	outputFile := filepath.Join(t.TempDir(), "out.json")

	listingResult, scanError := newApp().ScanFolder(ScanRequest{
		Folder:     moviesFolder,
		Prefix:     "https://example.com/",
		OutputFile: outputFile,
	})
	if scanError != nil {
		t.Fatal(scanError)
	}

	expectedListingResult := ListingResult{
		WrittenFileCount: 1,
		OutputFile:       outputFile,
		SkippedFiles:     []importer.SkippedFile{{Path: "Movie Title (2009)/poster.jpg", Reason: "not a video file"}},
	}
	if !reflect.DeepEqual(listingResult, expectedListingResult) {
		t.Errorf("listing result = %+v, want %+v", listingResult, expectedListingResult)
	}
	writtenJSON, _ := os.ReadFile(outputFile)
	if !strings.Contains(string(writtenJSON), "https://example.com/Movie%20Title%20(2009)/Movie%20Title%20(2009).mkv") {
		t.Errorf("written JSON = %s", writtenJSON)
	}
}

// TODO: Validate
func TestScanFolderNeedsAFolderAndAnOutputFile(t *testing.T) {
	testCases := []struct {
		scanRequest       ScanRequest
		expectedErrorText string
	}{
		{ScanRequest{OutputFile: "out.json"}, "choose the folder to scan"},
		{ScanRequest{Folder: t.TempDir()}, "choose where to write the JSON file"},
		{ScanRequest{Folder: filepath.Join(t.TempDir(), "missing"), OutputFile: filepath.Join(t.TempDir(), "out.json")}, "is not a folder"},
	}
	for _, testCase := range testCases {
		_, scanError := newApp().ScanFolder(testCase.scanRequest)
		if scanError == nil || !strings.Contains(scanError.Error(), testCase.expectedErrorText) {
			t.Errorf("%+v: error = %v, want %q", testCase.scanRequest, scanError, testCase.expectedErrorText)
		}
	}
}

// TODO: Validate
func TestDefaultOutputFileGoesInTheFolder(t *testing.T) {
	folder := t.TempDir()
	app := newApp()

	if outputFile := app.DefaultOutputFileIn(folder); outputFile != filepath.Join(folder, importer.DefaultOutputFileName) {
		t.Errorf("DefaultOutputFileIn(%q) = %q", folder, outputFile)
	}
	if outputFile := app.DefaultOutputFileIn(""); outputFile != "" {
		t.Errorf(`DefaultOutputFileIn("") = %q, want ""`, outputFile)
	}
}
