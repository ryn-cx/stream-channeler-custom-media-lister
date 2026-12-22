// TODO: Validate
package importer

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"

	"github.com/ryn-cx/stream-channeler-custom-media-importer/internal/filenames"
)

// TODO: Validate
// createFiles creates an empty file at each slash-separated path under the folder,
// with its folders.
func createFiles(t *testing.T, folder string, relativePaths []string) {
	t.Helper()
	for _, relativePath := range relativePaths {
		filePath := filepath.Join(folder, filepath.FromSlash(relativePath))
		if makeError := os.MkdirAll(filepath.Dir(filePath), 0o755); makeError != nil {
			t.Fatal(makeError)
		}
		if writeError := os.WriteFile(filePath, nil, 0o644); writeError != nil {
			t.Fatal(writeError)
		}
	}
}

// TODO: Validate
// scanFolder scans the folder and fails the test when the scan fails.
func scanFolder(t *testing.T, folder string, prefix string) Listing {
	t.Helper()
	listing, scanError := ScanFolder(folder, prefix, "")
	if scanError != nil {
		t.Fatal(scanError)
	}
	return listing
}

// TODO: Validate
// intPointer returns a pointer to the number.
func intPointer(number int) *int {
	return &number
}

// TODO: Validate
// assertFileEntries fails the test when the entries differ from the expected ones.
func assertFileEntries(t *testing.T, fileEntries []FileEntry, expectedFileEntries []FileEntry) {
	t.Helper()
	if !reflect.DeepEqual(fileEntries, expectedFileEntries) {
		fileEntriesJSON, _ := json.MarshalIndent(fileEntries, "", "  ")
		expectedJSON, _ := json.MarshalIndent(expectedFileEntries, "", "  ")
		t.Errorf("file entries =\n%s\nwant\n%s", fileEntriesJSON, expectedJSON)
	}
}

// TODO: Validate
func TestListsATVLibraryAsJSONEntries(t *testing.T) {
	tvShowsFolder := filepath.Join(t.TempDir(), "TV Shows")
	createFiles(t, tvShowsFolder, []string{
		"Show (2010)/Season 01/Show (2010) - s01e10.mkv",
		"Show (2010)/Season 01/Show (2010) - s01e02.mkv",
		"Show (2010)/Season 01/Show (2010) - s01e03-e05.mkv",
		"Show (2010)/Specials/Show (2010) - s00e01.mkv",
		"Other Show {tmdb-99}/Season 2/Other.Show.S02E01.1080p.WEB-DL.mkv",
	})

	listing := scanFolder(t, tvShowsFolder, "/mnt/media/TV Shows/")

	assertFileEntries(t, listing.FileEntries, []FileEntry{
		{
			Path: "/mnt/media/TV Shows/Other Show {tmdb-99}/Season 2/Other.Show.S02E01.1080p.WEB-DL.mkv", Type: "episode",
			Title:  "Other Show",
			TMDBID: intPointer(99), Season: intPointer(2), Episodes: []int{1},
		},
		{
			Path: "/mnt/media/TV Shows/Show (2010)/Season 01/Show (2010) - s01e02.mkv", Type: "episode",
			Title: "Show", Year: 2010, Season: intPointer(1), Episodes: []int{2},
		},
		{
			Path: "/mnt/media/TV Shows/Show (2010)/Season 01/Show (2010) - s01e03-e05.mkv", Type: "episode",
			Title: "Show", Year: 2010, Season: intPointer(1), Episodes: []int{3, 4, 5},
		},
		{
			Path: "/mnt/media/TV Shows/Show (2010)/Season 01/Show (2010) - s01e10.mkv", Type: "episode",
			Title: "Show", Year: 2010, Season: intPointer(1), Episodes: []int{10},
		},
		{
			Path: "/mnt/media/TV Shows/Show (2010)/Specials/Show (2010) - s00e01.mkv", Type: "episode",
			Title: "Show", Year: 2010, Season: intPointer(0), Episodes: []int{1},
		},
	})
	if len(listing.SkippedFiles) != 0 {
		t.Errorf("skipped files = %+v, want none", listing.SkippedFiles)
	}
}

