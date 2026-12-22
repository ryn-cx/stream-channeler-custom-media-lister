// TODO: Validate

// Package filenames reads the title, year, season, episodes, air date, and ids out of
// media file paths named the way Plex's naming guides for movies and TV shows
// describe.
package filenames

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

// VideoExtensions are the lowercase file extensions read as video files.
var VideoExtensions = map[string]bool{
	"3gp": true, "avi": true, "divx": true, "flv": true, "iso": true, "m2ts": true,
	"m4v": true, "mkv": true, "mov": true, "mp4": true, "mpeg": true, "mpg": true,
	"mts": true, "ogm": true, "ts": true, "vob": true, "webm": true, "wmv": true,
}

// ExtrasFolderNames are the lowercase names of the folders Plex keeps a movie's or
// show's local extras in.
var ExtrasFolderNames = map[string]bool{
	"behind the scenes": true, "deleted scenes": true, "featurettes": true,
	"interviews": true, "other": true, "scenes": true, "shorts": true, "trailers": true,
}

// ExtrasFileNameSuffixes are the endings that make Plex read a file next to the main
// file as an extra.
var ExtrasFileNameSuffixes = []string{
	"-behindthescenes", "-deleted", "-featurette", "-interview",
	"-other", "-scene", "-short", "-trailer",
}

// LargestEpisodeRange is the most episodes after the first one that a range such as
// `s01e01-e03` can add.
const LargestEpisodeRange = 20

// ApostropheCharacters are the straight apostrophe, the curly closing and opening
// quotes, and the backtick.
const ApostropheCharacters = "'\u2019\u2018`"

// Go's `\s` only matches ASCII spaces, so the Unicode spaces are listed too.
const whitespaceClass = `[\t\n\v\f\r\x{1c}-\x{1f}\x{85}\p{Z}]`

// The separators that are removed from either end of a title name.
const separatorClass = `[\t\n\v\f\r\x{1c}-\x{1f}\x{85}\p{Z}\-\x{2013}\x{2014}_.:,]`

var (
	// The five character limit keeps a name such as `Show.Episode` from having `Episode`
	// read as its extension.
	extensionPattern = regexp.MustCompile(`\.([A-Za-z0-9]{1,5})$`)

	// Plex's id tags, such as `{tmdb-1234}` and `{imdb-tt0123456}`.
	tmdbTagPattern = regexp.MustCompile(`(?i)\{tmdb-(\d+)\}`)
	imdbTagPattern = regexp.MustCompile(`(?i)\{imdb-(tt\d+)\}`)
	// Any `{...}` group, which covers id tags and edition tags such as
	// `{edition-Final Cut}`.
	braceGroupPattern = regexp.MustCompile(`\{[^}]*\}`)

	// Plex's episode numbering, such as `s01e02`, and `s01e01-e03` for a file that
	// has several episodes. A release name such as `Show.Name.S01E02.1080p` also has
	// it. Go's regexp package has no lookarounds, so the pattern is matched at one
	// position at a time, the character before it is checked by findAll, and the
	// last group is the character after it.
	plexEpisodePattern = regexp.MustCompile(
		`^(?i:s)(\d{1,4})(?i:e)(\d{1,4})(?:-(?i:e)(\d{1,4}))?(?:([^0-9])|$)`,
	)
	// Plex's date-based episodes, such as `2011-11-15`, `2011.11.15`, or `15-11-2011`.
	yearMonthDayPattern = regexp.MustCompile(`^(\d{4})[ .-](\d{2})[ .-](\d{2})(?:([^0-9])|$)`)
	dayMonthYearPattern = regexp.MustCompile(`^(\d{2})[ .-](\d{2})[ .-](\d{4})(?:([^0-9])|$)`)

	seasonFolderPattern = regexp.MustCompile(`(?i)^season (\d{1,4})$`)
	// Only years from 1900 to 2099 are read, so text such as `(1080p)` is not taken
	// for a year.
	parenthesisedYearPattern  = regexp.MustCompile(`\(((?:19|20)\d{2})\)`)
	partPattern               = regexp.MustCompile(`(?i)` + whitespaceClass + `+-` + whitespaceClass + `+(?:cd|disc|disk|dvd|part|pt)\d{1,2}$`)
	whitespaceRunPattern      = regexp.MustCompile(whitespaceClass + `+`)
	trailingSeparatorsPattern = regexp.MustCompile(separatorClass + `+$`)
	leadingSeparatorsPattern  = regexp.MustCompile(`^` + separatorClass + `+`)
	apostrophePattern         = regexp.MustCompile(`[` + ApostropheCharacters + `]`)
	nonAlphanumericPattern    = regexp.MustCompile(`[^\p{L}\p{N}]+`)
)

