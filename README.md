<!-- TODO: Validate -->
# Stream Channeler Custom Media Importer

The Stream Channeler custom media importer lets your [Stream Channeler](https://streamchanneler.com/) channels play
your own legally ripped copies of movies and TV shows in place of the streaming services that would otherwise play
them. It runs on Windows, macOS, and Linux, scans a folder of your video files, and writes a JSON file of them in the
format Stream Channeler imports on the [Custom Media](https://streamchanneler.com/custom-media) page of the website.

## Requirements

Each file's title, year, ids, season, episodes and air date are read from its path. Plex is the most popular media
server software so the supported naming structure is based on the naming structure it uses:

- Every video must be inside a folder named `TV Shows` or `Movies`.
- Movies must be named as Plex's
  [movie naming guide](https://support.plex.tv/articles/naming-and-organizing-your-movie-media-files/) describes.
- TV shows must be named as Plex's
  [TV show naming guide](https://support.plex.tv/articles/naming-and-organizing-your-tv-show-files/) describes.


The [movie examples](#movies) and [TV show examples](#tv-shows) show every file name format the importer supports. A
name that does not match one of them is not supported. [Left Out Files](#left-out-files) lists the files that are
skipped.

## Install

The importer comes in two forms: **the app**, a window where you pick a folder, and **the command line program**, which
asks a few questions when it is opened or runs from scripts with the `scan` command.

1. Download the app for your computer from the latest release:
   - **Windows**: [stream-channeler-custom-media-importer-gui_windows_amd64.zip](https://github.com/ryn-cx/stream-channeler-custom-media-importer/releases/latest/download/stream-channeler-custom-media-importer-gui_windows_amd64.zip)
   - **macOS**: [stream-channeler-custom-media-importer-gui_macos_universal.zip](https://github.com/ryn-cx/stream-channeler-custom-media-importer/releases/latest/download/stream-channeler-custom-media-importer-gui_macos_universal.zip)
   - **Linux**: [stream-channeler-custom-media-importer-gui_linux_amd64.tar.gz](https://github.com/ryn-cx/stream-channeler-custom-media-importer/releases/latest/download/stream-channeler-custom-media-importer-gui_linux_amd64.tar.gz)

   The command line program is on the [releases page](https://github.com/ryn-cx/stream-channeler-custom-media-importer/releases/latest)
   too, named `stream-channeler-custom-media-importer_VERSION_OS_ARCH`. Use `arm64` for Apple silicon Macs and `amd64`
   for Intel Macs and most Windows and Linux computers.
2. Extract the download and open the app. The downloads are not signed, so the first time:
   - **Windows** may show **Windows protected your PC**. Choose **More info**, then **Run anyway**.
   - **macOS** says the app cannot be opened because the developer cannot be verified. Right-click the app, choose
     **Open**, then **Open** again. For the command line program, run
     `xattr -d com.apple.quarantine stream-channeler-custom-media-importer`.
   - **Linux** needs GTK 3 and WebKitGTK 4.0, which most desktops already have. On Debian and Ubuntu,
     `sudo apt install libgtk-3-0 libwebkit2gtk-4.0-37` installs them.

With Go 1.24 or newer, the command line program can also be installed with
`go install github.com/ryn-cx/stream-channeler-custom-media-importer@latest`.

## How to use

1. Open the app and choose the folder to scan. The output file starts as `custom-media.json` in that folder.
2. Optionally enter a prefix, and the text it replaces (see [Prefix](#prefix)).
3. Click **Write JSON**. The app shows how many files were written and lists the files that were left out and why.
   **Show in folder** opens the folder the JSON was written to.
4. Import the JSON on the **Link Files** tab of [Stream Channeler's custom media page](https://streamchanneler.com/custom-media).

### Command line program

Opened without a command, such as by double-clicking it, the command line program asks:

- **Folder to scan**: defaults to the current folder.
- **Prefix**: defaults to none.
- **Text the prefix replaces**: only asked when a prefix is given, and defaults to none.
- **Output JSON file**: defaults to `custom-media.json` in the folder.

Answers typed at the prompts are not saved in your shell history, so a password in the prefix stays out of it.

For scripts, use the `scan` command. The JSON goes to `custom-media.json` in the folder unless `--output` says
otherwise, and `--output -` writes it to standard output. The files that were left out, and why, are written to standard
error. Run `stream-channeler-custom-media-importer --help` for every option.

```bash
stream-channeler-custom-media-importer scan "/downloads/rtorrent/TV Shows" \
  --prefix "https://example.com/downloads/rtorrent/TV Shows/"

stream-channeler-custom-media-importer scan "/downloads/rtorrent/TV Shows" \
  --prefix "https://example.com/" --replace "/downloads/"
```

### Prefix

The prefix is added to the start of every path, such as the URL the folder is served at, for example
`https://user:password@example.com/downloads/rtorrent/TV Shows/`. When the prefix starts with `http://` or `https://`,
the paths after it are URL encoded, so a space is written as `%20`, because Stream Channeler opens them as links. Local
paths are written as they are.

By default the prefix is put in front of each file's path relative to the scanned folder. To have the prefix replace the
start of each file's absolute path instead, also give the text it replaces. The scanned folder's path must start with
that text. For example, scanning `/downloads/rtorrent/TV Shows` with the prefix `https://example.com/` and the
replaced text `/downloads/` writes

```
/downloads/rtorrent/TV Shows/Show Title/Season 01/Show Title - s01e01.mkv
```

as

```
https://example.com/rtorrent/TV%20Shows/Show%20Title/Season%2001/Show%20Title%20-%20s01e01.mkv
```

## Naming

The examples below show every file name format the importer supports. The importer reads the file's whole path, so it can be run on the `TV Shows` or `Movies` folder, a folder above it, or a
show or season folder inside it. When the path has more than one `TV Shows` or `Movies` folder, the one closest to the
file is used.

### Movies

```python
# A movie in its own folder
Movies/Movie Title (2009)/Movie Title (2009).mkv

# A movie file directly in the Movies folder
Movies/Movie Title (2009).mkv

# No year
Movies/Movie Title/Movie Title.mkv

# Text after the year, which is not part of the title
Movies/Movie Title (2009)/Movie Title (2009) - 1080p.mkv

# Any file name inside the movie folder, such as a disc rip
Movies/Movie Title (2009)/title_t00.mkv

# A release name folder inside the movie folder, which is not read
Movies/Movie Title (2009)/Movie.Title.2009.1080p.BluRay/Movie.Title.2009.1080p.BluRay.mkv

# A number in the title, which stays part of the title
Movies/Movie Title With Number 2049 (2017)/Movie Title With Number 2049 (2017).mkv

# A year in parentheses in the title. The last year is the release year.
Movies/Movie Title With Year (1984) (2026)/Movie Title With Year (1984) (2026).mkv

# An edition tag in the folder and file names
Movies/Movie Title (1982) {edition-Final Cut}/Movie Title (1982) {edition-Final Cut}.mkv

# An edition tag in only the file name
Movies/Movie Title (1982)/Movie Title (1982) {edition-Extended Cut}.mkv

# A TMDB id tag
Movies/Movie Title (2005) {tmdb-12345}/Movie Title (2005) {tmdb-12345}.mp4

# An IMDb id tag in only the folder name
Movies/Movie Title (2005) {imdb-tt1234567}/Movie Title (2005).mp4

# Both id tags in only the file name
Movies/Movie Title (2005)/Movie Title (2005) {imdb-tt1234567} {tmdb-12345}.mp4

# A movie split across files
Movies/Movie Title (2008)/Movie Title (2008) - pt1.mp4
Movies/Movie Title (2008)/Movie Title (2008) - pt2.mp4
```

The title is read from the folder inside `Movies`, and folders further down are not read, so any file name works inside
the movie folder. A movie file directly in `Movies` takes its title from its file name. The year in parentheses is
optional, and when there is more than one, the last one is the year. Text after the year, edition tags, id tags, and the
part of a split movie (`cd`, `disc`, `disk`, `dvd`, `part`, or `pt` and a number) are not part of the title.

### TV Shows

```python
# An episode in a season folder
TV Shows/Show Title (2005)/Season 02/Show Title (2005) - s02e17.mkv

# Uppercase numbering and an episode title after it
TV Shows/Show Title (2005)/Season 02/Show Title (2005) - S02E17 - Episode Title.mkv

# Only the numbering and the episode title
TV Shows/Show Title (2005)/Season 02/S02E17 - Episode Title.mkv

# A file with several episodes
TV Shows/Show Title (2005)/Season 02/Show Title (2005) - s02e18-e19.mkv

# A release name
TV Shows/Show Title (2005)/Season 02/Show.Title.S02E20.1080p.WEB-DL.mkv

# No numbering, which is listed with only its show and season
TV Shows/Show Title (2005)/Season 02/01 - Episode Title.mkv

# Specials, which are season 0
TV Shows/Show Title (2005)/Specials/Show Title (2005) - s00e01.mkv
TV Shows/Show Title (2005)/Season 00/Show Title (2005) - s00e02.mkv

# A season folder Plex does not read, so the season comes from the file name
TV Shows/Show Title (2005)/Series 3/Show Title (2005) - s03e01.mkv

# No season folder and no year
TV Shows/Show Title/Show Title - s01e04.mkv

# A TMDB id tag in the show folder name
TV Shows/Show Title {tmdb-1234}/Season 01/Show Title - s01e01.mkv

# An IMDb id tag in the file name
TV Shows/Show Title/Season 01/Show Title - s01e02 {imdb-tt0123456}.mkv

# Date-based episodes, as YYYY-MM-DD with a dash, a dot, or a space
TV Shows/Show Title/Season 2011/Show Title - 2011-11-15.mkv
TV Shows/Show Title/Season 2011/Show Title - 2011.11.16.mkv
TV Shows/Show Title/Season 2011/Show Title - 2011 11 17.mkv

# A date-based episode as DD-MM-YYYY, with a guest name after the date
TV Shows/Show Title/Season 2011/Show Title - 18-11-2011 - Guest Name.mkv

# A date-based release name as DD.MM.YYYY
TV Shows/Show Title/Season 2011/Show.Title.21.11.2011.720p.WEB.mkv
```

The show is read from the folder inside `TV Shows`. The folder inside the show folder is the season folder: its number,
from `Season NN`, or 0 from `Specials`, is used over the season in the file name. A season folder with another name,
such as `Series 3`, leaves the season to the file name, and an episode directly in the show folder takes its season from
the file name too.

The episode is read from `sNNeNN` in the file name, in any case, or `sNNeNN-eNN` for a file with up to 21 episodes, so
release names work inside Plex folders. Text after the numbering, such as the episode title, is not read. An episode
with no `sNNeNN` or air date, such as `01 - Episode Title.mkv`, is still listed with its show and season.

A date-based episode is read from its air date, written as `YYYY-MM-DD` or `DD-MM-YYYY` with `-`, `.`, or a space between
the parts.

Numbering outside Plex's naming guide is not read, such as `1x04`, `E02`, `Episode 2`, `Season 1 Episode 2`, or the
absolute numbering anime releases use, such as `[Group] Show Title - 03.mkv`.

### Id Tags

`{tmdb-1234}` and `{imdb-tt0123456}` tags in a folder or file name are passed on to Stream Channeler, so it links the
file to that title even when its name is shared. A tag in the file name is used over a tag in a folder.

### Video Files

`3gp`, `avi`, `divx`, `flv`, `iso`, `m2ts`, `m4v`, `mkv`, `mov`, `mp4`, `mpeg`, `mpg`, `mts`, `ogm`, `ts`, `vob`, `webm`
and `wmv` files are read as videos, in any case.

### Left Out Files

- Files that are not videos, such as subtitles and artwork
- Plex extras: files in a `Behind The Scenes`, `Deleted Scenes`, `Featurettes`, `Interviews`, `Other`, `Scenes`,
  `Shorts` or `Trailers` folder, and files whose names end in `-behindthescenes`, `-deleted`, `-featurette`,
  `-interview`, `-other`, `-scene`, `-short` or `-trailer`, such as `Teaser-trailer.mkv`
- Files that are not inside a `TV Shows` or `Movies` folder
- Episodes with no show folder
- Paths longer than 1024 characters, which Stream Channeler does not save
- Hidden files and hidden folders

## Contributing

[BUILD.md](BUILD.md) explains how to build, test and release the importer.

Contributions must be made under the [Contributor License Agreement](CLA.md). The agreement assigns ownership of every contribution to Stream Channeler. Accept it by adding the sentence from the agreement's **How to accept** section to the description of your first pull request. The agreement exists so that the code can potentially be relicensed under a more permissive license in the future.

## License

Copyright (C) 2026 Stream Channeler

This project is licensed under the [GNU Affero General Public License v3.0 or later](LICENSE).
