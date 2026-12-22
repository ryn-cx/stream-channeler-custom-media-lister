// TODO: Validate
package filenames

import (
	"fmt"
	"reflect"
	"sort"
	"testing"
)

// TODO: Validate
// assertTitle fails the test when the parsed title differs from the expected one.
func assertTitle(t *testing.T, parsedFile ParsedMediaFile, expectedTitle TitleGuess) {
	t.Helper()
	if parsedFile.Title != expectedTitle {
		t.Errorf("%q: title = %+v, want %+v", parsedFile.Path, parsedFile.Title, expectedTitle)
	}
}

// TODO: Validate
// assertFileType fails the test when the parsed file type differs from the expected
// one.
func assertFileType(t *testing.T, parsedFile ParsedMediaFile, expectedFileType FileType) {
	t.Helper()
	if parsedFile.FileType != expectedFileType {
		t.Errorf("%q: file type = %q, want %q", parsedFile.Path, parsedFile.FileType, expectedFileType)
	}
}

// TODO: Validate
// assertEpisodeNumbers fails the test when the parsed episode numbers differ from the
// expected ones.
func assertEpisodeNumbers(t *testing.T, parsedFile ParsedMediaFile, expectedEpisodeNumbers []int) {
	t.Helper()
	if !reflect.DeepEqual(parsedFile.EpisodeNumbers, expectedEpisodeNumbers) {
		t.Errorf("%q: episode numbers = %v, want %v", parsedFile.Path, parsedFile.EpisodeNumbers, expectedEpisodeNumbers)
	}
}

// TODO: Validate
// assertSeasonNumber fails the test when the parsed season number differs from the
// expected one. An expected season number of -1 means no season.
func assertSeasonNumber(t *testing.T, parsedFile ParsedMediaFile, expectedSeasonNumber int) {
	t.Helper()
	parsedSeasonNumber := -1
	if parsedFile.SeasonNumber != nil {
		parsedSeasonNumber = *parsedFile.SeasonNumber
	}
	if parsedSeasonNumber != expectedSeasonNumber {
		t.Errorf("%q: season number = %d, want %d", parsedFile.Path, parsedSeasonNumber, expectedSeasonNumber)
	}
}

// TODO: Validate
func TestReadsTheShowSeasonAndEpisode(t *testing.T) {
	testCases := []struct {
		path                   string
		expectedTitleGuess     TitleGuess
		expectedSeasonNumber   int
		expectedEpisodeNumbers []int
	}{
		{"/TV Shows/Show Title (2005)/Season 02/Show Title (2005) - s02e17.avi", TitleGuess{"Show Title", 2005}, 2, []int{17}},
		// The episode title after the numbering is not read.
		{"/TV Shows/Show Title (2005)/Season 01/Show Title (2005) - s01e01 - Episode Title.mkv", TitleGuess{"Show Title", 2005}, 1, []int{1}},
		// The year of a show is optional.
		{"/TV Shows/Show Title/Season 2/Show Title - s02e17.mkv", TitleGuess{"Show Title", 0}, 2, []int{17}},
		// The numbering is read whatever its case.
		{"/TV Shows/Show/Season 1/Show - S01E02.mkv", TitleGuess{"Show", 0}, 1, []int{2}},
		// Seasons and episodes past 99.
		{"/TV Shows/Show/Season 100/Show - s100e1000.mkv", TitleGuess{"Show", 0}, 100, []int{1000}},
		// A file name with only the numbering.
		{"/TV Shows/Show Title (2005)/Season 01/S01E01 - Episode Title.mkv", TitleGuess{"Show Title", 2005}, 1, []int{1}},
	}
	for _, testCase := range testCases {
		parsedFile := ParseMediaFilePath(testCase.path)

		assertFileType(t, parsedFile, FileTypeEpisode)
		assertTitle(t, parsedFile, testCase.expectedTitleGuess)
		assertSeasonNumber(t, parsedFile, testCase.expectedSeasonNumber)
		assertEpisodeNumbers(t, parsedFile, testCase.expectedEpisodeNumbers)
		if parsedFile.AirDate != nil {
			t.Errorf("%q: air date = %v, want none", testCase.path, parsedFile.AirDate)
		}
	}
}

