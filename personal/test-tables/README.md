# test-tables

A skill and a command, `testtable`, that show YAML files of table-driven test cases as HTML tables. I wrote it for bennu, whose tests read their cases from `testdata/*.yaml`, so that Claude can present the cases it writes before it implements them, and so that I can read a whole directory of cases at once.

Each file becomes one table. A case is a row: its name, short values in their own columns, inputs stacked under "Given", and expected results under "Expect". Code is highlighted with chroma. `-changed` keeps only the cases added or changed since a git revision and lists the removed ones. A query string such as `?fail=1,2,4&pass=5-7&rest=skip` marks each case with a green, red or yellow dot and tints its row, by the case numbers on the page, by case names, or by `go test` names.

```bash
cd tools/testtable && go build -o ~/.local/bin/testtable ./cmd/testtable
testtable -changed -o /tmp/new.html path/to/testdata
```

The tool reads any YAML file whose document is a list of mappings; nothing in it is specific to bennu except the key names it treats as expected results.
