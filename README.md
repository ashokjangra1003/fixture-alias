# Fixture Alias

Replace repeated fixture identifiers with stable labels while preserving relationships between rows.

**Go 1.22+** · Standard library · Reference mapping

## Run it

```sh
go run . < example.json
go test ./...
```

The example covers two orders for one customer. To try your own data, send one JSON object to standard input.

```json
{"fields":["customer"],"rows":[{"customer":"sample","item":"mug"},{"customer":"sample","item":"tea"}]}
```

The result is written to standard output.

```json
[{"customer":"customer-001","item":"mug"},{"customer":"customer-001","item":"tea"}]
```

## How it works

For each chosen field assign sequential labels in first-seen order. The same value maps to the same label within that field. Inputs and outputs are string-valued maps. Other fields are copied verbatim. Use synthetic fixtures. This limited transformation cannot guarantee anonymity.

Read [the implementation](alias.go) and [the test cases](alias_test.go) together. The tests also cover a missing field and duplicate selections. Invalid input produces a message on standard error and a nonzero exit status.

## Try extending it

Define shared identifier namespaces across foreign-key fields.
