<!-- TODO: Validate -->
# Building the Stream Channeler Custom Media Importer

## Command line program

```bash
go test ./...
go run . scan "/path/to/TV Shows" --output -
go build .
```

## App

The app needs the [Wails](https://wails.io) command line tool, and on Linux GTK 3 and WebKitGTK:

```bash
go install github.com/wailsapp/wails/v2/cmd/wails@v2.10.2
cd gui
wails dev      # Opens the app and reloads it when the page changes.
wails build    # Writes the app to gui/build/bin.
```

The app's page is plain HTML, CSS, and JavaScript in `gui/frontend/dist`, so it needs no build step of its own.

## Checks

[pre-commit](https://pre-commit.com) runs gofmt, `go mod tidy`, golangci-lint, typos, and zizmor before each commit:

```bash
pre-commit install
pre-commit run --all-files
```

GitHub Actions runs the tests on Windows, macOS, and Linux, builds the app on each of them, and runs govulncheck on every
push and pull request.

## Release

Pushing a `v*` tag runs `.github/workflows/release.yml`. GoReleaser builds the command line program for every platform
from Linux, and the app is built on Windows, macOS, and Linux runners, because it links against each platform's web
view.
