# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Build & Test Commands

```bash
make build                    # Build binary → ./licenser
make test                     # Run all tests with race detector
make fmt                      # Check Go formatting (gofmt -s)
make vet                      # Run go vet
make lint                     # Run fmt + vet + golangci-lint (if installed)
go test ./internal/license/...  # Run tests for a single package
go test -run TestInfoCommand ./. # Run a single integration test
```

## Architecture

**licenser** is a cache-first CLI tool for choosing and generating software licenses, powered by data from [choosealicense.com](https://github.com/github/choosealicense.com).

### Data Flow

`main.go` → `cmd.Execute()` → Cobra's `PersistentPreRunE` initializes the license store on every command (except `update`, `completion`, `help`):

1. `cache.EnsureData()` — checks for cached data at `$XDG_DATA_HOME/licenser/`, fetches from GitHub tarball if missing/stale (>30 days)
2. `license.LoadFromFS(os.DirFS(dir))` — parses all `.txt` license files + `rules.yml` into a `*license.Store`
3. Store is set as a package-level `var store` in `cmd/` — all subcommands access it directly

### Key Abstractions

- **`license.LoadFromFS(fs.FS)`** — Accepts Go's `fs.FS` interface, enabling `os.DirFS()` for real cache and `fstest.MapFS` for tests. This is the primary testability seam.
- **`license.Store`** — Holds parsed licenses and rules taxonomy. Provides filtered access: `FindLicense()` (case-insensitive match on SPDX/filename/title), `VisibleLicenses()`, `FeaturedLicenses()`, `Search()` (multi-criteria tag filtering).
- **License data format** — YAML front matter (delimited by `---`) followed by license body text. Parsed by `license.ParseLicense()` which splits front matter and unmarshals.

### Packages

- `cmd/` — Cobra commands. All output goes through `cmd.OutOrStdout()`/`cmd.ErrOrStderr()` for testability.
- `internal/license/` — Core domain: data model, parsing, store, placeholder substitution.
- `internal/cache/` — XDG-compliant cache management, GitHub tarball fetching.
- `internal/context/` — Auto-detection of author/email/year/project from git config and env vars.
- `internal/ui/` — Lipgloss styles and Slate & Teal palette, `DefaultHuhTheme`, comparison table renderer, JSON output.
- `internal/wizard/` — Interactive huh-based form flow with recommendation engine. Only runs in TTY mode.

## Testing Patterns

**Integration tests** (`integration_test.go`) use a critical pattern: `resetFlags()` must be called between Cobra command executions to prevent flag state leaking between tests. This handles both regular flags and `pflag.SliceValue` types specially (via `Replace(nil)`).

**Test fixtures** in `testdata/licenses/` are real files from choosealicense.com (MIT, Apache-2.0, GPL-3.0 + rules.yml). Integration tests copy these into a temp dir and set `XDG_DATA_HOME` to point at it.

### Coverage Caveats (Do Not Chase Blindly)

- `main`/`cmd` can appear under-covered in package-level reports because Go coverage is package-scoped. Cross-package integration tests in `integration_test.go` still exercise command behavior end-to-end.
- `internal/wizard` interactive paths (`Run`, `askQuestions`, `pickLicense`, `browseLicenses`) depend on real TTY interaction via `huh.Form.Run()` and are not practical to unit test without heavy mocking/shims.
- `internal/cache.DataDir` has OS-specific branches (`runtime.GOOS`); only the current OS branch is reachable in normal local runs.
- Some `internal/cache` error paths (corrupt gzip/tar stream, low-level file write failures) are intentionally hard to hit without invasive I/O fault injection. Avoid overengineering tests solely to force these branches.

## Conventions

- Commands write user-facing output to `cmd.OutOrStdout()`, status/hints to `cmd.ErrOrStderr()` — this keeps `--json` and piped output clean.
- When performing multiple sequential writes to an `io.Writer`, utilize the `errWriter` proxy pattern (as seen in `cmd/info.go`) to defer error checking to the end, reducing `if err != nil` boilerplate.
- **ALWAYS run `make lint` after making any code changes to ensure no new linting errors (like unhandled returns) are introduced.**
- The `tarballURL` var in `cache/` is overridable via `setTarballURL()` for httptest-based testing.
- Placeholder substitution handles both MIT-style (`[year]`, `[fullname]`) and Apache-style (`[yyyy]`, `[name of copyright owner]`) variants.

## Releasing

The release process is automated using **GoReleaser** and **GitHub Actions** (`.github/workflows/release.yml`).

Use the helper script to create releases safely:

```bash
scripts/release.sh v1.0.0
scripts/release.sh v1.0.0 --watch  # optional: wait for workflow completion
```

The script will:
- Verify you are on `main` with a clean working tree.
- Run `make test` and `make lint`.
- Create an annotated `v*` tag and push it to GitHub.
- Optionally watch the `Release` workflow via `gh` CLI.

Manual fallback:
1. Create a git tag starting with `v` (e.g., `git tag -a v1.0.0 -m "v1.0.0"`).
2. Push the tag to GitHub (`git push origin v1.0.0`).

The release workflow will automatically:
- Run `make test` and `make lint`. The release is aborted if either fails.
- Cross-compile binaries for Windows, macOS, and Linux (amd64, arm64).
- Bundle binaries into archives (`.tar.gz` and `.zip`) and generate a `checksums.txt`.
- Generate a release changelog from git commit history (commits starting with `docs:` or `test:` are excluded).
- Publish a Draft/Official GitHub Release with attached assets.
