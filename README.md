<!-- TODO: Validate -->
# Stream Channeler Custom Media Importer

The Stream Channeler custom media importer lets your [Stream Channeler](https://streamchanneler.com/) channels play
your own legally ripped copies of movies and TV shows in place of the streaming services that would otherwise play
them. It runs on Windows, macOS, and Linux, scans a folder of your video files, and writes a text file with one path on
each line, which Stream Channeler imports on the [Custom Media](https://streamchanneler.com/custom-media) page of the
website.

## Requirements

The importer only lists the paths of the video files. Stream Channeler reads each file's title, year, season, episodes
and air date from its path with [guessit](https://github.com/guessit-io/guessit), so most naming schemes work, such as
Plex's [movie](https://support.plex.tv/articles/naming-and-organizing-your-movie-media-files/) and
[TV show](https://support.plex.tv/articles/naming-and-organizing-your-tv-show-files/) naming guides, scene release names
such as `Movie.Title.2009.1080p.BluRay.x264-GROUP.mkv`, and fansub names such as
`[Group] Show Title - 03 (1080p) [ABCD1234].mkv`. [Naming](#naming) explains how Stream Channeler links the files.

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

1. Open the app and choose the folder to scan. The output file starts as `custom-media.txt` in that folder.
2. Optionally enter a prefix, and the text it replaces (see [Prefix](#prefix)).
3. Click **Write file list**. The app shows how many files were written and lists the files that were left out and why.
   **Show in folder** opens the folder the file list was written to.
4. Upload the file list on the **Link Files** tab of
   [Stream Channeler's custom media page](https://streamchanneler.com/custom-media), or paste its lines there.

### Command line program

Opened without a command, such as by double-clicking it, the command line program asks:

- **Folder to scan**: defaults to the current folder.
- **Prefix**: defaults to none.
- **Text the prefix replaces**: only asked when a prefix is given, and defaults to none.
- **Output file**: defaults to `custom-media.txt` in the folder.

Answers typed at the prompts are not saved in your shell history, so a password in the prefix stays out of it.

For scripts, use the `scan` command. The file list goes to `custom-media.txt` in the folder unless `--output` says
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

When the file list is imported, Stream Channeler:

1. Reads the title, year, season, episodes and air date of each path with guessit. The whole path is read, so a show
   or movie folder name is used when the file name has no title. A `{tmdb-1234}` or `{imdb-tt0123456}` tag in the path
   links the file to that title directly.
2. Groups the files by the title and year guessit read, so each show is matched once.
3. Searches TMDB for each title it has not searched before, then finds the titles with the closest names in its own
   database. The title classifier picks the best match from them.
4. Links each episode with the episode classifier, which compares its season, episode numbers and episode title with
   the episodes TMDB lists for the matched title. A date-based episode, such as `Show Title - 2011-11-15.mkv`, is linked
   to the episode that aired on that date.

The reason each file was or was not linked is shown on the custom media page.

### Video Files

`3gp`, `avi`, `divx`, `flv`, `iso`, `m2ts`, `m4v`, `mkv`, `mov`, `mp4`, `mpeg`, `mpg`, `mts`, `ogm`, `ts`, `vob`, `webm`
and `wmv` files are read as videos, in any case.

### Left Out Files

- Files that are not videos, such as subtitles and artwork
- Paths with a line break, since each line of the file list is one path
- Paths longer than 1024 characters, which Stream Channeler does not save
- Hidden files and hidden folders

## Contributing

[BUILD.md](BUILD.md) explains how to build, test and release the importer.

Contributions must be made under the [Contributor License Agreement](CLA.md). The agreement assigns ownership of every contribution to Stream Channeler. Accept it by adding the sentence from the agreement's **How to accept** section to the description of your first pull request. The agreement exists so that the code can potentially be relicensed under a more permissive license in the future.

## License

Copyright (C) 2026 Stream Channeler

This project is licensed under the [GNU Affero General Public License v3.0 or later](LICENSE).
