// TODO: Validate

// Package importer builds the JSON that Stream Channeler's custom media import reads,
// from the video files under a folder.
//
// Each file's title, year, ids, season, episodes, and air date are read from its path,
// which must be named the way Plex's naming guide describes, so the website does not
// have to read the names again.
package importer

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"unicode/utf8"

	"github.com/ryn-cx/stream-channeler-custom-media-importer/internal/filenames"
)

// LongestCustomMediaFilePath is the longest path, in characters, that Stream Channeler
// saves.
const LongestCustomMediaFilePath = 1024

// DefaultOutputFileName is the name of the JSON file written when no other name is
// given.
const DefaultOutputFileName = "custom-media.json"

// The characters a browser leaves as they are in a URL path, besides letters, digits,
// and `_.-~`, so an encoded path matches a link copied from the browser, such as
// `Show!%20(2026)`.
const urlSafeCharacters = "/!()'*~"

var digitRunPattern = regexp.MustCompile(`\d+`)

var webAddressPattern = regexp.MustCompile(`(?i)^https?://`)

// TODO: Validate
// FileEntry is one file in the JSON. Type is always written, as `movie` or `episode`.
// Any other field that could not be read from the path is left out.
type FileEntry struct {
	Path     string `json:"path"`
	Type     string `json:"type"`
	Title    string `json:"title,omitempty"`
	Year     int    `json:"year,omitempty"`
	TMDBID   *int   `json:"tmdb_id,omitempty"`
	IMDbID   string `json:"imdb_id,omitempty"`
	Season   *int   `json:"season,omitempty"`
	Episodes []int  `json:"episodes,omitempty"`
	AirDate  string `json:"air_date,omitempty"`
}

// TODO: Validate
// SkippedFile is a file left out of the JSON, with why.
type SkippedFile struct {
	Path   string `json:"path"`
	Reason string `json:"reason"`
}

// TODO: Validate
// Listing is the JSON entries for a set of files, and the files left out.
type Listing struct {
	FileEntries  []FileEntry
	SkippedFiles []SkippedFile
}

// TODO: Validate
// add adds the entry for a parsed file to the listing, or adds the file to the
// skipped files with why it was left out. skippedPath is the path the skipped file is
// shown with.
func (listing *Listing) add(parsedFile filenames.ParsedMediaFile, listedPath string, skippedPath string) {
	fileEntry, skipReason := FileEntryOrSkipReason(parsedFile, listedPath)
	if skipReason != "" {
		listing.SkippedFiles = append(listing.SkippedFiles, SkippedFile{Path: skippedPath, Reason: skipReason})
		return
	}
	listing.FileEntries = append(listing.FileEntries, fileEntry)
}

// TODO: Validate
// NaturalLess reports whether one slash-separated path sorts before another, comparing
// runs of digits as numbers, so `E2` sorts before `E10`, and other text without case.
func NaturalLess(firstPath string, secondPath string) bool {
	firstParts := naturalSortParts(firstPath)
	secondParts := naturalSortParts(secondPath)
	for index := 0; index < len(firstParts) && index < len(secondParts); index++ {
		if firstParts[index] == secondParts[index] {
			continue
		}
		// The parts take turns being text and digits, starting with text. Numbers that
		// only differ in leading zeros are equal, so the next parts decide.
		if index%2 == 1 {
			if digitsLess(firstParts[index], secondParts[index]) {
				return true
			}
			if digitsLess(secondParts[index], firstParts[index]) {
				return false
			}
			continue
		}
		return firstParts[index] < secondParts[index]
	}
	// When every shared part is equal, the path with fewer parts sorts first.
	return len(firstParts) < len(secondParts)
}

// TODO: Validate
// naturalSortParts splits a path into lowercase text and runs of digits, taking turns
// and starting with text, which may be empty.
func naturalSortParts(path string) []string {
	sortParts := []string{}
	textStart := 0
	for _, digitRun := range digitRunPattern.FindAllStringIndex(path, -1) {
		sortParts = append(sortParts, strings.ToLower(path[textStart:digitRun[0]]), path[digitRun[0]:digitRun[1]])
		textStart = digitRun[1]
	}
	return append(sortParts, strings.ToLower(path[textStart:]))
}

// TODO: Validate
// digitsLess reports whether one run of digits is a smaller number than another.
// Numbers that only differ in leading zeros are not less than each other.
func digitsLess(firstDigits string, secondDigits string) bool {
	// The digits are compared as text, so numbers too long to fit in an int still sort.
	firstNumber := strings.TrimLeft(firstDigits, "0")
	secondNumber := strings.TrimLeft(secondDigits, "0")
	if len(firstNumber) != len(secondNumber) {
		return len(firstNumber) < len(secondNumber)
	}
	return firstNumber < secondNumber
}

