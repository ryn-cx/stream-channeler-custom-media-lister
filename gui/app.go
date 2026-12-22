// TODO: Validate
package main

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"

	wailsruntime "github.com/wailsapp/wails/v2/pkg/runtime"

	"github.com/ryn-cx/stream-channeler-custom-media-importer/importer"
)

// TODO: Validate
// App has the methods the window's page calls.
type App struct {
	windowContext context.Context
}

// TODO: Validate
// ScanRequest is what the page sends to scan a folder.
type ScanRequest struct {
	Folder            string `json:"folder"`
	Prefix            string `json:"prefix"`
	ReplacedPathStart string `json:"replacedPathStart"`
	OutputFile        string `json:"outputFile"`
}

// TODO: Validate
// ListingResult is what the page shows after the JSON is written.
type ListingResult struct {
	WrittenFileCount int                    `json:"writtenFileCount"`
	OutputFile       string                 `json:"outputFile"`
	SkippedFiles     []importer.SkippedFile `json:"skippedFiles"`
}

var errNoOutputFile = errors.New("choose where to write the JSON file")

// TODO: Validate
// newApp returns the app before its window opens.
func newApp() *App {
	return &App{}
}

// TODO: Validate
// startup keeps the window's context, which the file dialogs need.
func (app *App) startup(windowContext context.Context) {
	app.windowContext = windowContext
}

// TODO: Validate
// SelectFolder asks for a folder and returns it, or an empty string when the dialog
// is closed.
func (app *App) SelectFolder(currentFolder string) (string, error) {
	return wailsruntime.OpenDirectoryDialog(app.windowContext, wailsruntime.OpenDialogOptions{
		Title:            "Choose the folder to scan",
		DefaultDirectory: existingFolderOrEmpty(currentFolder),
	})
}

// TODO: Validate
// SelectOutputFile asks where to write the JSON file and returns it, or an empty
// string when the dialog is closed.
func (app *App) SelectOutputFile(currentOutputFile string) (string, error) {
	suggestedFileName := importer.DefaultOutputFileName
	if currentOutputFile != "" {
		suggestedFileName = filepath.Base(currentOutputFile)
	}
	return wailsruntime.SaveFileDialog(app.windowContext, wailsruntime.SaveDialogOptions{
		Title:            "Choose where to write the JSON file",
		DefaultDirectory: existingFolderOrEmpty(filepath.Dir(currentOutputFile)),
		DefaultFilename:  suggestedFileName,
		Filters:          []wailsruntime.FileFilter{{DisplayName: "JSON files (*.json)", Pattern: "*.json"}},
	})
}

// TODO: Validate
// DefaultOutputFileIn returns the default JSON file in the folder. It returns an empty
// string for an empty folder.
func (app *App) DefaultOutputFileIn(folder string) string {
	if folder == "" {
		return ""
	}
	return filepath.Join(folder, importer.DefaultOutputFileName)
}

// TODO: Validate
// ScanFolder lists the video files under the folder and writes their JSON.
func (app *App) ScanFolder(request ScanRequest) (ListingResult, error) {
	if strings.TrimSpace(request.Folder) == "" {
		return ListingResult{}, errors.New("choose the folder to scan")
	}
	outputFile, outputError := absoluteOutputFile(request.OutputFile)
	if outputError != nil {
		return ListingResult{}, outputError
	}
	listing, scanError := importer.ScanFolderToFile(
		importer.ExpandHomeFolder(strings.TrimSpace(request.Folder)),
		request.Prefix,
		request.ReplacedPathStart,
		outputFile,
	)
	if scanError != nil {
		return ListingResult{}, scanError
	}
	return listingResult(listing, outputFile), nil
}

// TODO: Validate
// ShowInFolder opens the file manager on the folder of the file, with the file
// selected where the file manager can select it.
func (app *App) ShowInFolder(filePath string) error {
	switch runtime.GOOS {
	case "windows":
		return exec.Command("explorer", "/select,", filePath).Start()
	case "darwin":
		return exec.Command("open", "-R", filePath).Start()
	default:
		return exec.Command("xdg-open", filepath.Dir(filePath)).Start()
	}
}

// TODO: Validate
// absoluteOutputFile returns the output file as an absolute path, or an error when no
// output file was chosen.
func absoluteOutputFile(outputFile string) (string, error) {
	outputFile = importer.ExpandHomeFolder(strings.TrimSpace(outputFile))
	if outputFile == "" {
		return "", errNoOutputFile
	}
	return filepath.Abs(outputFile)
}

// TODO: Validate
// listingResult returns what the page shows for a written listing.
func listingResult(listing importer.Listing, outputFile string) ListingResult {
	return ListingResult{
		WrittenFileCount: len(listing.FileEntries),
		OutputFile:       outputFile,
		SkippedFiles:     listing.SkippedFiles,
	}
}

// TODO: Validate
// existingFolderOrEmpty returns the folder when it exists, so a dialog does not fail
// to open on a folder that is gone, and an empty string otherwise.
func existingFolderOrEmpty(folder string) string {
	if folderInfo, statError := os.Stat(folder); statError == nil && folderInfo.IsDir() {
		return folder
	}
	return ""
}
