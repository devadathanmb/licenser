# licenser

`licenser` is a Go CLI for choosing and generating software license files using data from [choosealicense.com](https://choosealicense.com).

## Why this exists

I built this because my usual flow was repetitive:

- open choosealicense.com
- find the license text manually
- `wget` or copy it into my repo
- edit placeholders by hand

I also found an existing CLI ([choosealicense-cli](https://github.com/lord63/choosealicense-cli)), but it looked unmaintained and did not cover the features I wanted. So I wrote this tool.

## What it does

- list and search licenses by permissions, conditions, and limitations
- show detailed metadata for a specific license
- compare 2 or 3 licenses side by side
- generate a `LICENSE` file with placeholder substitution
- run an interactive wizard when you execute `licenser` with no arguments in a TTY

## Install

Prerequisite: Go `1.25+`.

```bash
go install github.com/devadathanmb/licenser-cli@latest
```

Or build from source:

```bash
make build
./licenser --help
```

## Typical workflow

```bash
# refresh local license data
licenser update

# find candidates
licenser list

# inspect details
licenser info mit

# narrow by rules
licenser search --permits patent-use --no-requires disclose-source

# compare options
licenser compare mit apache-2.0

# generate LICENSE file
# author/email/year/project are auto-detected when available, and flags override them
licenser generate mit --author "Jane Doe" --year 2026
```

Run `licenser` (no subcommand) to use the interactive flow.

## Commands

- `licenser list [--json]`
- `licenser info <license> [--json]`
- `licenser search [--permits tag] [--requires tag] [--forbids tag] [--no-requires tag] [--json]`
- `licenser compare <license1> <license2> [license3] [--json]`
- `licenser generate <license> [--author] [--email] [--year] [--project] [-o|--output] [--stdout] [-f|--force]`
- `licenser update`
- `licenser completion <bash|zsh|fish|powershell>`

`list`, `info`, `search`, and `compare` support `--json` for scripting.

## Development

```bash
make build  # Build the local binary as ./licenser
make test   # Run all tests with race detection
make fmt    # Check whether Go files are gofmt -s formatted
make vet    # Run go vet checks
make lint   # Run fmt + vet + golangci-lint (if installed)
```

## Credits

- Inspired by [choosealicense-cli](https://github.com/lord63/choosealicense-cli) by `lord63`.
- License metadata and texts come from [choosealicense.com](https://github.com/github/choosealicense.com).

## Notes

- This tool helps automate common license selection and file generation steps, but it is not legal advice.
