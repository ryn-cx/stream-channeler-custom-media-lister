<!-- TODO: Validate -->
# Stream Channeler custom media lister

An interactive Bash script that lists every video file under a folder, one per line, in
a text file you can import as custom media in Stream Channeler.

## Usage

Copy `list-custom-media-files.sh` to the machine that has the files, go to the folder
to list, and run it:

```bash
cd "/downloads/rtorrent/TV Shows"
bash list-custom-media-files.sh
```

It asks for:

- **Folder to list**: defaults to the current folder. Subfolders are included.
- **Prefix**: text added to the start of every line, such as the URL the folder is
  served at, for example `https://user:password@example.usbx.me/downloads/rtorrent/TV Shows/`.
- **URL encode**: writes a space as `%20`, like a link copied from the browser. The
  prefix is written as you typed it.
- **Extensions**: defaults to `mkv mp4 avi m4v mov webm ts`. Type `all` for every file.
- **Output file**: defaults to `files.txt`.

Each line is the prefix followed by the file's path relative to the folder:

```
https://example.usbx.me/downloads/rtorrent/TV Shows/Show (2026)/Season 1/Show.S01E01.mkv
```

Files are sorted so that `E2` comes before `E10`. Hidden files, files in hidden
folders, and the output file are left out.

Answers typed at the prompts are not saved in your shell history, so a password in the
prefix stays out of it.

Requires Bash 4.4 or newer.
