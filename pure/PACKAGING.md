# Pure release payload check

Run this from the repository root to check an exact committed pure source
archive. Use the full module ZIP or release archive in the second command
when verifying the artifact that will ship.

    scratch=$(mktemp -d)
    git archive --format=zip --output="$scratch/pure.zip" HEAD:pure
    (cd pure && GOWORK=off CGO_ENABLED=0 go run ./internal/cmd/checkpayload "$scratch/pure.zip")
    unlink "$scratch/pure.zip"
    rmdir "$scratch"

    (cd pure && GOWORK=off CGO_ENABLED=0 go run ./internal/cmd/checkpayload /path/to/module.zip)

The command checks ZIP, tar, and gzip archives, including nested archives and
native payloads with extensionless names. A finding includes the path through
each archive. The check allows Go source, generated plans, and ordinary
resources.

Use the selected pure archive as input. The root legacy packages and historical
release refs have their own bridge distribution policy. This command operates
on local archive files.
