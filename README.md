# open-adr

A local MCP server for architecture decision records. Markdown files in `docs/adr/` are the source of truth.

## Build

With Go 1.25 or later:

```sh
go build -o open-adr .
```

## Use

Configure your agent to launch the binary over stdio with `--repo /absolute/path/to/checkout`. The checkout must contain `docs/adr/`. In omp:

```sh
o2ctl mcp mount open-adr -- /absolute/path/to/open-adr --repo /absolute/path/to/checkout
```

`get_decision` takes a known repo-relative Markdown path, such as `docs/adr/czesc-kuba.md`, and returns `path` and `markdown`. It reads the current file on each call and does not search for or modify decisions.