// TODO: Validate
// TestReadsAReleaseNameInsidePlexFolders checks that a file keeps its release name
// when its folders follow Plex's naming, because the show is read from the show
// folder.
func TestReadsAReleaseNameInsidePlexFolders(t *testing.T) {
	paths := []string{
		// A release name with the tags a seedbox download has.
		"/downloads/rtorrent/TV Shows/" +
			"Show Title! (2026)/Season 1/" +
			"Show.Title.S01E11.1080p.UNCENSORED.WEB-DL." +
			"JPN.AAC2.0.H.264.MSubs-Group.mkv",
	}
	for _, path := range paths {
		parsedFile := ParseMediaFilePath(path)

		assertFileType(t, parsedFile, FileTypeEpisode)
		assertTitle(t, parsedFile, TitleGuess{"Show Title!", 2026})
		assertSeasonNumber(t, parsedFile, 1)
		assertEpisodeNumbers(t, parsedFile, []int{11})
	}
}

// TODO: Validate
func TestReadsARepackReleaseName(t *testing.T) {
	parsedFile := ParseMediaFilePath("/TV Shows/Show (2026)/Season 1/Show.S01E01.REPACK.1080p.WEB-DL.mkv")

	assertSeasonNumber(t, parsedFile, 1)
	assertEpisodeNumbers(t, parsedFile, []int{1})
}

// TODO: Validate
func TestReadsTheShowFolderAboveEverySeasonFolderName(t *testing.T) {
	testCases := []struct {
		seasonFolderName     string
		expectedSeasonNumber int
	}{
		{"Season 1", 1}, {"Season 01", 1}, {"Season 001", 1}, {"season 3", 3},
		{"SEASON 4", 4}, {"Season 00", 0}, {"Specials", 0}, {"specials", 0},
	}
	for _, testCase := range testCases {
		parsedFile := ParseMediaFilePath(fmt.Sprintf(
			"/TV Shows/Show (2010)/%s/Show (2010) - s%02de01.mkv",
			testCase.seasonFolderName,
			testCase.expectedSeasonNumber,
		))

		assertFileType(t, parsedFile, FileTypeEpisode)
		assertTitle(t, parsedFile, TitleGuess{"Show", 2010})
		assertSeasonNumber(t, parsedFile, testCase.expectedSeasonNumber)
	}
}

// TODO: Validate
func TestReadsTheSeasonFromTheSeasonFolderOverTheFileName(t *testing.T) {
	parsedFile := ParseMediaFilePath("/TV Shows/Show (2010)/Season 01/Show (2010) - s02e03.mkv")

	assertSeasonNumber(t, parsedFile, 1)
	assertEpisodeNumbers(t, parsedFile, []int{3})
}

// TODO: Validate
func TestReadsTheEpisodeFolderAsTheShowWithoutASeasonFolder(t *testing.T) {
	parsedFile := ParseMediaFilePath("/TV Shows/Show Name/Show Name - s01e04.mkv")

	assertFileType(t, parsedFile, FileTypeEpisode)
	assertTitle(t, parsedFile, TitleGuess{"Show Name", 0})
	assertSeasonNumber(t, parsedFile, 1)
	assertEpisodeNumbers(t, parsedFile, []int{4})
}

// TODO: Validate
func TestHasNoTitleWithoutAShowFolder(t *testing.T) {
	for _, path := range []string{"/TV Shows/Show - s01e01.mkv", `D:\TV Shows\Show - s01e01.mkv`} {
		parsedFile := ParseMediaFilePath(path)

		assertFileType(t, parsedFile, FileTypeEpisode)
		assertTitle(t, parsedFile, TitleGuess{})
		assertEpisodeNumbers(t, parsedFile, []int{1})
	}
}

// TODO: Validate
// TestDoesNotReadTheFileNameAsTheShow checks that only the show folder names the
// show, as Plex does.
func TestDoesNotReadTheFileNameAsTheShow(t *testing.T) {
	parsedFile := ParseMediaFilePath("/TV Shows/Show Name (2010)/Season 01/Another Name - s01e01.mkv")

	assertTitle(t, parsedFile, TitleGuess{"Show Name", 2010})
}

