# Release payload check

Run `./check-release.sh` from the repository root to verify that the release
archive contains no compiled binaries, shared libraries, or SwiftPM manifests.
With no arguments, it archives `HEAD` with `git archive` and checks the
resulting ZIP. Pass one or more archive paths to verify a module ZIP or release
archive directly:

```sh
./check-release.sh
./check-release.sh /absolute/path/to/module.zip
```

The command runs `go run ./internal/cmd/checkpayload` with `GOWORK=off` and
`CGO_ENABLED=0`. It scans ZIP, tar, and gzip containers to a depth of 16,
including ZIP preambles and old tar headers. It flags shared-library and
object-file names as well as SwiftPM manifests, and detects Mach-O, ELF, PE,
and ar headers in extensionless entries. Each finding reports the path through
every enclosing archive.

Go source files, generated plans, saved compiler probe text, and ordinary
resources are allowed. The check operates on local archive files and does not
inspect arbitrary encoded blobs or unsupported archive formats.