// TODO: Validate
func TestListsADateBasedEpisodeWithItsAirDate(t *testing.T) {
	tvShowsFolder := filepath.Join(t.TempDir(), "TV Shows")
	createFiles(t, tvShowsFolder, []string{"Show Title/Season 2011/Show Title - 2011-11-15.mkv"})

	listing := scanFolder(t, tvShowsFolder, "")

	assertFileEntries(t, listing.FileEntries, []FileEntry{
		{
			Path: "Show Title/Season 2011/Show Title - 2011-11-15.mkv", Type: "episode",
			Title:   "Show Title",
			AirDate: "2011-11-15",
		},
	})
}

// TODO: Validate
func TestListsAMovieLibraryAsJSONEntries(t *testing.T) {
	moviesFolder := filepath.Join(t.TempDir(), "Movies")
	createFiles(t, moviesFolder, []string{
		"Movie Title (2009)/Movie Title (2009).mkv",
		"Second Movie Title (2005).mp4",
		"Third Movie Title (1982) {edition-Final Cut}/Third Movie Title (1982) {edition-Final Cut}.mkv",
		"Disc Movie Title (1979)/title_t00.mkv",
		"Tagged Movie Title {imdb-tt1234567}.mp4",
	})

	listing := scanFolder(t, moviesFolder, "")

	assertFileEntries(t, listing.FileEntries, []FileEntry{
		{Path: "Disc Movie Title (1979)/title_t00.mkv", Type: "movie", Title: "Disc Movie Title", Year: 1979},
		{Path: "Movie Title (2009)/Movie Title (2009).mkv", Type: "movie", Title: "Movie Title", Year: 2009},
		{Path: "Second Movie Title (2005).mp4", Type: "movie", Title: "Second Movie Title", Year: 2005},
		{Path: "Tagged Movie Title {imdb-tt1234567}.mp4", Type: "movie", Title: "Tagged Movie Title", IMDbID: "tt1234567"},
		{
			Path: "Third Movie Title (1982) {edition-Final Cut}/Third Movie Title (1982) {edition-Final Cut}.mkv", Type: "movie",
			Title: "Third Movie Title", Year: 1982,
		},
	})
}

// TODO: Validate
func TestLeavesOutFilesThatCannotBeImportedWithWhy(t *testing.T) {
	libraryFolder := filepath.Join(t.TempDir(), "Movies")
	createFiles(t, libraryFolder, []string{
		"Movie Title (2009)/Movie Title (2009).mkv",
		"Movie Title (2009)/Movie Title (2009).en.srt",
		"Movie Title (2009)/Trailers/Teaser.mp4",
		"Movie Title (2009)/Teaser-trailer.mp4",
	})

	listing := scanFolder(t, libraryFolder, "")

	assertFileEntries(t, listing.FileEntries, []FileEntry{
		{Path: "Movie Title (2009)/Movie Title (2009).mkv", Type: "movie", Title: "Movie Title", Year: 2009},
	})
	expectedSkippedFiles := []SkippedFile{
		{Path: "Movie Title (2009)/Movie Title (2009).en.srt", Reason: "not a video file"},
		{Path: "Movie Title (2009)/Teaser-trailer.mp4", Reason: "an extra, such as a trailer"},
		{Path: "Movie Title (2009)/Trailers/Teaser.mp4", Reason: "an extra, such as a trailer"},
	}
	if !reflect.DeepEqual(listing.SkippedFiles, expectedSkippedFiles) {
		t.Errorf("skipped files = %+v, want %+v", listing.SkippedFiles, expectedSkippedFiles)
	}
}

// TODO: Validate
func TestLeavesOutFilesOutsideATVShowsOrMoviesFolder(t *testing.T) {
	downloadsFolder := filepath.Join(t.TempDir(), "Downloads")
	createFiles(t, downloadsFolder, []string{"Movie Title (2009)/Movie Title (2009).mkv", "Show - s01e01.mkv"})

	listing := scanFolder(t, downloadsFolder, "")

	assertFileEntries(t, listing.FileEntries, []FileEntry{})
	noLibraryFolderReason := "not inside a TV Shows or Movies folder, so the media type is not known"
	expectedSkippedFiles := []SkippedFile{
		{Path: "Movie Title (2009)/Movie Title (2009).mkv", Reason: noLibraryFolderReason},
		{Path: "Show - s01e01.mkv", Reason: noLibraryFolderReason},
	}
	if !reflect.DeepEqual(listing.SkippedFiles, expectedSkippedFiles) {
		t.Errorf("skipped files = %+v, want %+v", listing.SkippedFiles, expectedSkippedFiles)
	}
}