// TODO: Validate
func TestReadsFilesWithSeveralEpisodes(t *testing.T) {
	episodeNumbersUpToTheLargestRange := []int{}
	for episodeNumber := 1; episodeNumber <= 1+LargestEpisodeRange; episodeNumber++ {
		episodeNumbersUpToTheLargestRange = append(episodeNumbersUpToTheLargestRange, episodeNumber)
	}
	testCases := []struct {
		episodeNumbering       string
		expectedEpisodeNumbers []int
	}{
		{"s01e01-e03", []int{1, 2, 3}},
		{"S01E01-E02", []int{1, 2}},
		{"s02e18-e19", []int{18, 19}},
		{fmt.Sprintf("s01e01-e%02d", 1+LargestEpisodeRange), episodeNumbersUpToTheLargestRange},
		// A range longer than the largest range, or one that runs backwards, is not
		// read as a range.
		{fmt.Sprintf("s01e01-e%02d", 2+LargestEpisodeRange), []int{1}},
		{"s01e05-e03", []int{5}},
		{"s01e05-e05", []int{5}},
		// A range with more digits than an episode number has is not read as a range.
		{"s01e05-e12345", []int{5}},
	}
	for _, testCase := range testCases {
		parsedFile := ParseMediaFilePath("/TV Shows/Show (2010)/Season 01/Show (2010) - " + testCase.episodeNumbering + ".mkv")

		assertFileType(t, parsedFile, FileTypeEpisode)
		assertEpisodeNumbers(t, parsedFile, testCase.expectedEpisodeNumbers)
	}
}

// TODO: Validate
func TestReadsDateBasedEpisodes(t *testing.T) {
	fileNames := []string{
		"Show Title - 2011-11-15.mkv",
		"Show Title - 2011.11.15.mkv",
		"Show Title - 2011 11 15.mkv",
		"Show Title - 15-11-2011.mkv",
		"Show Title - 15.11.2011.mkv",
		"Show Title - 2011-11-15 - Guest Name.mkv",
		"Show.Title.2011.11.15.720p.WEB.mkv",
		// A date that is not real is passed over for the next one.
		"Show Title - 2011-13-45 2011-11-15.mkv",
	}
	for _, fileName := range fileNames {
		parsedFile := ParseMediaFilePath("/TV Shows/Show Title/Season 2011/" + fileName)

		assertFileType(t, parsedFile, FileTypeEpisode)
		if parsedFile.AirDate == nil || *parsedFile.AirDate != (Date{2011, 11, 15}) {
			t.Errorf("%q: air date = %v, want 2011-11-15", fileName, parsedFile.AirDate)
		}
		assertTitle(t, parsedFile, TitleGuess{"Show Title", 0})
		assertSeasonNumber(t, parsedFile, -1)
		assertEpisodeNumbers(t, parsedFile, []int{})
	}
}

// TODO: Validate
func TestReadsTheEpisodeNumberingOverADate(t *testing.T) {
	parsedFile := ParseMediaFilePath("/TV Shows/Show/Season 01/Show - s01e02 - 2011-11-15.mkv")

	assertEpisodeNumbers(t, parsedFile, []int{2})
	if parsedFile.AirDate != nil {
		t.Errorf("air date = %v, want none", parsedFile.AirDate)
	}
}

// TODO: Validate
func TestDoesNotReadDatesThatAreNotAirDates(t *testing.T) {
	fileNames := []string{
		// Not a real date.
		"Show - 2011-13-45.mkv",
		"Show - 2011-02-30.mkv",
		// Outside the years a date-based episode can have.
		"Show - 1850-01-01.mkv",
		// Underscores and slashes are not date separators.
		"Show - 2011_11_15.mkv",
		// A date with more digits around it.
		"Show - 12011-11-15.mkv",
		"Show - 2011-11-155.mkv",
	}
	for _, fileName := range fileNames {
		parsedFile := ParseMediaFilePath("/TV Shows/Show/Season 2011/" + fileName)

		assertFileType(t, parsedFile, FileTypeEpisode)
		assertEpisodeNumbers(t, parsedFile, []int{})
		if parsedFile.AirDate != nil {
			t.Errorf("%q: air date = %v, want none", fileName, parsedFile.AirDate)
		}
	}
}

