# AGENTS.md

Guidance for AI agents and contributors working on `bmark`, a command-line
bookmark manager written in Go. User-facing documentation is in
[README.md](README.md); keep it in step with any behavior change.

## Project layout

| File | Purpose |
|---|---|
| `main.go` | Command dispatch, help text, flag parsing |
| `store.go` | Bookmark storage: load, save, add, remove, lookup, search, notes |
| `meta.go` | Fetching a page and extracting its title and description |
| `config.go` | User settings and the `config` command |
| `list.go` | Table and detail rendering, color and terminal width |
| `skills/bmark/SKILL.md` | Agent skill that teaches AI agents to use the CLI; installed with `npx skills add ahm0xc/bmark` |

Module path: `github.com/ahm0xc/bmark`. Dependencies are limited to
`golang.org/x/net` (HTML parsing) and `golang.org/x/term` (terminal size).

## Working on the code

```sh
go build -o bmark .    # build
go vet ./...           # static checks
go test ./...          # tests
```

- When trying the CLI by hand, set `BMARK_FILE` to a throwaway path so you
  don't touch the real bookmarks in `~/.config/bmark/`. The settings file
  is read from the same folder as `BMARK_FILE`.
- When a command, flag or default changes, update the help text in
  `main.go`, the matching section of `README.md`, and
  `skills/bmark/SKILL.md` if agents would use it differently.

## Releasing a new version

Releases are distributed through a Homebrew tap. Two repositories are
involved:

- `ahm0xc/bmark` — this repository; a release is a git tag here.
- `ahm0xc/homebrew-tap` — holds `Formula/bmark.rb`, which points at the
  tagged source tarball and builds it with Go.

The version number is not stored in the source. The formula passes it in
at build time (`-X main.version=...`), taken from the tag in the formula's
`url`. Local builds report `bmark dev`.

Pushing tags and pushing to the tap are public, hard-to-undo actions:
confirm with the maintainer before doing them.

### Steps

Replace `X.Y.Z` with the new version throughout.

1. **Check `main` is ready.** Everything for the release is committed and
   pushed, and the checks pass:

   ```sh
   go vet ./... && go test ./...
   git status -sb          # clean, and not ahead of origin/main
   ```

2. **Tag and push the tag.**

   ```sh
   git tag vX.Y.Z
   git push origin vX.Y.Z
   ```

3. **Get the tarball checksum.**

   ```sh
   curl -sL https://github.com/ahm0xc/bmark/archive/refs/tags/vX.Y.Z.tar.gz | shasum -a 256
   ```

4. **Update the formula.** Clone the tap if you don't have it, then edit
   two lines in `Formula/bmark.rb`: the version inside `url`, and `sha256`.

   ```sh
   git clone https://github.com/ahm0xc/homebrew-tap.git
   cd homebrew-tap
   # edit Formula/bmark.rb: url -> .../tags/vX.Y.Z.tar.gz, sha256 -> value from step 3
   git commit -am "bmark X.Y.Z"
   git push
   ```

5. **Verify the release** through Homebrew:

   ```sh
   brew update
   brew upgrade ahm0xc/tap/bmark      # or: brew install ahm0xc/tap/bmark
   bmark --version                    # must print: bmark X.Y.Z
   brew test ahm0xc/tap/bmark
   brew audit --strict ahm0xc/tap/bmark
   ```

### Rules

- **Never move or reuse a tag.** The formula pins the tarball's checksum,
  so re-tagging breaks installs. If a release is bad, fix it and release
  the next patch version.
- **Versioning:** `vMAJOR.MINOR.PATCH`. Bump PATCH for fixes, MINOR for new
  commands or flags, MAJOR for changes that break existing usage or the
  bookmarks file format.
- **Storage format changes** must keep reading existing
  `bookmarks.json` and `config.json` files; users' data lives there.
- **Formula build flags:** `std_go_args` already adds `-s -w`; only pass
  the `-X main.version=#{version}` flag.
