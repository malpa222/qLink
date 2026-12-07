# open-adr

A CLI for architecture decision records. Markdown files in `docs/adr/` are the source of truth. The local Relate graph stores a node with the filename and title of each record created by `add`. It does not import existing files or track manual edits.

## Build

Install Go 1.23 or later and a C compiler. Download the `relate-ffi` archive for your platform from [Relate v1.5.0](https://github.com/relatedb/relate/releases/tag/v1.5.0) and extract it. On Linux, with `RELATE_FFI_DIR` set to the absolute path of the directory containing `librelate_ffi.so`:

```sh
CGO_ENABLED=1 CGO_LDFLAGS="-L${RELATE_FFI_DIR}" go build -o open-adr .
export LD_LIBRARY_PATH="${RELATE_FFI_DIR}${LD_LIBRARY_PATH:+:${LD_LIBRARY_PATH}}"
```

On macOS, use `DYLD_LIBRARY_PATH` instead of `LD_LIBRARY_PATH` to find `librelate_ffi.dylib`.

## Use

Run in the project where you want to keep ADRs:

```sh
open-adr init
open-adr add "Choose a job queue"
```

`init` creates `docs/adr/` and its embedded graph, `.open-adr.rl`. No database server is required. Commit the Markdown records, not the local graph files. To inspect the graph with the separate Relate CLI:

```sh
relate -d docs/adr/.open-adr.rl 'MATCH (adr:ADR) RETURN adr.filename, adr.title'
```