// TODO: Validate
// TestListsAnEpisodeWithoutNumberingWithItsSeason checks that an episode whose file
// name has no numbering or air date is still written, so Stream Channeler can link it
// to its show.
func TestListsAnEpisodeWithoutNumberingWithItsSeason(t *testing.T) {
	tvShowsFolder := filepath.Join(t.TempDir(), "TV Shows")
	createFiles(t, tvShowsFolder, []string{"Show/Season 01/01 - Episode Title.mkv", "Show/Episode Title.mkv"})

	listing := scanFolder(t, tvShowsFolder, "")

	assertFileEntries(t, listing.FileEntries, []FileEntry{
		{Path: "Show/Episode Title.mkv", Type: "episode", Title: "Show", Episodes: []int{}},
		{Path: "Show/Season 01/01 - Episode Title.mkv", Type: "episode", Title: "Show", Season: intPointer(1), Episodes: []int{}},
	})
}

// TODO: Validate
// createLink creates a link at linkPath that points to targetPath, and skips the test
// when links cannot be created, such as on Windows without Developer Mode.
func createLink(t *testing.T, targetPath string, linkPath string) {
	t.Helper()
	if makeError := os.MkdirAll(filepath.Dir(linkPath), 0o755); makeError != nil {
		t.Fatal(makeError)
	}
	if linkError := os.Symlink(targetPath, linkPath); linkError != nil {
		t.Skipf("links cannot be created here: %v", linkError)
	}
}

// TODO: Validate
// TestListsLinksByTheirOwnNames checks that a library of well-named links to badly
// named downloads is listed and read by the names of the links.
func TestListsLinksByTheirOwnNames(t *testing.T) {
	temporaryFolder := t.TempDir()
	downloadsFolder := filepath.Join(temporaryFolder, "downloads")
	createFiles(t, downloadsFolder, []string{
		"good.show.s01e01.1080p.web/good.show.s01e01.1080p.web.mkv",
		"movie.title.2009.1080p.bluray/movie.title.2009.1080p.bluray.mkv",
	})
	libraryFolder := filepath.Join(temporaryFolder, "library")
	createLink(
		t,
		filepath.Join(downloadsFolder, "good.show.s01e01.1080p.web", "good.show.s01e01.1080p.web.mkv"),
		filepath.Join(libraryFolder, "TV Shows", "Good Show (2010)", "Season 01", "Good Show (2010) - s01e01.mkv"),
	)
	createLink(
		t,
		filepath.Join(downloadsFolder, "movie.title.2009.1080p.bluray"),
		filepath.Join(libraryFolder, "Movies", "Movie Title (2009)"),
	)
	// A link back to the library is not followed again, so the scan ends.
	createLink(t, libraryFolder, filepath.Join(libraryFolder, "Movies", "Library Loop"))

	listing := scanFolder(t, libraryFolder, "")

	assertFileEntries(t, listing.FileEntries, []FileEntry{
		{Path: "Movies/Movie Title (2009)/movie.title.2009.1080p.bluray.mkv", Type: "movie", Title: "Movie Title", Year: 2009},
		{
			Path: "TV Shows/Good Show (2010)/Season 01/Good Show (2010) - s01e01.mkv",
			Type: "episode", Title: "Good Show", Year: 2010, Season: intPointer(1), Episodes: []int{1},
		},
	})
}

// TODO: Validate
// TestReadsTheLibraryFolderNameOfALinkThatIsScanned checks that scanning a link named
// TV Shows reads the link's name, not the name of the folder it points to.
func TestReadsTheLibraryFolderNameOfALinkThatIsScanned(t *testing.T) {
	temporaryFolder := t.TempDir()
	diskFolder := filepath.Join(temporaryFolder, "disk1", "tv")
	createFiles(t, diskFolder, []string{"Show (2010)/Season 01/Show (2010) - s01e02.mkv"})
	linkedLibraryFolder := filepath.Join(temporaryFolder, "home", "TV Shows")
	createLink(t, diskFolder, linkedLibraryFolder)

	listing := scanFolder(t, linkedLibraryFolder, "")

	assertFileEntries(t, listing.FileEntries, []FileEntry{
		{
			Path: "Show (2010)/Season 01/Show (2010) - s01e02.mkv",
			Type: "episode", Title: "Show", Year: 2010, Season: intPointer(1), Episodes: []int{2},
		},
	})
}

