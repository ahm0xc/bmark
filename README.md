# bmark

A small command-line bookmark manager. Save a URL with one command, and
`bmark` looks up the page's title and description for you. Everything is
stored in a plain JSON file on your own machine: no account, no sync, no
server.

```
$ bmark add go.dev
Added [1] https://go.dev
    The Go Programming Language
    Go is an open source programming language that makes it simple to build secure, scalable systems.

$ bmark ls
ID  TITLE                                          DOMAIN       ADDED
 1  The Go Programming Language                    go.dev       just now
 2  ChainOS: workflow automation in the cloud or…  chainos.run  5m ago
```

## Install

With [Homebrew](https://brew.sh) on macOS or Linux:

```sh
brew install ahm0xc/tap/bmark
```

Or with [Go](https://go.dev/dl/) 1.27 or newer, which puts the binary in
`~/go/bin` (make sure that directory is on your `PATH`):

```sh
go install github.com/ahm0xc/bmark@latest
```

Then check it works:

```sh
bmark --version
```

## Usage

### Add a bookmark

```sh
bmark add https://example.com/some/page
bmark add example.com          # https:// is added for you
```

`bmark` fetches the page and saves its title and description with the URL.
If the page can't be reached, the bookmark is still saved, just without
them. Adding a URL you already have is refused.

### Add a note

The page's own description is often a slogan. A note in your own words
says what the thing is for, which is what you will remember later:

```sh
bmark add https://chainos.run --note "n8n alternative I can host myself"
bmark note 2 "n8n alternative I can host myself"    # set or replace later
bmark note 2 ""                                      # remove the note
```

`-n` is short for `--note`. The note is shown by `bmark show`, included in
`--json` output, and searched by `bmark search`.

A URL without a scheme is assumed to be `https`. For a local dev server,
type the scheme yourself: `bmark add http://localhost:3000`.

### List bookmarks

```sh
bmark ls          # or: bmark list
```

Prints one row per bookmark. Long titles are shortened to fit your
terminal; a bookmark with no title shows `—`.

| Flag                         | Effect                                                                       |
| ---------------------------- | ---------------------------------------------------------------------------- |
| `--json`                     | Print every bookmark as a JSON array, with full URLs and descriptions.       |
| `--color` / `--color=always` | Use color even when the output is piped, e.g. `bmark ls --color \| less -R`. |
| `--color=never`              | Plain text.                                                                  |
| `--color=auto`               | The default: color in a terminal, plain text when piped.                     |

Color is also turned off when the `NO_COLOR` environment variable is set.

### Search bookmarks

```sh
bmark search workflow              # or: bmark find workflow
bmark search n8n self-hosted       # must contain both words
```

Prints the bookmarks whose title, description, note or URL contains every
word you give, as the same table `bmark ls` prints. Upper and lower case are
treated the same, and a word matches inside longer words: `flow` finds
`workflow`. `--json` and `--color` work as they do for `bmark ls`.

### Show one bookmark

```sh
bmark show 2
```

```
[2] ChainOS: workflow automation in the cloud or self-hosted
https://chainos.run

A lightweight n8n alternative, live as ChainOS Cloud at app.chainos.run or hosted by you. ...

Note: n8n alternative I can host myself

Added 30 Dec 2026 13:18 (5m ago)
```

The table only shows the site's domain, so use `show` to get the full URL
and description.

### Remove a bookmark

```sh
bmark rm 2                # by id
bmark rm example.com      # or by URL
```

`bmark remove` works too. Ids are never reused: after removing bookmark 2,
the next one you add gets a new number.

### Use it in scripts

`--json` gives you stable, machine-readable output:

```sh
bmark ls --json | jq -r '.[].url'            # every URL, one per line
bmark ls --json | jq '.[] | select(.url | contains("github.com"))'
```

`bmark search --json` prints the matching bookmarks in the same format, so
a script or an AI agent can look something up without reading the whole
list:

```sh
bmark search screenshot --json | jq -r '.[].url'
```

Each entry has `id`, `url`, `added_at` (UTC), and `title`, `description`
and `note` when the bookmark has them. An empty list prints `[]`.

## Use it with AI agents

Let your coding agent (Claude Code, Codex, Cursor and others) run `bmark`
for you: "bookmark this page", "what was that screenshot tool I saved?".
Add the bundled [skill](skills/bmark/SKILL.md):

```sh
npx skills add ahm0xc/bmark -g
```

## Settings

```sh
bmark config                  # show current settings
bmark config auto-meta off    # change one
```

| Setting     | Default | What it does                                                                                                                                       |
| ----------- | ------- | -------------------------------------------------------------------------------------------------------------------------------------------------- |
| `auto-meta` | `on`    | When adding a bookmark, fetch the page to save its title and description. Turn it off to make `bmark add` work offline and never contact the site. |

## Where your data lives

| File                             | Contents                                          |
| -------------------------------- | ------------------------------------------------- |
| `~/.config/bmark/bookmarks.json` | Your bookmarks                                    |
| `~/.config/bmark/config.json`    | Your settings (created when you first change one) |

Both are readable JSON, so backing up or moving to another machine is a
matter of copying the folder.

To keep bookmarks somewhere else, set `BMARK_FILE` to the path of the
bookmarks file. The settings file is then kept in the same folder.

```sh
export BMARK_FILE=~/Dropbox/bookmarks.json
```

## Privacy

`bmark` makes exactly one kind of network request: with `auto-meta` on,
`bmark add` downloads the page you are bookmarking, once, to read its title
and description. Nothing else is sent anywhere, and no other command uses
the network.

## Command reference

```
bmark add <url>               save a URL
      --note <text>           attach a note in your own words (also: -n)
bmark note <id|url> <text>    set a bookmark's note; "" removes it
bmark rm <id|url>             remove a bookmark (also: remove)
bmark list                    show saved bookmarks as a table (also: ls)
      --color[=WHEN]          auto (default), always, never
      --json                  print a JSON array instead
bmark search <words>          list bookmarks containing every word (also: find)
                              takes --color and --json like list
bmark show <id|url>           show one bookmark in full
bmark config                  show settings
bmark config auto-meta on|off
bmark version                 print the version
bmark help                    show usage
```

## Development

```sh
go build -o bmark .    # build
go test ./...          # run the tests
```

## License

[MIT](LICENSE)
