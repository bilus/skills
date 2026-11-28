---
name: test-tables
description: Use when showing table-driven test cases kept in YAML files, such as bennu's testdata, as tables. Use it after writing or changing test cases, to present them to the user before implementation, and when the user asks to see a test YAML file, a directory of them, or the cases changed since a commit.
---

# Test cases as tables

## Overview

`testtable` reads YAML files that hold a list of test cases, one mapping per case, and writes one HTML page with a table per file. A row is a case. The page highlights Go, templ, HTML and JSON, marks cases added or changed since a git revision, and has a filter box.

The tool lives in `tools/testtable` beside this file. `go build -o ~/.local/bin/testtable ./cmd/testtable` from that directory installs it beside my other tools. Check with `which testtable`, and build it again after a change of the tool.

## Presenting new or changed cases

After writing test cases, and before asking the user to approve them:

1. Write the page of the added and changed cases into the scratchpad:

   ```bash
   testtable -changed -o "$SCRATCH/new-tests.html" internal/generator2/testdata
   ```

   `-changed` compares each file with `HEAD` (or `-since REV`). An untracked file counts as all added. Cases removed since the revision show as a list above the table.

   When the new cases are already committed, compare with the commit before them: `-since HEAD~1` for one commit, or `-since "$(git merge-base HEAD main)"` for a branch. With no added or changed case in any file, the command prints `no file of test cases to show` and exits with status 1.
2. Show the page: `SendUserFile` with `display: "render"` in the Claude desktop app, or the browser pane through a static file server on localhost. A `file://` page in the pane is a snapshot, so the filter does not work there.
3. In the reply, name the page and add only what the table cannot show, such as how the expected text was obtained.

## Showing test results

The page reads results from its query string and marks each case with a dot and a light tint of its row: green for pass, red for fail, yellow for skip.

```text
new-tests.html?fail=1,2,3,4&pass=8-10&skip=values_urls:5&rest=pass
```

| Parameter | Meaning |
|---|---|
| `pass`, `fail`, `skip` | case numbers as the page shows them in the `#` column, separated by commas; or one case's name |
| `rest` | the result of every case that no value matches |

| Value | Marks |
|---|---|
| `3` | case 3 of every file on the page |
| `5-7` | cases 5 to 7 of every file |
| `values_urls:5` | case 5 of the file `values_urls.yaml` alone |
| `a struct` | the case with that name, in any file |
| `TestGenerate/values_urls/a_struct/plain` | the case `a struct` of `values_urls.yaml` |

A value that is no list of numbers counts as one name, commas included. Each parameter may repeat. With `-changed` the page keeps each case's number from the whole file. A name may be the case's name as written, or a `go test` name such as `TestGenerate/values_urls/a_struct/plain`, with spaces as underscores; case does not matter. A `go test` name that holds a file's stem marks the case of that file alone. When several names match one case, such as the `plain` and `live` subtests of one case, fail wins over skip and skip over pass. The header of each file counts the results, and the filter accepts `result:fail`, `result:skip`, `result:pass` and `result:none`.

To present tests before the implementation, mark the failing cases by number, or by their `go test` names, with `fail`, and the rest with `rest=pass`. URL-encode names. The query needs a page served over http or opened by the default browser; `SendUserFile` shows the page without one.

## Viewing files

```bash
testtable -o "$SCRATCH/cases.html" path/to/cases.yaml other/dir
```

A directory stands for every `.yaml` and `.yml` file below it. Files in it that hold no list of mappings are skipped; a file named on the command line must hold one. Without `-o` the page goes to standard output. `-open` opens the written page in the default browser.

## How the page reads a file

| Part | Rule |
|---|---|
| Case name | the first of `name`, `description`, `title`, `case` among the first case's keys, or `-name KEY` |
| Own column | a key whose values are all one line of 40 bytes or less and look like no code |
| Given | the other keys, stacked in one cell, each under its key |
| Expect | keys that match `want`, `expect`, `error`, `reject`, `panic`, `fail`, `steps`, `absent`, `result`, `output`; a green column |
| List of mappings | a small table, such as `steps` with `want`, `in` and `click` |
| Mapping | entries under their keys, such as `files` with one block per file |
| Code language | from the key (`templ`, `template`, `body`, `state`), a file name's extension, or the text's start (`<`, `package`, `func`, JSON) |
| Summary | the comment above the first case, without a line that starts with "Code generated" |

## Common mistakes

| Mistake | Fix |
|---|---|
| A long reply that repeats every case as text | Show the page, and write only what it lacks |
| `-changed` in a directory outside a git repository | Every case counts as added; say so, or omit `-changed` |
| `no file of test cases to show` after committing the cases | `-since` the commit before them |
| A stale `testtable` after editing the tool | `go build -o ~/.local/bin/testtable ./cmd/testtable` in `tools/testtable` |
| Opening the page as `file://` in the browser pane | Serve the scratchpad on localhost, or use `SendUserFile` |