// TODO: Validate
func TestLeavesOutHiddenFiles(t *testing.T) {
	moviesFolder := filepath.Join(t.TempDir(), "Movies")
	createFiles(t, moviesFolder, []string{
		"Movie Title (2009).mkv",
		".Hidden (2009).mkv",
		".hidden folder/Other Movie Title (2009).mkv",
	})

	listing, scanError := ScanFolder(moviesFolder, "", "")
	if scanError != nil {
		t.Fatal(scanError)
	}

	assertFileEntries(t, listing.FileEntries, []FileEntry{
		{Path: "Movie Title (2009).mkv", Type: "movie", Title: "Movie Title", Year: 2009},
	})
	if len(listing.SkippedFiles) != 0 {
		t.Errorf("skipped files = %+v, want none", listing.SkippedFiles)
	}
}

// TODO: Validate
func TestReadsTheShowFolderWhenListingASeasonFolder(t *testing.T) {
	seasonFolder := filepath.Join(t.TempDir(), "TV Shows", "Show (2010)", "Season 03")
	createFiles(t, seasonFolder, []string{"Show (2010) - s03e04.mkv"})

	listing := scanFolder(t, seasonFolder, "/mnt/media/TV Shows/Show (2010)/Season 03/")

	assertFileEntries(t, listing.FileEntries, []FileEntry{
		{
			Path: "/mnt/media/TV Shows/Show (2010)/Season 03/Show (2010) - s03e04.mkv", Type: "episode",
			Title: "Show", Year: 2010, Season: intPointer(3), Episodes: []int{4},
		},
	})
}

// TODO: Validate
func TestReadsTheShowFolderWhenListingAShowFolder(t *testing.T) {
	showFolder := filepath.Join(t.TempDir(), "TV Shows", "Show (2010)")
	createFiles(t, showFolder, []string{"Season 01/Show (2010) - s01e01.mkv"})

	listing := scanFolder(t, showFolder, "")

	if listing.FileEntries[0].Title != "Show" || listing.FileEntries[0].Year != 2010 {
		t.Errorf("file entry = %+v, want Show (2010)", listing.FileEntries[0])
	}
}

// TODO: Validate
// TestDoesNotReadExtrasFoldersAboveTheLibraryFolder checks that a folder named like a
// Plex extras folder above the library does not make every file an extra.
func TestDoesNotReadExtrasFoldersAboveTheLibraryFolder(t *testing.T) {
	moviesFolder := filepath.Join(t.TempDir(), "Other", "media", "Movies")
	createFiles(t, moviesFolder, []string{"Movie Title (2009).mkv"})

	listing := scanFolder(t, moviesFolder, "")

	assertFileEntries(t, listing.FileEntries, []FileEntry{
		{Path: "Movie Title (2009).mkv", Type: "movie", Title: "Movie Title", Year: 2009},
	})
}

// TODO: Validate
func TestURLEncodesThePathsLikeABrowser(t *testing.T) {
	testCases := []struct {
		fileName                 string
		expectedEncodedFileName  string
		hasCharacterWindowsLacks bool
	}{
		{"Movie Title With Exclamation Mark! (2026).mkv", "Movie%20Title%20With%20Exclamation%20Mark!%20(2026).mkv", false},
		{"Movie Title With Curly Apostrophe\u2019s (2026).mkv", "Movie%20Title%20With%20Curly%20Apostrophe%E2%80%99s%20(2026).mkv", false},
		{"Movie Title With 100% (2020).mkv", "Movie%20Title%20With%20100%25%20(2020).mkv", false},
		{"Movie Title With Question Mark? (2020).mkv", "Movie%20Title%20With%20Question%20Mark%3F%20(2020).mkv", true},
		{"Movie Title With Hash #1 (2020).mkv", "Movie%20Title%20With%20Hash%20%231%20(2020).mkv", false},
		{"Movie Title With & Ampersand (2009).mkv", "Movie%20Title%20With%20%26%20Ampersand%20(2009).mkv", false},
		{"Movie Title With Apostrophe's (2010).mkv", "Movie%20Title%20With%20Apostrophe's%20(2010).mkv", false},
	}
	for _, testCase := range testCases {
		// Windows file names cannot have a question mark.
		if testCase.hasCharacterWindowsLacks && runtime.GOOS == "windows" {
			continue
		}
		moviesFolder := filepath.Join(t.TempDir(), "Movies")
		createFiles(t, moviesFolder, []string{"Movie Folder/" + testCase.fileName})

		listing := scanFolder(t, moviesFolder, "https://example.com/TV%20Shows/")

		expectedPath := "https://example.com/TV%20Shows/Movie%20Folder/" + testCase.expectedEncodedFileName
		if listing.FileEntries[0].Path != expectedPath {
			t.Errorf("path = %q, want %q", listing.FileEntries[0].Path, expectedPath)
		}
	}
}