// TODO: Validate
func TestReadsALeapDay(t *testing.T) {
	parsedFile := ParseMediaFilePath("/TV Shows/Show/Season 2012/Show - 2012-02-29.mkv")

	if parsedFile.AirDate == nil || parsedFile.AirDate.String() != "2012-02-29" {
		t.Errorf("air date = %v, want 2012-02-29", parsedFile.AirDate)
	}
}

// TODO: Validate
func TestDoesNotReadNumberingOutsideThePlexNamingGuide(t *testing.T) {
	fileNames := []string{
		// Absolute numbering that anime releases use.
		"[Group] Show Title - 03 (1080p) [ABCD1234].mkv",
		// A number at the start of a file in a season folder.
		"01 - Episode Title.mkv",
		// Season and episode with an x.
		"Show Name 1x04.mkv",
		// An episode without a season.
		"Show Name - E02.mkv",
		"Show Name - Episode 2.mkv",
		// The numbering written out.
		"Show Name Season 1 Episode 2.mkv",
		// The numbering run into the name.
		"ShowS01E01.mkv",
		// A resolution is not a season and episode.
		"Show Name 1920x1080.mkv",
		// An episode number with more digits than Plex reads.
		"Show Name - s01e12345.mkv",
	}
	for _, fileName := range fileNames {
		parsedFile := ParseMediaFilePath("/TV Shows/Show Name/Season 3/" + fileName)

		assertFileType(t, parsedFile, FileTypeEpisode)
		// The season still comes from the season folder.
		assertSeasonNumber(t, parsedFile, 3)
		assertEpisodeNumbers(t, parsedFile, []int{})
	}
}

// TODO: Validate
// TestReadsTheSeasonFromTheFileNameWhenTheSeasonFolderHasNoPlexNumber checks that a
// season folder Plex does not read a number from leaves the season to the file name.
func TestReadsTheSeasonFromTheFileNameWhenTheSeasonFolderHasNoPlexNumber(t *testing.T) {
	seasonFolderNames := []string{"Series 4", "Staffel 4", "Saison 4", "Temporada 4", "S04", "Season4", "Season Four"}
	for _, seasonFolderName := range seasonFolderNames {
		parsedFile := ParseMediaFilePath("/TV Shows/Show/" + seasonFolderName + "/Show - s01e01.mkv")

		assertTitle(t, parsedFile, TitleGuess{"Show", 0})
		assertSeasonNumber(t, parsedFile, 1)
	}
}

// TODO: Validate
func TestReadsTheTitleAndYearOfAMovie(t *testing.T) {
	testCases := []struct {
		path          string
		expectedTitle TitleGuess
	}{
		// A movie in its own folder.
		{"/Movies/Movie Title (2009)/Movie Title (2009).mkv", TitleGuess{"Movie Title", 2009}},
		// A stand-alone movie file in the library folder.
		{"/Movies/Movie Title (2009).mkv", TitleGuess{"Movie Title", 2009}},
		// A number in the title is kept, because only a year in parentheses is read.
		{"/Movies/Movie Title With Number 2049 (2017)/Movie Title With Number 2049 (2017).mkv", TitleGuess{"Movie Title With Number 2049", 2017}},
		// A year in parentheses that is part of the title. The last year is the
		// release year.
		{"/Movies/Movie Title With Year (1984) (2026).mkv", TitleGuess{"Movie Title With Year (1984)", 2026}},
		// Punctuation in the title is kept.
		{"/Movies/Movie Title - With Hyphen (1996)/Movie Title - With Hyphen (1996).mkv", TitleGuess{"Movie Title - With Hyphen", 1996}},
		{"/Movies/Movie Title With Period. Subtitle (1964)/Movie Title With Period. Subtitle (1964).mkv", TitleGuess{"Movie Title With Period. Subtitle", 1964}},
		// Text after the year is not part of the title.
		{`D:\Movies\Movie Title (2005)\Movie Title (2005) - 1080p.mp4`, TitleGuess{"Movie Title", 2005}},
		// The year is optional.
		{"/Movies/Movie Title/Movie Title.mkv", TitleGuess{"Movie Title", 0}},
		// Separators around the title are left out, and Unicode spaces are read as
		// spaces.
		{"/Movies/_Movie Title\u00a0\u2013 (2009).mkv", TitleGuess{"Movie Title", 2009}},
	}
	for _, testCase := range testCases {
		parsedFile := ParseMediaFilePath(testCase.path)

		assertFileType(t, parsedFile, FileTypeMovie)
		assertTitle(t, parsedFile, testCase.expectedTitle)
		assertSeasonNumber(t, parsedFile, -1)
		assertEpisodeNumbers(t, parsedFile, []int{})
		if parsedFile.AirDate != nil {
			t.Errorf("%q: air date = %v, want none", testCase.path, parsedFile.AirDate)
		}
	}
}

