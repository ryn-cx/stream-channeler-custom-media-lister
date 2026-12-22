// TODO: Validate
package importer

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"
)

// TODO: Validate
// assertListedPaths fails the test when the listed paths differ from the expected ones.
func assertListedPaths(t *testing.T, listedPaths []string, expectedListedPaths []string) {
	t.Helper()
	if !reflect.DeepEqual(listedPaths, expectedListedPaths) {
		t.Errorf("listed paths =\n%s\nwant\n%s", strings.Join(listedPaths, "\n"), strings.Join(expectedListedPaths, "\n"))
	}
}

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

	assertListedPaths(t, listing.ListedPaths, []string{
		"Movies/Movie Title (2009)/movie.title.2009.1080p.bluray.mkv",
		"TV Shows/Good Show (2010)/Season 01/Good Show (2010) - s01e01.mkv",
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

	assertListedPaths(t, listing.ListedPaths, []string{"Show (2010)/Season 01/Show (2010) - s01e02.mkv"})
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

	assertListedPaths(t, listing.ListedPaths, []string{"Movie Title (2009).mkv"})
	if len(listing.SkippedFiles) != 0 {
		t.Errorf("skipped files = %+v, want none", listing.SkippedFiles)
	}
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
		assertListedPaths(t, listing.ListedPaths, []string{expectedPath})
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

	if len(listing.ListedPaths) != 0 || len(listing.SkippedFiles) != 0 {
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
func TestPutsARelativeOutputFileInTheFolder(t *testing.T) {
	folder := t.TempDir()
	absoluteOutputFile := filepath.Join(t.TempDir(), "elsewhere.txt")
	homeFolder, _ := os.UserHomeDir()

	testCases := []struct {
		outputFile             string
		expectedOutputFilePath string
	}{
		{"", filepath.Join(folder, DefaultOutputFileName)},
		{"list.txt", filepath.Join(folder, "list.txt")},
		{absoluteOutputFile, absoluteOutputFile},
		{"~/list.txt", filepath.Join(homeFolder, "list.txt")},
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

		assertListedPaths(t, listing.ListedPaths, []string{testCase.expectedPath})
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
// TestListsEachVideoFileWithThePrefixInFront checks that the prefix is added in front
// of each video file's path relative to the folder, in natural order.
func TestListsEachVideoFileWithThePrefixInFront(t *testing.T) {
	tvShowsFolder := filepath.Join(t.TempDir(), "TV Shows")
	createFiles(t, tvShowsFolder, []string{
		"Show (2010)/Season 01/Show (2010) - s01e10.mkv",
		"Show (2010)/Season 01/Show (2010) - s01e02.MKV",
		"[Doki] Yama no Susume - 13 (848x480 h264 BD AAC) [854B9C8F].mp4",
		"Cracking.Job.Gromit.2026.1080p.HDTV.H264-DARKFLiX.ts",
	})

	listing := scanFolder(t, tvShowsFolder, "/mnt/media/TV Shows/")

	assertListedPaths(t, listing.ListedPaths, []string{
		"/mnt/media/TV Shows/[Doki] Yama no Susume - 13 (848x480 h264 BD AAC) [854B9C8F].mp4",
		"/mnt/media/TV Shows/Cracking.Job.Gromit.2026.1080p.HDTV.H264-DARKFLiX.ts",
		"/mnt/media/TV Shows/Show (2010)/Season 01/Show (2010) - s01e02.MKV",
		"/mnt/media/TV Shows/Show (2010)/Season 01/Show (2010) - s01e10.mkv",
	})
	if len(listing.SkippedFiles) != 0 {
		t.Errorf("skipped files = %+v, want none", listing.SkippedFiles)
	}
}

// TODO: Validate
func TestLeavesOutFilesThatAreNotVideosWithWhy(t *testing.T) {
	moviesFolder := filepath.Join(t.TempDir(), "Movies")
	createFiles(t, moviesFolder, []string{
		"Movie Title (2009)/Movie Title (2009).mkv",
		"Movie Title (2009)/Movie Title (2009).en.srt",
		"Movie Title (2009)/poster.jpg",
		"Movie Title (2009)/no extension",
	})

	listing := scanFolder(t, moviesFolder, "")

	assertListedPaths(t, listing.ListedPaths, []string{"Movie Title (2009)/Movie Title (2009).mkv"})
	expectedSkippedFiles := []SkippedFile{
		{Path: "Movie Title (2009)/Movie Title (2009).en.srt", Reason: "not a video file"},
		{Path: "Movie Title (2009)/no extension", Reason: "not a video file"},
		{Path: "Movie Title (2009)/poster.jpg", Reason: "not a video file"},
	}
	if !reflect.DeepEqual(listing.SkippedFiles, expectedSkippedFiles) {
		t.Errorf("skipped files = %+v, want %+v", listing.SkippedFiles, expectedSkippedFiles)
	}
}

// TODO: Validate
func TestSkipReasonLeavesOutPathsThatCannotBeImported(t *testing.T) {
	testCases := []struct {
		listedPath         string
		expectedSkipReason string
	}{
		{"/Movies/Movie Title (2009).mkv", ""},
		// The length is counted in characters, not bytes.
		{strings.Repeat("\u00e9", LongestCustomMediaFilePath-4) + ".mkv", ""},
		{strings.Repeat("a", LongestCustomMediaFilePath-3) + ".mkv", "the path is longer than 1024 characters, which Stream Channeler does not save"},
		{"/Movies/First Line\nSecond Line.mkv", "the path contains a line break"},
		{"/Movies/First Line\rSecond Line.mkv", "the path contains a line break"},
	}
	for _, testCase := range testCases {
		if skipReason := SkipReason("a.mkv", testCase.listedPath); skipReason != testCase.expectedSkipReason {
			t.Errorf("SkipReason(%q) = %q, want %q", testCase.listedPath, skipReason, testCase.expectedSkipReason)
		}
	}
}

// TODO: Validate
func TestWritesOnePathOnEachLine(t *testing.T) {
	var listText strings.Builder

	writeError := WriteList(&listText, []string{
		"https://example.com/Show%20Title/a.mkv",
		"/Movies/Movie Title With Curly Apostrophe\u2019s And \"Quotes\" (2026).mkv",
	})
	if writeError != nil {
		t.Fatal(writeError)
	}

	expectedListText := "https://example.com/Show%20Title/a.mkv\n" +
		"/Movies/Movie Title With Curly Apostrophe\u2019s And \"Quotes\" (2026).mkv\n"
	if listText.String() != expectedListText {
		t.Errorf("list = %q, want %q", listText.String(), expectedListText)
	}
}

// TODO: Validate
func TestWritesAnEmptyListWhenThereAreNoPaths(t *testing.T) {
	var listText strings.Builder

	if writeError := WriteList(&listText, []string{}); writeError != nil {
		t.Fatal(writeError)
	}

	if listText.String() != "" {
		t.Errorf("list = %q, want an empty list", listText.String())
	}
}

// TODO: Validate
func TestScanFolderToFileWritesTheList(t *testing.T) {
	moviesFolder := filepath.Join(t.TempDir(), "Movies")
	createFiles(t, moviesFolder, []string{"Movie Title (2009).mkv", "Other Movie Title (2010).mp4"})
	outputFile := filepath.Join(moviesFolder, DefaultOutputFileName)

	if _, scanError := ScanFolderToFile(moviesFolder, "/srv/", "", outputFile); scanError != nil {
		t.Fatal(scanError)
	}

	writtenList, _ := os.ReadFile(outputFile)
	if string(writtenList) != "/srv/Movie Title (2009).mkv\n/srv/Other Movie Title (2010).mp4\n" {
		t.Errorf("written list = %q", writtenList)
	}
}