// TODO: Validate
func TestURLEncodePathEncodesEveryCharacterABrowserEncodes(t *testing.T) {
	encodedPath := URLEncodePath("a/b c?d#e&f%g\"h<i>j[k]l{m}n|o^p`q;r=s+t,u:v@w$x\\y")
	expectedEncodedPath := "a/b%20c%3Fd%23e%26f%25g%22h%3Ci%3Ej%5Bk%5Dl%7Bm%7Dn%7Co%5Ep%60q%3Br%3Ds%2Bt%2Cu%3Av%40w%24x%5Cy"
	if encodedPath != expectedEncodedPath {
		t.Errorf("URLEncodePath = %q, want %q", encodedPath, expectedEncodedPath)
	}
	if unchangedPath := URLEncodePath("Az09_.-~!()'*/"); unchangedPath != "Az09_.-~!()'*/" {
		t.Errorf("URLEncodePath changed %q", unchangedPath)
	}
}

// TODO: Validate
func TestListsAnEmptyFolderAsNoEntries(t *testing.T) {
	listing := scanFolder(t, t.TempDir(), "")

	if len(listing.FileEntries) != 0 || len(listing.SkippedFiles) != 0 {
		t.Errorf("listing = %+v, want nothing", listing)
	}
}

// TODO: Validate
func TestFailsToScanAFolderThatDoesNotExist(t *testing.T) {
	if _, scanError := ScanFolder(filepath.Join(t.TempDir(), "missing"), "", ""); scanError == nil {
		t.Error("scanning a missing folder did not fail")
	}
}

// TODO: Validate
func TestSortsNumbersInPathsAsNumbers(t *testing.T) {
	folder := t.TempDir()
	createFiles(t, folder, []string{"Season 10/b.mkv", "Season 2/E10.mkv", "Season 2/E2.mkv", "Season 2/e1.mkv", "season 1/a.mkv"})

	relativeFilePaths, listError := ListRelativeFilePaths(folder)
	if listError != nil {
		t.Fatal(listError)
	}

	expectedRelativeFilePaths := []string{"season 1/a.mkv", "Season 2/e1.mkv", "Season 2/E2.mkv", "Season 2/E10.mkv", "Season 10/b.mkv"}
	if !reflect.DeepEqual(relativeFilePaths, expectedRelativeFilePaths) {
		t.Errorf("relative file paths = %v, want %v", relativeFilePaths, expectedRelativeFilePaths)
	}
}

// TODO: Validate
func TestNaturalLessComparesNumbersAsNumbers(t *testing.T) {
	testCases := []struct {
		firstPath    string
		secondPath   string
		expectedLess bool
	}{
		{"E2", "E10", true},
		{"E10", "E2", false},
		{"a", "A", false},
		{"A", "a", false},
		{"E01", "E1", false},
		{"E1", "E01", false},
		// Numbers that only differ in leading zeros leave the order to the next parts.
		{"s1e1", "s01e01-e", true},
		{"s01e01-e", "s1e1", false},
		{"a", "a1", true},
		{"99999999999999999999", "100000000000000000000", true},
		{"Show 2", "Show", false},
	}
	for _, testCase := range testCases {
		if isLess := NaturalLess(testCase.firstPath, testCase.secondPath); isLess != testCase.expectedLess {
			t.Errorf("NaturalLess(%q, %q) = %v, want %v", testCase.firstPath, testCase.secondPath, isLess, testCase.expectedLess)
		}
	}
}