// TODO: Validate
// FileType is what a parsed media file path contains.
type FileType string

// The file types of media file paths.
const (
	FileTypeMovie    FileType = "movie"
	FileTypeEpisode  FileType = "episode"
	FileTypeExtra    FileType = "extra"
	FileTypeNotVideo FileType = "not_video"
	// FileTypeNoLibraryFolder is a video file that is not inside a TV Shows or Movies
	// folder, so whether it is a movie or an episode is not known.
	FileTypeNoLibraryFolder FileType = "no_library_folder"
)

// FileTypeByLibraryFolderName is the file type of media under each library folder, by
// the folder's lowercase name.
var FileTypeByLibraryFolderName = map[string]FileType{
	"tv shows": FileTypeEpisode,
	"movies":   FileTypeMovie,
}

// TODO: Validate
// TitleGuess is one title name read from a path, with the year that was read next to
// it.
type TitleGuess struct {
	Name string
	// Year is 0 when no year was read.
	Year int
}

// TODO: Validate
// Date is a calendar date without a time of day.
type Date struct {
	Year  int
	Month int
	Day   int
}

// TODO: Validate
// String returns the date as `YYYY-MM-DD`.
func (calendarDate Date) String() string {
	return fmt.Sprintf("%04d-%02d-%02d", calendarDate.Year, calendarDate.Month, calendarDate.Day)
}

// TODO: Validate
// ParsedMediaFile is everything the parser read from one media file path.
type ParsedMediaFile struct {
	Path     string
	FileType FileType
	// Title has an empty name when no title was read.
	Title          TitleGuess
	SeasonNumber   *int
	EpisodeNumbers []int
	AirDate        *Date
	TMDBID         *int
	// IMDbID is empty when no IMDb id tag was read.
	IMDbID string
}

// TODO: Validate
// isSpace reports whether a character is whitespace, with the same characters as
// Python's `str.isspace`, which the parser was first written against.
func isSpace(character rune) bool {
	// unicode.IsSpace leaves out the four ASCII information separators, which Python
	// counts as whitespace.
	return unicode.IsSpace(character) || (character >= 0x1c && character <= 0x1f)
}

// TODO: Validate
// trimSpace returns the text without whitespace at either end.
func trimSpace(text string) string {
	return strings.TrimFunc(text, isSpace)
}

// TODO: Validate
// NormalizeTitleName returns the title name in the form two names are compared in.
//
// The form is lowercase, has apostrophes removed, and has every other run of
// punctuation and whitespace turned into one space.
func NormalizeTitleName(name string) string {
	withoutApostrophes := apostrophePattern.ReplaceAllString(strings.ToLower(name), "")
	return trimSpace(nonAlphanumericPattern.ReplaceAllString(withoutApostrophes, " "))
}

