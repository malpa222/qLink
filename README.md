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

`add_decision` is available on every mount. Pass `path` and nonblank `markdown` to create a new ADR:

```json
{"path":"docs/adr/use-fifo.md","markdown":"# Use FIFO\n\n## Context\nJobs arrive in order.\n\n## Related\n\n## Decision\nProcess jobs in arrival order.\n\n## Consequences\nLater jobs wait.\n"}
```

Success returns `{"path":"docs/adr/use-fifo.md"}`. `get_decision` can immediately read the Markdown exactly as supplied. The parent directory must already exist. An existing path is an error, even for identical content; the original file is never overwritten.

## Decision ontology

[`ontology.yaml`](ontology.yaml) defines the Relate graph for one checkout. Each ADR is a `Decision`: its repo-relative path is the ID and its first heading is the title. The `Context`, `Decision`, and `Consequences` sections are Markdown text properties. Between `Context` and `Decision`, use a `Related` section for Markdown links to other ADRs. Each link is an outgoing `RELATED_TO` edge; leave the section empty for a standalone decision.

To try the ontology without creating a database or importing any records:

```sh
RELATE_PREVIEW=ontology relate query --database :memory: \
  --param "ontology=$(cat ontology.yaml)" \
  'CALL db.ontology.set($ontology); CALL db.ontology.apply()'
```