// TODO: Validate
func TestWritesOnlyTheFieldsReadFromThePath(t *testing.T) {
	testCases := []struct {
		parsedFile        filenames.ParsedMediaFile
		expectedEntryJSON string
	}{
		{
			filenames.ParsedMediaFile{
				FileType: filenames.FileTypeMovie,
				Title:    filenames.TitleGuess{Name: "Movie Title", Year: 2009},
				TMDBID:   intPointer(12345),
				IMDbID:   "tt1234567",
			},
			`{"path":"a.mkv","type":"movie","title":"Movie Title","year":2009,"tmdb_id":12345,"imdb_id":"tt1234567"}`,
		},
		{
			filenames.ParsedMediaFile{FileType: filenames.FileTypeMovie, TMDBID: intPointer(12345)},
			`{"path":"a.mkv","type":"movie","tmdb_id":12345}`,
		},
		{
			filenames.ParsedMediaFile{
				FileType:       filenames.FileTypeEpisode,
				Title:          filenames.TitleGuess{Name: "Show"},
				SeasonNumber:   intPointer(0),
				EpisodeNumbers: []int{1, 2},
			},
			`{"path":"a.mkv","type":"episode","title":"Show","season":0,"episodes":[1,2]}`,
		},
		{
			filenames.ParsedMediaFile{
				FileType: filenames.FileTypeEpisode,
				Title:    filenames.TitleGuess{Name: "Show"},
				AirDate:  &filenames.Date{Year: 2011, Month: 11, Day: 15},
			},
			`{"path":"a.mkv","type":"episode","title":"Show","air_date":"2011-11-15"}`,
		},
	}
	for _, testCase := range testCases {
		fileEntry, skipReason := FileEntryOrSkipReason(testCase.parsedFile, "a.mkv")
		fileEntryJSON, _ := json.Marshal(fileEntry)
		if skipReason != "" || string(fileEntryJSON) != testCase.expectedEntryJSON {
			t.Errorf("entry = %s (skipped: %q), want %s", fileEntryJSON, skipReason, testCase.expectedEntryJSON)
		}
	}
}

// TODO: Validate
// TestLeavesOutAnEpisodeWithoutATitle checks that an episode directly in the TV Shows
// folder, with no show folder and no id tag, is left out.
func TestLeavesOutAnEpisodeWithoutATitle(t *testing.T) {
	_, skipReason := FileEntryOrSkipReason(filenames.ParseMediaFilePath("/TV Shows/Show - s01e01.mkv"), "Show - s01e01.mkv")

	if skipReason != "no show folder or title could be read from the path" {
		t.Errorf("skip reason = %q", skipReason)
	}
}

// TODO: Validate
func TestLeavesOutAPathTooLongToSave(t *testing.T) {
	parsedFile := filenames.ParsedMediaFile{FileType: filenames.FileTypeMovie, Title: filenames.TitleGuess{Name: "Movie Title", Year: 2009}}

	// The length is counted in characters, not bytes.
	_, longestPathSkipReason := FileEntryOrSkipReason(parsedFile, strings.Repeat("\u00e9", LongestCustomMediaFilePath))
	_, tooLongPathSkipReason := FileEntryOrSkipReason(parsedFile, strings.Repeat("a", LongestCustomMediaFilePath+1))

	if longestPathSkipReason != "" {
		t.Errorf("the longest path was left out: %q", longestPathSkipReason)
	}
	if tooLongPathSkipReason != "the path is longer than 1024 characters, which Stream Channeler does not save" {
		t.Errorf("skip reason = %q", tooLongPathSkipReason)
	}
}

// TODO: Validate
func TestWritesTheEntriesAsTheFilesOfAJSONObject(t *testing.T) {
	var jsonText strings.Builder
	fileEntries := []FileEntry{
		{Path: "https://example.com/Show Title, With Comma & <Tags> (2010)/Season 01/a.mkv", Type: "episode", Title: "Show Title, With Comma & <Tags>", Year: 2010, Season: intPointer(1), Episodes: []int{1, 2}},
		{Path: "/Movies/Movie Title With Curly Apostrophe\u2019s And \"Quotes\" (2026).mkv", Type: "movie", Title: "Movie Title With Curly Apostrophe\u2019s And \"Quotes\"", Year: 2026},
	}

	if writeError := WriteJSON(&jsonText, fileEntries); writeError != nil {
		t.Fatal(writeError)
	}

	var readJSON struct {
		Files []FileEntry `json:"files"`
	}
	if decodeError := json.Unmarshal([]byte(jsonText.String()), &readJSON); decodeError != nil {
		t.Fatal(decodeError)
	}
	assertFileEntries(t, readJSON.Files, fileEntries)
	// Characters are written as they are, so the file stays readable.
	for _, readableText := range []string{"Apostrophe\u2019s", "& <Tags>"} {
		if !strings.Contains(jsonText.String(), readableText) {
			t.Errorf("the JSON does not have %q as it is:\n%s", readableText, jsonText.String())
		}
	}
}