// TODO: Validate
// ListRelativeFilePaths returns the slash-separated paths of the files under the
// folder, relative to it, in natural order.
//
// Links to files and links to folders are followed, and each file is listed by the
// path through the link, not by the path of the file the link points to. A library of
// well-named links to badly named downloads is listed by the well-named paths. A link
// back to a folder that is already being listed is not followed, so a loop of links
// ends.
//
// Hidden files and files in hidden folders are left out. Folders inside the folder
// that cannot be read are left out.
func ListRelativeFilePaths(folder string) ([]string, error) {
	folderInfo, statError := os.Stat(folder)
	if statError != nil {
		return nil, statError
	}
	relativeFilePaths := []string{}
	listError := addFilesUnder(folder, "", []os.FileInfo{folderInfo}, &relativeFilePaths)
	if listError != nil {
		return nil, listError
	}
	sort.SliceStable(relativeFilePaths, func(firstIndex int, secondIndex int) bool {
		return NaturalLess(relativeFilePaths[firstIndex], relativeFilePaths[secondIndex])
	})
	return relativeFilePaths, nil
}

// TODO: Validate
// addFilesUnder adds the relative paths of the files under the folder to
// relativeFilePaths. relativeFolder is the folder's path relative to the scanned
// folder, and openFolderInfos are the folder and the folders above it that are being
// listed. It returns an error only when the folder itself cannot be read.
func addFilesUnder(
	folder string,
	relativeFolder string,
	openFolderInfos []os.FileInfo,
	relativeFilePaths *[]string,
) error {
	entries, readError := os.ReadDir(folder)
	if readError != nil {
		return readError
	}
	for _, entry := range entries {
		// A name that starts with a dot is hidden on macOS and Linux. The Windows hidden
		// attribute is not checked.
		if strings.HasPrefix(entry.Name(), ".") {
			continue
		}
		entryPath := filepath.Join(folder, entry.Name())
		relativeEntryPath := path.Join(relativeFolder, entry.Name())
		// os.Stat follows a link, so a link is listed as what it points to.
		entryInfo, statError := os.Stat(entryPath)
		if statError != nil {
			continue
		}
		if entryInfo.IsDir() {
			// Only the folders above this one are checked. A link back to one of them
			// would loop, but the same folder reached through two different links is
			// listed under both paths.
			if isOneOfTheFolders(entryInfo, openFolderInfos) {
				continue
			}
			// The full slice expression makes append copy the slice, so folders at
			// the same level do not write over each other's list.
			subfolderOpenFolderInfos := append(openFolderInfos[:len(openFolderInfos):len(openFolderInfos)], entryInfo)
			// A subfolder that cannot be read is left out instead of stopping the scan.
			_ = addFilesUnder(entryPath, relativeEntryPath, subfolderOpenFolderInfos, relativeFilePaths)
			continue
		}
		*relativeFilePaths = append(*relativeFilePaths, relativeEntryPath)
	}
	return nil
}

// TODO: Validate
// isOneOfTheFolders reports whether the folder is the same folder as one of the
// others, even when it is reached through a link.
func isOneOfTheFolders(folderInfo os.FileInfo, otherFolderInfos []os.FileInfo) bool {
	for _, otherFolderInfo := range otherFolderInfos {
		if os.SameFile(folderInfo, otherFolderInfo) {
			return true
		}
	}
	return false
}

// TODO: Validate
// FileEntryOrSkipReason returns the JSON entry for a parsed file, or why the file is
// left out. The reason is empty when the file has an entry.
func FileEntryOrSkipReason(parsedFile filenames.ParsedMediaFile, listedPath string) (FileEntry, string) {
	switch {
	case parsedFile.FileType == filenames.FileTypeNotVideo:
		return FileEntry{}, "not a video file"
	case parsedFile.FileType == filenames.FileTypeExtra:
		return FileEntry{}, "an extra, such as a trailer"
	case parsedFile.FileType == filenames.FileTypeNoLibraryFolder:
		return FileEntry{}, "not inside a TV Shows or Movies folder, so the media type is not known"
	// Stream Channeler counts the length in characters, not bytes.
	case utf8.RuneCountInString(listedPath) > LongestCustomMediaFilePath:
		return FileEntry{}, fmt.Sprintf(
			"the path is longer than %d characters, which Stream Channeler does not save",
			LongestCustomMediaFilePath,
		)
	}
	if parsedFile.Title.Name == "" && parsedFile.TMDBID == nil && parsedFile.IMDbID == "" {
		return FileEntry{}, "no show folder or title could be read from the path"
	}

	fileEntry := FileEntry{
		Path:   listedPath,
		Type:   string(parsedFile.FileType),
		Title:  parsedFile.Title.Name,
		Year:   parsedFile.Title.Year,
		TMDBID: parsedFile.TMDBID,
		IMDbID: parsedFile.IMDbID,
	}
	// Stream Channeler does not accept a season together with an air date, so a
	// date-based episode is written with only its date.
	if parsedFile.AirDate != nil {
		fileEntry.AirDate = parsedFile.AirDate.String()
	} else if parsedFile.FileType == filenames.FileTypeEpisode {
		fileEntry.Season = parsedFile.SeasonNumber
		fileEntry.Episodes = parsedFile.EpisodeNumbers
	}
	return fileEntry, ""
}

