# envdiff-cli

Compare two captured .env files and report added, removed, and changed keys. Text output is the default.

Requires Go 1.22 or newer.

go install github.com/vdevar/envdiff-cli@latest
envdiff --left a.env --right b.env
envdiff --left a.env --right b.env --format json

Exit codes are 0 for no differences, 1 for differences, and 2 for usage or parse errors.
