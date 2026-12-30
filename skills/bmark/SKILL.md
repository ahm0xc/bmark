---
name: bmark
description: Save, find, annotate and remove the user's bookmarks with the bmark command-line tool. Use when the user asks to bookmark or save a link, to find a link, site or tool they saved earlier ("what was that screenshot tool I saved?"), to list their bookmarks, to add a note to one, or to delete one.
---

# bmark

`bmark` is a command-line bookmark manager. The bookmarks are the user's
own, kept in a JSON file on their machine (`~/.config/bmark/bookmarks.json`,
or the path in `BMARK_FILE`). Always go through the `bmark` command; never
edit that file directly.

## Before you start

Run `bmark --version`. If the command is not found, tell the user how to
install it and stop; do not install it without being asked:

```sh
brew install ahm0xc/tap/bmark                # Homebrew, macOS or Linux
go install github.com/ahm0xc/bmark@latest    # or with Go
```

## Commands

| Task | Command |
| --- | --- |
| Save a URL | `bmark add <url>` |
| Save with a note | `bmark add <url> --note "<text>"` |
| Find bookmarks | `bmark search <words> --json` |
| List every bookmark | `bmark ls --json` |
| Show one in full | `bmark show <id\|url>` |
| Set or replace a note | `bmark note <id\|url> "<text>"` |
| Remove a note | `bmark note <id\|url> ""` |
| Remove a bookmark | `bmark rm <id\|url>` |

A bookmark is named by its numeric id or by its URL.

## Reading bookmarks

Pass `--json` to `search` and `ls` whenever you read the output yourself.
The table they print otherwise shortens titles and shows only the domain.
`--json` prints an array, `[]` when nothing matches:

```json
[
  {
    "id": 2,
    "url": "https://chainos.run",
    "title": "ChainOS: workflow automation in the cloud or self-hosted",
    "description": "A lightweight n8n alternative ...",
    "note": "n8n alternative I can host myself",
    "added_at": "2026-12-30T07:18:04Z"
  }
]
```

`title`, `description` and `note` are left out when a bookmark has none.

## Finding a bookmark

`bmark search` matches a bookmark only when **every** word you give appears
in its title, description, note or URL. Case is ignored and a word matches
inside longer words (`flow` finds `workflow`). There are no synonyms and no
fuzzy matching, so:

1. Search with one or two distinctive words, not the user's whole
   sentence: `bmark search screenshot --json`.
2. If that prints `[]`, try other words for the same thing (`capture`,
   `screen`), one at a time.
3. If that still finds nothing, run `bmark ls --json` and read the list
   yourself before telling the user it is not there.

Give the user the full `url` of what you found, with its title and note.

## Saving a bookmark

- `bmark add` fetches the page once to store its title and description. If
  the page cannot be reached, the bookmark is still saved and a warning is
  printed; that is not a failure.
- A URL without a scheme gets `https://`. Type `http://` yourself for a
  local address such as `http://localhost:3000`.
- When the user says what the link is for, or it is clear from the
  conversation, save that as the note in their words. The page's own
  description is often a slogan; the note is what `search` will find later.
- `already bookmarked as [N]` means the URL is saved already. Don't add it
  again; use `bmark note N "<text>"` if there is a note to record.

## Removing a bookmark

`bmark rm` cannot be undone. Remove a bookmark only when the user asked for
it, and when they described it rather than naming it ("delete that old
docs link"), find it first and confirm which one you are about to remove.
Ids are never reused.

## Errors

A failed command exits with status 1 and prints `bmark: <reason>` on
stderr. `no bookmark matches "<x>"` means the id or URL is not saved:
search for it instead of guessing another id.