// TODO: Validate
// URLEncodePath percent-encodes a slash-separated path the way a browser shows a link,
// leaving letters, digits, slashes, and `_.-~!()'*` as they are.
func URLEncodePath(path string) string {
	var encodedPath strings.Builder
	// Each byte of a character outside ASCII is encoded on its own, as a browser does,
	// so a curly apostrophe becomes `%E2%80%99`.
	for _, pathByte := range []byte(path) {
		isUnreserved := (pathByte >= 'a' && pathByte <= 'z') ||
			(pathByte >= 'A' && pathByte <= 'Z') ||
			(pathByte >= '0' && pathByte <= '9') ||
			strings.IndexByte("_.-"+urlSafeCharacters, pathByte) >= 0
		if isUnreserved {
			encodedPath.WriteByte(pathByte)
		} else {
			fmt.Fprintf(&encodedPath, "%%%02X", pathByte)
		}
	}
	return encodedPath.String()
}

// TODO: Validate
// IsWebAddress reports whether the text starts with http:// or https://, the same check
// Stream Channeler uses to decide whether a custom media path is opened as a link.
func IsWebAddress(text string) bool {
	return webAddressPattern.MatchString(strings.TrimSpace(text))
}

// TODO: Validate
// absoluteFolderNames returns the names of every folder in an absolute folder path,
// outermost first, without the drive or volume.
func absoluteFolderNames(absoluteFolder string) []string {
	folderNames := []string{}
	// The volume, such as `C:` or `\\server\share`, is not a folder name.
	pathWithoutVolume := strings.TrimPrefix(absoluteFolder, filepath.VolumeName(absoluteFolder))
	for _, folderName := range strings.Split(filepath.ToSlash(pathWithoutVolume), "/") {
		if folderName != "" {
			folderNames = append(folderNames, folderName)
		}
	}
	return folderNames
}

// TODO: Validate
// ScanFolder returns the JSON entries for every video file under the folder, and the
// files left out with their paths relative to the folder.
//
// Each listed path is the prefix followed by the file's path relative to the folder.
// When replacedPathStart is given, the prefix takes the place of replacedPathStart at
// the start of the file's absolute path instead. The part after the prefix is
// percent-encoded when the prefix is a web address, because Stream Channeler opens a
// web address as a link and only decodes the paths of web addresses. A local path is
// left as it is.
//
// The file type, title, year, ids, season, episodes, and air date are read from the file's
// absolute path, so the TV Shows or Movies folder is found even when the scanned
// folder is a show or season folder inside it. Links in that path are not resolved, so
// the names are the ones the user chose for the links.
func ScanFolder(folder string, prefix string, replacedPathStart string) (Listing, error) {
	listing := Listing{FileEntries: []FileEntry{}, SkippedFiles: []SkippedFile{}}

	absoluteFolder, err := filepath.Abs(folder)
	// Not sure when this error would actually occur.
	if err != nil {
		return listing, err
	}

	folderPathAfterReplacedStart, replaceError := folderPathAfterReplacedPathStart(absoluteFolder, replacedPathStart)
	if replaceError != nil {
		return listing, replaceError
	}

	relativeFilePaths, listError := ListRelativeFilePaths(absoluteFolder)
	if listError != nil {
		return listing, listError
	}
	folderNames := absoluteFolderNames(absoluteFolder)
	isPrefixAWebAddress := IsWebAddress(prefix)
	for _, relativeFilePath := range relativeFilePaths {
		listedPath := folderPathAfterReplacedStart + relativeFilePath
		if isPrefixAWebAddress {
			listedPath = URLEncodePath(listedPath)
		}
		// folderNames is copied before the file's path is added to it, so append does
		// not write into the slice that every file uses.
		parsedFile := filenames.ParseMediaFilePath(strings.Join(append(append([]string{}, folderNames...), relativeFilePath), "/"))
		// The prefix is written as the user typed it, and only the path after it is
		// encoded.
		listing.add(parsedFile, prefix+listedPath, relativeFilePath)
	}
	return listing, nil
}

