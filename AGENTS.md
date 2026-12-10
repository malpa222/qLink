# open-adr

This Go MCP server reads and creates architecture decision records over stdio. Markdown files in `docs/adr/` are the source of truth. Use `get_record` to read a known repo-relative Markdown path and `add_record` to create a new record without overwriting an existing file.

## Development

- Use Go 1.25 or later. Build from the repository root with `go build -o open-adr .`.
- Run `go test ./internal/decision` for decision logic and `go test ./internal/mcpserver` for the MCP interface.
- See `README.md` for the stdio launch command. `--repo` points to the checkout containing the decisions, not necessarily the checkout used to build the binary.

## Code formatting

- Write for the person reading the code, not for the shortest diff. Use blank lines between distinct steps inside functions: setup, validation, work, and return.
- Keep each operation and its error check together, then leave a blank line before the next step. Expand dense expressions and multiline literals when that makes them easier to scan.
- Give tests the same breathing room: separate setup, execution, and assertions with blank lines. Run `gofmt` on Go changes without removing intentional spacing.
