# qlink

A Go MCP server over stdio. It stores ADRs in a Relate graph, saved as Markdown under `docs/adr` of the target project.

# Code comments

Never write comments in code: Go, shell, or JavaScript. This includes doc comments, inline notes, TODOs, and commented-out code. Make names and structure carry the meaning instead.

The rule does not cover CI and config files: everything under `.github/`, plus YAML, JSON, and `go.mod`. Syntax that a tool reads is not a comment either: shebangs, `//go:` directives, and cgo preambles.

# Documentation

Never create, edit, reformat, move, rename, or delete any README or documentation file (including anything under `docs/`) without the user's explicit consent for that change. This includes changes made by formatters, generators, and other tools. If consent is unclear, ask first.

# Commands

| Task | Command |
| --- | --- |
| Test one package | `go test ./internal/<package>` |
| Test everything, as CI does | `bash .github/package.sh linux-amd64 test` |
| Run end-to-end scenarios | `bash e2e/run.sh [add\|link\|search]` |
| Lint | `golangci-lint run` (CI uses v2.16.0 with the default config) |

- Building needs `librelate_ffi` in the version `go.mod` pins for `relate/clients/go`. Point `CGO_LDFLAGS` at it, or use `package.sh`, which downloads it.
- `package.sh` only accepts the host platform, such as `darwin-arm64`.
- The end-to-end scenarios need `jq`.

# Code

- Each MCP tool has its own package, `internal/<tool>`, holding its input and result types, Cypher query, and logic. Register it in `internal/mcp/server.go`.
- Run every query through `graph.Execute`, and pass values as parameters. Never build Cypher from input strings.
- Never print to stdout while the server is running: it carries the MCP protocol.
- `graph.Init` creates the constraint and full-text index only when `docs/adr` does not exist. Changes to them do not reach existing stores.
- When a tool's input or output changes, update `internal/mcp/server_test.go` and `e2e/scenarios/` in the same change.
- Tests run in a temporary directory, through `testutil.RegisterADR` or `t.Chdir`. Never run them against this repo's `docs/adr`.
- Do not bump versions in `npm/package.json`. `package.sh` sets them from the release tag.