// TODO: Validate
// WriteJSON writes the entries as the `files` list of a JSON object, which is the body
// that Stream Channeler's custom media import reads.
func WriteJSON(writer io.Writer, fileEntries []FileEntry) error {
	jsonEncoder := json.NewEncoder(writer)
	// Names such as `Movie Title With & Ampersand` keep their `&` instead of having it
	// written as `\u0026`.
	jsonEncoder.SetEscapeHTML(false)
	jsonEncoder.SetIndent("", "  ")
	return jsonEncoder.Encode(struct {
		Files []FileEntry `json:"files"`
	}{Files: fileEntries})
}

// TODO: Validate
// WriteJSONFile writes the entries to a JSON file, replacing the file if it exists.
func WriteJSONFile(outputFile string, fileEntries []FileEntry) error {
	// The JSON is built in memory first, so an encoding error does not leave a
	// half-written file.
	var jsonText strings.Builder
	if encodeError := WriteJSON(&jsonText, fileEntries); encodeError != nil {
		return encodeError
	}
	return os.WriteFile(outputFile, []byte(jsonText.String()), 0o644)
}

// TODO: Validate
// OutputFileIn returns where an output file goes: the output file itself when it is
// absolute, otherwise the output file in the folder. An empty output file is the
// default file name.
func OutputFileIn(folder string, outputFile string) string {
	outputFile = ExpandHomeFolder(outputFile)
	if outputFile == "" {
		outputFile = DefaultOutputFileName
	}
	if filepath.IsAbs(outputFile) {
		return outputFile
	}
	return filepath.Join(folder, outputFile)
}

// TODO: Validate
// ExpandHomeFolder replaces a `~` at the start of a path with the user's home folder.
func ExpandHomeFolder(path string) string {
	// A shell expands `~` in a command, but a path typed at a prompt or in the app does
	// not pass through a shell.
	if path != "~" && !strings.HasPrefix(path, "~/") && !strings.HasPrefix(path, `~\`) {
		return path
	}
	homeFolder, homeError := os.UserHomeDir()
	if homeError != nil {
		return path
	}
	return filepath.Join(homeFolder, path[1:])
}

// ErrNotAFolder is returned when the folder to scan is not a folder.
var ErrNotAFolder = errors.New("not a folder")

// ErrFolderOutsideReplacedPathStart is returned when the scanned folder's path does not
// start with the text that the prefix replaces.
var ErrFolderOutsideReplacedPathStart = errors.New("does not start with")

// TODO: Validate
// folderPathAfterReplacedPathStart returns the part of the folder's absolute path that
// is left after replacedPathStart is removed from its start, with a slash at the end,
// so the prefix can be put in place of replacedPathStart. Paths are compared with
// forward slashes, so `D:\Media\` and `D:/Media/` are the same. An empty
// replacedPathStart returns an empty string, so each file's path stays relative to
// the folder.
func folderPathAfterReplacedPathStart(absoluteFolder string, replacedPathStart string) (string, error) {
	if replacedPathStart == "" {
		return "", nil
	}
	folderPath := strings.TrimSuffix(filepath.ToSlash(absoluteFolder), "/") + "/"
	slashReplacedPathStart := filepath.ToSlash(replacedPathStart)
	if !strings.HasPrefix(folderPath, slashReplacedPathStart) {
		return "", fmt.Errorf("%s %w %s", folderPath, ErrFolderOutsideReplacedPathStart, slashReplacedPathStart)
	}
	return strings.TrimPrefix(folderPath, slashReplacedPathStart), nil
}

// TODO: Validate
// ScanFolderToFile scans the folder and writes its JSON to the output file.
func ScanFolderToFile(folder string, prefix string, replacedPathStart string, outputFile string) (Listing, error) {
	if folderInfo, statError := os.Stat(folder); statError != nil || !folderInfo.IsDir() {
		return Listing{}, fmt.Errorf("%s is %w", folder, ErrNotAFolder)
	}
	listing, scanError := ScanFolder(folder, prefix, replacedPathStart)
	if scanError != nil {
		return listing, scanError
	}
	return listing, WriteJSONFile(outputFile, listing.FileEntries)
}