// TODO: Validate
func TestReadsTheMovieTitleOnlyFromTheMovieFolder(t *testing.T) {
	paths := []string{
		"/Movies/Movie Title (1979)/title_t00.mkv",
		// Folders below the movie folder are not read.
		"/Movies/Movie Title (1979)/Movie.Title.1979.1080p.BluRay/Movie.Title.1979.1080p.BluRay.mkv",
	}
	for _, path := range paths {
		assertTitle(t, ParseMediaFilePath(path), TitleGuess{"Movie Title", 1979})
	}
}

// TODO: Validate
func TestReadsAMovieFolderWithoutAYear(t *testing.T) {
	for _, path := range []string{"/Movies/Movie Title.mkv", "/Downloads/Movies/Movie Title.mkv", "/Movies/Movie Title/Movie Title (2009).mkv"} {
		assertTitle(t, ParseMediaFilePath(path), TitleGuess{"Movie Title", 0})
	}
}

// TODO: Validate
func TestReadsTheFileTypeFromTheInnermostLibraryFolder(t *testing.T) {
	testCases := []struct {
		path             string
		expectedFileType FileType
	}{
		{"/media/TV Shows/Show/Season 01/Show - s01e01.mkv", FileTypeEpisode},
		{"/media/tv shows/Show/Show - s01e01.mkv", FileTypeEpisode},
		{"/media/Movies/Movie Title (2009)/Movie Title (2009).mkv", FileTypeMovie},
		{"/media/MOVIES/Movie Title (2009).mkv", FileTypeMovie},
		// A file name with episode numbering in the Movies folder is a movie.
		{"/media/Movies/Show - s01e01.mkv", FileTypeMovie},
		{"/Movies/Backup/TV Shows/Show/Season 01/Show - s01e01.mkv", FileTypeEpisode},
		{`D:\Movies\Movie Title (2009)\Movie Title (2009).mkv`, FileTypeMovie},
	}
	for _, testCase := range testCases {
		assertFileType(t, ParseMediaFilePath(testCase.path), testCase.expectedFileType)
	}
}

// TODO: Validate
func TestDoesNotReadAFileOutsideATVShowsOrMoviesFolder(t *testing.T) {
	paths := []string{
		"Movie Title (2009).mp4",
		"/media/Movie Title/Movie Title (2009).mkv",
		"/Series/Show/Season 01/Show - s01e01.mkv",
		// The library folder must be a folder, not the file.
		"/media/Movies.mkv",
	}
	for _, path := range paths {
		parsedFile := ParseMediaFilePath(path)

		assertFileType(t, parsedFile, FileTypeNoLibraryFolder)
		assertTitle(t, parsedFile, TitleGuess{})
	}
}