// TODO: Validate
func TestWritesAnEmptyFileListWhenThereAreNoEntries(t *testing.T) {
	var jsonText strings.Builder

	if writeError := WriteJSON(&jsonText, []FileEntry{}); writeError != nil {
		t.Fatal(writeError)
	}

	if jsonText.String() != "{\n  \"files\": []\n}\n" {
		t.Errorf("JSON = %q", jsonText.String())
	}
}

// TODO: Validate
func TestPutsARelativeOutputFileInTheFolder(t *testing.T) {
	folder := t.TempDir()
	absoluteOutputFile := filepath.Join(t.TempDir(), "elsewhere.json")
	homeFolder, _ := os.UserHomeDir()

	testCases := []struct {
		outputFile             string
		expectedOutputFilePath string
	}{
		{"", filepath.Join(folder, DefaultOutputFileName)},
		{"list.json", filepath.Join(folder, "list.json")},
		{absoluteOutputFile, absoluteOutputFile},
		{"~/list.json", filepath.Join(homeFolder, "list.json")},
	}
	for _, testCase := range testCases {
		if outputFilePath := OutputFileIn(folder, testCase.outputFile); outputFilePath != testCase.expectedOutputFilePath {
			t.Errorf("OutputFileIn(%q) = %q, want %q", testCase.outputFile, outputFilePath, testCase.expectedOutputFilePath)
		}
	}
}

// TODO: Validate
// TestReplacesTheStartOfEachPathWithThePrefix checks that the prefix takes the place of
// the start of each file's absolute path, written with either kind of slash, and that
// the rest of the path is URL encoded after a web address prefix.
func TestReplacesTheStartOfEachPathWithThePrefix(t *testing.T) {
	mediaFolder := filepath.Join(t.TempDir(), "media")
	moviesFolder := filepath.Join(mediaFolder, "Movies")
	createFiles(t, moviesFolder, []string{"Movie Title (2009)/Movie Title (2009).mkv"})

	testCases := []struct {
		prefix            string
		replacedPathStart string
		expectedPath      string
	}{
		{
			"https://example.com/files/",
			filepath.ToSlash(mediaFolder) + "/",
			"https://example.com/files/Movies/Movie%20Title%20(2009)/Movie%20Title%20(2009).mkv",
		},
		{
			"/srv/",
			mediaFolder + string(filepath.Separator),
			"/srv/Movies/Movie Title (2009)/Movie Title (2009).mkv",
		},
		// The whole folder path can be replaced, which gives the same paths as no
		// replaced text.
		{
			"/srv/",
			filepath.ToSlash(moviesFolder) + "/",
			"/srv/Movie Title (2009)/Movie Title (2009).mkv",
		},
	}
	for _, testCase := range testCases {
		listing, scanError := ScanFolder(moviesFolder, testCase.prefix, testCase.replacedPathStart)
		if scanError != nil {
			t.Fatal(scanError)
		}

		if listing.FileEntries[0].Path != testCase.expectedPath {
			t.Errorf("%q: path = %q, want %q", testCase.replacedPathStart, listing.FileEntries[0].Path, testCase.expectedPath)
		}
	}
}

// TODO: Validate
func TestFailsWhenTheFolderDoesNotStartWithTheReplacedText(t *testing.T) {
	moviesFolder := filepath.Join(t.TempDir(), "Movies")
	createFiles(t, moviesFolder, []string{"Movie Title (2009).mkv"})

	_, scanError := ScanFolder(moviesFolder, "https://example.com/", "/somewhere/else/")

	if !errors.Is(scanError, ErrFolderOutsideReplacedPathStart) {
		t.Errorf("error = %v, want %v", scanError, ErrFolderOutsideReplacedPathStart)
	}
}

// TODO: Validate
func TestScanFolderToFileWritesTheJSON(t *testing.T) {
	moviesFolder := filepath.Join(t.TempDir(), "Movies")
	createFiles(t, moviesFolder, []string{"Movie Title (2009).mkv"})
	outputFile := filepath.Join(moviesFolder, DefaultOutputFileName)

	if _, scanError := ScanFolderToFile(moviesFolder, "", "", outputFile); scanError != nil {
		t.Fatal(scanError)
	}

	writtenJSON, _ := os.ReadFile(outputFile)
	if !strings.Contains(string(writtenJSON), `"title": "Movie Title"`) {
		t.Errorf("written JSON = %s", writtenJSON)
	}
}