// TODO: Validate
// pathSegments returns the folder and file names of a path, outermost first.
func pathSegments(path string) []string {
	segments := []string{}
	// Windows paths use backslashes. Empty segments come from doubled slashes, and `.`
	// and `..` are not folder names, so all three are left out.
	for _, segment := range strings.Split(strings.ReplaceAll(path, `\`, "/"), "/") {
		if segment != "" && segment != "." && segment != ".." {
			segments = append(segments, segment)
		}
	}
	return segments
}

// TODO: Validate
// findAll returns the submatch indexes of the matches of an anchored pattern in the
// text, in the way Python's `re.finditer` returns them for a pattern with a lookbehind
// and a lookahead. A match is only tried where the character before it is allowed.
// The pattern's last group is the character after the match, which is not part of
// it, so the next match can start on that character.
func findAll(
	text string,
	anchoredPattern *regexp.Regexp,
	isAllowedBeforeMatch func(rune) bool,
) [][]int {
	matches := [][]int{}
	lastGroupStart := 2 * (anchoredPattern.NumSubexp())
	for position := 0; position < len(text); {
		previousCharacter, _ := utf8.DecodeLastRuneInString(text[:position])
		// The start of the text counts as an allowed position, as it does for a
		// lookbehind.
		if position == 0 || isAllowedBeforeMatch(previousCharacter) {
			if match := anchoredPattern.FindStringSubmatchIndex(text[position:]); match != nil {
				// The match was made on text[position:], so position is added to its
				// indexes to make them count from the start of the text.
				for index := range match {
					if match[index] >= 0 {
						match[index] += position
					}
				}
				// The match ends before the character the last group captured, so that
				// character can start the next match. The group is unset when the match
				// reached the end of the text.
				if match[lastGroupStart] >= 0 {
					match[1] = match[lastGroupStart]
				}
				matches = append(matches, match)
				position = match[1]
				continue
			}
		}
		_, characterSize := utf8.DecodeRuneInString(text[position:])
		position += characterSize
	}
	return matches
}

// TODO: Validate
// isNotASCIILetterOrDigit reports whether a character can come before Plex's episode
// numbering.
func isNotASCIILetterOrDigit(character rune) bool {
	return !((character >= 'a' && character <= 'z') ||
		(character >= 'A' && character <= 'Z') ||
		(character >= '0' && character <= '9'))
}

// TODO: Validate
// isNotASCIIDigit reports whether a character can come before an air date.
func isNotASCIIDigit(character rune) bool {
	return character < '0' || character > '9'
}

// TODO: Validate
// submatchNumber returns the number in a submatch, or -1 when the group did not
// match.
func submatchNumber(text string, match []int, group int) int {
	if match[2*group] < 0 {
		return -1
	}
	number, _ := strconv.Atoi(text[match[2*group]:match[2*group+1]])
	return number
}

// TODO: Validate
// cleanName returns a file or folder name with its Plex id tags and edition tags
// removed.
func cleanName(name string) string {
	cleanedName := braceGroupPattern.ReplaceAllString(name, " ")
	return trimSpace(whitespaceRunPattern.ReplaceAllString(cleanedName, " "))
}

// TODO: Validate
// stripSeparators returns the text without separators at either end.
func stripSeparators(text string) string {
	return leadingSeparatorsPattern.ReplaceAllString(
		trailingSeparatorsPattern.ReplaceAllString(text, ""),
		"",
	)
}

// TODO: Validate
// plexTitleGuess returns the title name and year of a Plex name such as
// `Movie Title (2009)`, and false when the name is empty.
//
// Id tags and edition tags are left out. The year is optional. A movie split across
// files has its part after the year, such as `Movie Title (2008) - pt1`, and the
// part is not read as part of the title name.
func plexTitleGuess(name string) (TitleGuess, bool) {
	nameWithoutPart := partPattern.ReplaceAllString(cleanName(name), "")
	parenthesisedYears := parenthesisedYearPattern.FindAllStringSubmatchIndex(nameWithoutPart, -1)
	if len(parenthesisedYears) > 0 {
		// The last year is the release year. An earlier year is part of the title, as
		// in `Movie Title With Year (1984) (2026)`.
		lastYearMatch := parenthesisedYears[len(parenthesisedYears)-1]
		titleName := stripSeparators(nameWithoutPart[:lastYearMatch[0]])
		if titleName != "" {
			return TitleGuess{Name: titleName, Year: submatchNumber(nameWithoutPart, lastYearMatch, 1)}, true
		}
	}
	titleName := stripSeparators(nameWithoutPart)
	return TitleGuess{Name: titleName}, titleName != ""
}

// TODO: Validate
// seasonFolderNumber returns the season number a Plex season folder name stands for,
// and false when the name is not a season folder.
func seasonFolderNumber(folderName string) (int, bool) {
	trimmedFolderName := trimSpace(folderName)
	// Plex keeps season 0 in a folder named Specials.
	if strings.ToLower(trimmedFolderName) == "specials" {
		return 0, true
	}
	seasonFolderMatch := seasonFolderPattern.FindStringSubmatchIndex(trimmedFolderName)
	if seasonFolderMatch == nil {
		return 0, false
	}
	return submatchNumber(trimmedFolderName, seasonFolderMatch, 1), true
}

// TODO: Validate
// episodeNumbersInRange returns every episode number a multi-episode name such as
// `S01E02-E04` covers. lastEpisodeNumber is -1 when the name has no range.
func episodeNumbersInRange(firstEpisodeNumber int, lastEpisodeNumber int) []int {
	// A range that runs backwards or is very long is more likely a typo than a real
	// multi-episode file, so only the first episode is used for it.
	if lastEpisodeNumber >= 0 &&
		lastEpisodeNumber-firstEpisodeNumber > 0 &&
		lastEpisodeNumber-firstEpisodeNumber <= LargestEpisodeRange {
		episodeNumbers := []int{}
		for episodeNumber := firstEpisodeNumber; episodeNumber <= lastEpisodeNumber; episodeNumber++ {
			episodeNumbers = append(episodeNumbers, episodeNumber)
		}
		return episodeNumbers
	}
	return []int{firstEpisodeNumber}
}

// TODO: Validate
// isRealDate reports whether the year, month, and day name a day on the calendar.
func isRealDate(year int, month int, day int) bool {
	if month < 1 || month > 12 || day < 1 {
		return false
	}
	daysInMonth := []int{31, 28, 31, 30, 31, 30, 31, 31, 30, 31, 30, 31}[month-1]
	isLeapYear := year%4 == 0 && (year%100 != 0 || year%400 == 0)
	if month == 2 && isLeapYear {
		daysInMonth = 29
	}
	return day <= daysInMonth
}

// TODO: Validate
// airDate returns the air date in a date-based episode name, and false when the name
// has none.
func airDate(fileStem string) (Date, bool) {
	datePatterns := []struct {
		pattern                         *regexp.Regexp
		yearGroup, monthGroup, dayGroup int
	}{
		{yearMonthDayPattern, 1, 2, 3},
		{dayMonthYearPattern, 3, 2, 1},
	}
	for _, datePattern := range datePatterns {
		for _, dateMatch := range findAll(fileStem, datePattern.pattern, isNotASCIIDigit) {
			year := submatchNumber(fileStem, dateMatch, datePattern.yearGroup)
			month := submatchNumber(fileStem, dateMatch, datePattern.monthGroup)
			day := submatchNumber(fileStem, dateMatch, datePattern.dayGroup)
			// The year limits keep other numbers in a release name from being read as a
			// date.
			if isRealDate(year, month, day) && year >= 1900 && year <= 2100 {
				return Date{Year: year, Month: month, Day: day}, true
			}
		}
	}
	return Date{}, false
}

// TODO: Validate
// parsePlexEpisodeName fills in the season and episodes, or the air date, that a Plex
// episode name such as `Show (2010) - s01e01-e03` or `Show - 2011-11-15` has.
//
// Return false when the name has neither.
func parsePlexEpisodeName(parsedFile *ParsedMediaFile, fileStem string) bool {
	if plexEpisodeMatches := findAll(fileStem, plexEpisodePattern, isNotASCIILetterOrDigit); len(plexEpisodeMatches) > 0 {
		plexEpisodeMatch := plexEpisodeMatches[0]
		seasonNumber := submatchNumber(fileStem, plexEpisodeMatch, 1)
		parsedFile.SeasonNumber = &seasonNumber
		parsedFile.EpisodeNumbers = episodeNumbersInRange(
			submatchNumber(fileStem, plexEpisodeMatch, 2),
			submatchNumber(fileStem, plexEpisodeMatch, 3),
		)
		return true
	}
	if episodeAirDate, hasAirDate := airDate(fileStem); hasAirDate {
		parsedFile.AirDate = &episodeAirDate
		return true
	}
	return false
}

// TODO: Validate
// idTags returns the TMDB id and IMDb id tags in the path, preferring the innermost
// one of each.
func idTags(segments []string) (*int, string) {
	var tmdbID *int
	imdbID := ""
	for index := len(segments) - 1; index >= 0; index-- {
		if tmdbID == nil {
			if tmdbTagMatch := tmdbTagPattern.FindStringSubmatch(segments[index]); tmdbTagMatch != nil {
				// A number too large for an int is not a TMDB id.
				if parsedTMDBID, parseError := strconv.Atoi(tmdbTagMatch[1]); parseError == nil {
					tmdbID = &parsedTMDBID
				}
			}
		}
		if imdbID == "" {
			if imdbTagMatch := imdbTagPattern.FindStringSubmatch(segments[index]); imdbTagMatch != nil {
				imdbID = strings.ToLower(imdbTagMatch[1])
			}
		}
	}
	return tmdbID, imdbID
}

// TODO: Validate
// isExtra reports whether Plex reads the file as an extra, either from an extras
// folder or from a suffix such as `-trailer`.
func isExtra(folderNames []string, fileStem string) bool {
	lowercaseFileStem := strings.ToLower(fileStem)
	for _, suffix := range ExtrasFileNameSuffixes {
		// Plex only reads an inline extra when the hyphen of its suffix follows the
		// descriptive name without a space, such as `Teaser-trailer`.
		if strings.HasSuffix(lowercaseFileStem, suffix) &&
			!strings.HasSuffix(strings.TrimSuffix(lowercaseFileStem, suffix), " ") {
			return true
		}
	}
	for _, folderName := range folderNames {
		if ExtrasFolderNames[strings.ToLower(trimSpace(folderName))] {
			return true
		}
	}
	return false
}

// TODO: Validate
// titleGuessWithLetters returns the Plex title read from a folder or file name, with
// an empty name when the name has no letters or digits to search for.
func titleGuessWithLetters(name string) TitleGuess {
	titleGuess, _ := plexTitleGuess(name)
	if NormalizeTitleName(titleGuess.Name) == "" {
		return TitleGuess{}
	}
	return titleGuess
}

// TODO: Validate
// libraryFolderIndex returns the index of the innermost folder named TV Shows or
// Movies, and false when no folder has either name.
func libraryFolderIndex(folderNames []string) (int, bool) {
	// The search starts next to the file, so a TV Shows folder inside a folder named
	// Movies, such as a backup, is read as TV Shows.
	for index := len(folderNames) - 1; index >= 0; index-- {
		if _, isLibraryFolder := FileTypeByLibraryFolderName[strings.ToLower(trimSpace(folderNames[index]))]; isLibraryFolder {
			return index, true
		}
	}
	return 0, false
}

// TODO: Validate
// ParseMediaFilePath returns the media type, title, year, season, episodes, air date, and
// ids read from a local path or URL of a media file.
//
// The file type comes from the innermost folder above the file that is named TV Shows
// or Movies. A file without such a folder has the file type FileTypeNoLibraryFolder.
// The folder below the library folder is the title. A movie file directly in the
// Movies folder takes its title from its file name.
//
// For a TV show, the folder below the show folder is the season folder, and the file
// name has the episode numbering, such as `s01e02`, or the air date. The season
// folder's number is used over the season in the file name, and is still read when
// the file name has neither. An episode with an air
// date has no season, because Stream Channeler finds it by its date.
//
// Folders further down are not read, except that a file in a Plex extras folder below
// the title folder, or with a Plex extras suffix, is an extra.
func ParseMediaFilePath(path string) ParsedMediaFile {
	segments := pathSegments(trimSpace(path))

	folderNames := segments[:len(segments)-1]
	fileName := segments[len(segments)-1]
	extensionMatch := extensionPattern.FindStringSubmatchIndex(fileName)
	if extensionMatch == nil ||
		!VideoExtensions[strings.ToLower(fileName[extensionMatch[2]:extensionMatch[3]])] {
		return ParsedMediaFile{Path: path, FileType: FileTypeNotVideo}
	}
	fileStem := fileName[:extensionMatch[0]]

	libraryIndex, hasLibraryFolder := libraryFolderIndex(folderNames)
	if !hasLibraryFolder {
		return ParsedMediaFile{Path: path, FileType: FileTypeNoLibraryFolder}
	}
	foldersBelowLibrary := folderNames[libraryIndex+1:]
	// Extras folders are only looked for below the title folder, so a show or movie
	// named like one, such as `Other`, is not read as an extra.
	var foldersBelowTitle []string
	if len(foldersBelowLibrary) > 0 {
		foldersBelowTitle = foldersBelowLibrary[1:]
	}
	if isExtra(foldersBelowTitle, fileStem) {
		return ParsedMediaFile{Path: path, FileType: FileTypeExtra}
	}

	// Id tags above the library folder belong to other folders, so they are not read.
	tmdbID, imdbID := idTags(segments[libraryIndex+1:])
	parsedFile := ParsedMediaFile{
		Path:           path,
		FileType:       FileTypeByLibraryFolderName[strings.ToLower(trimSpace(folderNames[libraryIndex]))],
		EpisodeNumbers: []int{},
		TMDBID:         tmdbID,
		IMDbID:         imdbID,
	}

	if parsedFile.FileType == FileTypeMovie {
		// A movie file directly in the Movies folder has no movie folder, so its own
		// name is the title.
		movieTitleSource := fileStem
		if len(foldersBelowLibrary) > 0 {
			movieTitleSource = foldersBelowLibrary[0]
		}
		parsedFile.Title = titleGuessWithLetters(movieTitleSource)
		return parsedFile
	}

	if len(foldersBelowLibrary) > 0 {
		parsedFile.Title = titleGuessWithLetters(foldersBelowLibrary[0])
	}
	parsePlexEpisodeName(&parsedFile, fileStem)
	// Stream Channeler does not accept a season together with an air date, so the
	// season folder is not read for a date-based episode.
	if parsedFile.AirDate == nil && len(foldersBelowTitle) > 0 {
		if seasonNumber, isSeasonFolder := seasonFolderNumber(foldersBelowTitle[0]); isSeasonFolder {
			parsedFile.SeasonNumber = &seasonNumber
		}
	}
	return parsedFile
}