// TODO: Validate
func TestLeavesTheEditionOutOfTheTitle(t *testing.T) {
	paths := []string{
		"/Movies/Movie Title (1982) {edition-Final Cut}.mkv",
		"/Movies/Movie Title (1982) {edition-Director's Cut}/Movie Title (1982) {edition-Director's Cut}.mp4",
		"/Movies/Movie Title (1982)/Movie Title (1982) {edition-Final Cut}.mkv",
	}
	for _, path := range paths {
		parsedFile := ParseMediaFilePath(path)

		assertFileType(t, parsedFile, FileTypeMovie)
		assertTitle(t, parsedFile, TitleGuess{"Movie Title", 1982})
	}
}

// TODO: Validate
func TestLeavesThePartOfASplitMovieOutOfTheTitle(t *testing.T) {
	for _, splitName := range []string{"cd1", "disc2", "disk3", "dvd4", "part5", "pt6", "PT1", "Part10"} {
		parsedFile := ParseMediaFilePath("/Movies/Movie Title (2008)/Movie Title (2008) - " + splitName + ".mp4")

		assertFileType(t, parsedFile, FileTypeMovie)
		assertTitle(t, parsedFile, TitleGuess{"Movie Title", 2008})
	}
}

// TODO: Validate
func TestLeavesThePartOutOfATitleWithoutAYear(t *testing.T) {
	assertTitle(t, ParseMediaFilePath("/Movies/Movie Title - pt1.mp4"), TitleGuess{"Movie Title", 0})
}

// TODO: Validate
func TestReadsLocalPaths(t *testing.T) {
	paths := []string{
		`C:\Movies\Movie Title (2009)\Movie Title (2009).mp4`,
		`\\server\share\Movies\Movie Title (2009).mp4`,
		"  /Movies/Movie Title (2009).mp4  ",
		"/Movies/./Movie Title (2009)/../Movie Title (2009).mp4",
	}
	for _, path := range paths {
		parsedFile := ParseMediaFilePath(path)

		assertFileType(t, parsedFile, FileTypeMovie)
		assertTitle(t, parsedFile, TitleGuess{"Movie Title", 2009})
		if parsedFile.Path != path {
			t.Errorf("path = %q, want %q", parsedFile.Path, path)
		}
	}
}

// TODO: Validate
func TestReadsEveryVideoExtension(t *testing.T) {
	for _, extension := range []string{"mkv", "MKV", "mp4", "avi", "m4v", "mov", "webm", "ts", "m2ts", "iso", "wmv"} {
		parsedFile := ParseMediaFilePath("/Movies/Movie Title (2009)." + extension)

		assertFileType(t, parsedFile, FileTypeMovie)
		assertTitle(t, parsedFile, TitleGuess{"Movie Title", 2009})
	}
}

// TODO: Validate
func TestReadsPlexIDTags(t *testing.T) {
	testCases := []struct {
		path           string
		expectedTMDBID int
		expectedIMDbID string
	}{
		{"/Movies/Movie Title (2005) {tmdb-12345}/Movie Title (2005) {tmdb-12345}.mp4", 12345, ""},
		{"/Movies/Movie Title (2005) {imdb-tt1234567}/Movie Title (2005) {imdb-tt1234567}.mp4", -1, "tt1234567"},
		// A tag in only the folder name.
		{"/Movies/Movie Title (2005) {tmdb-12345}/Movie Title (2005).mp4", 12345, ""},
		// A tag in only the file name.
		{"/Movies/Movie Title (2005)/Movie Title (2005) {tmdb-12345}.mp4", 12345, ""},
		// Both tags, with an edition tag, in any order.
		{"/Movies/Movie Title (2005) {edition-IMAX} {imdb-tt1234567} {tmdb-12345}.mp4", 12345, "tt1234567"},
		// The tag names and the IMDb id are read whatever their case.
		{"/Movies/Movie Title (2005) {TMDB-12345} {IMDB-TT1234567}.mp4", 12345, "tt1234567"},
		// A show's tags in the show folder.
		{"/TV Shows/Show Name (2010) {tmdb-1234}/Season 01/Show Name - S01E01 {imdb-tt0123456}.mkv", 1234, "tt0123456"},
	}
	for _, testCase := range testCases {
		parsedFile := ParseMediaFilePath(testCase.path)

		parsedTMDBID := -1
		if parsedFile.TMDBID != nil {
			parsedTMDBID = *parsedFile.TMDBID
		}
		if parsedTMDBID != testCase.expectedTMDBID || parsedFile.IMDbID != testCase.expectedIMDbID {
			t.Errorf("%q: ids = %d %q, want %d %q", testCase.path, parsedTMDBID, parsedFile.IMDbID, testCase.expectedTMDBID, testCase.expectedIMDbID)
		}
	}
}

// TODO: Validate
func TestLeavesIDTagsOutOfTheTitle(t *testing.T) {
	parsedFile := ParseMediaFilePath("/Movies/Movie Title (2005) {tmdb-12345}/Movie Title (2005) {tmdb-12345}.mp4")

	assertTitle(t, parsedFile, TitleGuess{"Movie Title", 2005})
}

// TODO: Validate
// TestReadsTheInnermostTagFirst checks that a file's own tag wins over its folder's
// tag.
func TestReadsTheInnermostTagFirst(t *testing.T) {
	parsedFile := ParseMediaFilePath("/TV Shows/Show {tmdb-1}/Season 01/Show - s01e01 {tmdb-2}.mkv")

	if parsedFile.TMDBID == nil || *parsedFile.TMDBID != 2 {
		t.Errorf("TMDB id = %v, want 2", parsedFile.TMDBID)
	}
}

// TODO: Validate
func TestDoesNotReadTagsOutsideThePlexNamingGuide(t *testing.T) {
	tags := []string{
		// Square brackets are not Plex's syntax.
		"[tmdbid-12345]", "[imdbid-tt1234567]",
		// The `id` spelling is not Plex's syntax.
		"{tmdbid-12345}", "{imdbid-tt1234567}",
		// An id that is not a number, or an IMDb id without `tt`.
		"{tmdb-abc}", "{imdb-1234567}",
		// TVDB ids are not read.
		"{tvdb-1234}",
		// A number too large to be a TMDB id.
		"{tmdb-99999999999999999999999}",
	}
	for _, tag := range tags {
		parsedFile := ParseMediaFilePath("/Movies/Movie Title (2005) " + tag + ".mp4")

		if parsedFile.TMDBID != nil || parsedFile.IMDbID != "" {
			t.Errorf("%q: ids = %v %q, want none", tag, parsedFile.TMDBID, parsedFile.IMDbID)
		}
	}
}

// TODO: Validate
func TestSkipsFilesThatAreNotVideos(t *testing.T) {
	paths := []string{
		"/Movies/Movie Title (2009)/Movie Title (2009).en.srt",
		"/Movies/Movie Title (2009)/Movie Title (2009).nfo",
		"/Movies/Movie Title (2009)/poster.jpg",
		"/Movies/Movie Title (2009)/Movie Title (2009).mkv.part",
		"/Movies/Movie Title (2009)/Movie Title (2009)",
		"/Movies/Movie Title (2009)/Movie Title (2009).",
		"/Movies/Movie Title (2009)/Movie Title (2009).torrent",
		"/TV Shows/Show/Season 01/Show - s01e01.ass",
	}
	for _, path := range paths {
		parsedFile := ParseMediaFilePath(path)

		assertFileType(t, parsedFile, FileTypeNotVideo)
		assertTitle(t, parsedFile, TitleGuess{})
	}
}

// TODO: Validate
func TestSkipsFilesInEveryPlexExtrasFolder(t *testing.T) {
	folderNames := []string{
		"Behind The Scenes", "Deleted Scenes", "Featurettes", "Interviews", "Other",
		"Scenes", "Shorts", "Trailers", "trailers", "TRAILERS",
	}
	for _, folderName := range folderNames {
		assertFileType(t, ParseMediaFilePath("/Movies/Movie Title (2009)/"+folderName+"/Extra Title.mp4"), FileTypeExtra)
		assertFileType(t, ParseMediaFilePath("/TV Shows/Show (2010)/Season 01/"+folderName+"/Show - s01e01.mkv"), FileTypeExtra)
	}
}

// TODO: Validate
func TestSkipsInlineExtrasWithEveryPlexSuffix(t *testing.T) {
	suffixes := []string{
		"-behindthescenes", "-deleted", "-featurette", "-interview", "-other",
		"-scene", "-short", "-trailer", "-TRAILER",
	}
	for _, suffix := range suffixes {
		assertFileType(t, ParseMediaFilePath("/Movies/Movie Title (2009)/Teaser"+suffix+".mp4"), FileTypeExtra)
	}
}

// TODO: Validate
func TestListsExactlyThePlexExtrasFoldersAndSuffixes(t *testing.T) {
	extrasFolderNames := []string{}
	for extrasFolderName := range ExtrasFolderNames {
		extrasFolderNames = append(extrasFolderNames, extrasFolderName)
	}
	sort.Strings(extrasFolderNames)
	expectedExtrasFolderNames := []string{
		"behind the scenes", "deleted scenes", "featurettes", "interviews",
		"other", "scenes", "shorts", "trailers",
	}
	if !reflect.DeepEqual(extrasFolderNames, expectedExtrasFolderNames) {
		t.Errorf("extras folder names = %v, want %v", extrasFolderNames, expectedExtrasFolderNames)
	}
	expectedSuffixes := []string{
		"-behindthescenes", "-deleted", "-featurette", "-interview",
		"-other", "-scene", "-short", "-trailer",
	}
	if !reflect.DeepEqual(ExtrasFileNameSuffixes, expectedSuffixes) {
		t.Errorf("extras suffixes = %v, want %v", ExtrasFileNameSuffixes, expectedSuffixes)
	}
}

// TODO: Validate
func TestDoesNotSkipNamesThatAreNotPlexExtras(t *testing.T) {
	paths := []string{
		// Folders and suffixes Plex does not use for extras.
		"/Movies/Movie Title (2009)/Extras/Movie Title (2009).mkv",
		"/Movies/Movie Title (2009)/Sample/Movie Title (2009).mkv",
		"/Movies/Movie Title (2009)/Movie Title (2009)-sample.mkv",
		// A suffix with a space before the hyphen is part of the name.
		"/Movies/Movie Title (2009)/Movie Title (2009) -trailer.mkv",
		// A suffix that is not at the end of the name.
		"/Movies/Movie Title (2009)/Movie Title-trailer (2009).mkv",
		// A folder whose name only has an extras folder name in it.
		"/Movies/Other Movie Title (2009)/Other Movie Title (2009).mkv",
	}
	for _, path := range paths {
		assertFileType(t, ParseMediaFilePath(path), FileTypeMovie)
	}
}

// TODO: Validate
func TestNormalizesTitleNames(t *testing.T) {
	testCases := []struct {
		name                   string
		expectedNormalizedName string
	}{
		{"Movie Title", "movie title"},
		{"Movie Title: With Colon \u2013 And En Dash", "movie title with colon and en dash"},
		{"Show Title With Apostrophe's", "show title with apostrophes"},
		{"Show Title With Apostrophe\u2019s", "show title with apostrophes"},
		{"Show Title With Apostrophe\u2018s", "show title with apostrophes"},
		{"Show Title With Apostrophe`s", "show title with apostrophes"},
		{"Show Title With Exclamation Mark!", "show title with exclamation mark"},
		{"  Show Title.   With Extra Spaces  ", "show title with extra spaces"},
		{"snake_case_name", "snake case name"},
		{"Show Title With Accented \u00c9", "show title with accented \u00e9"},
		{"\u756a\u7d44\u540d", "\u756a\u7d44\u540d"},
		{"!!!", ""},
		{"", ""},
	}
	for _, testCase := range testCases {
		if normalizedName := NormalizeTitleName(testCase.name); normalizedName != testCase.expectedNormalizedName {
			t.Errorf("NormalizeTitleName(%q) = %q, want %q", testCase.name, normalizedName, testCase.expectedNormalizedName)
		}
	}
	if NormalizeTitleName("Movie Title: With Colon") != NormalizeTitleName("Movie Title - With Colon") {
		t.Error("names that differ only in punctuation normalize differently")
	}
}
