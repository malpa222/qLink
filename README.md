# qlink

[![CI](https://github.com/malpa222/qLink/actions/workflows/ci.yml/badge.svg)](https://github.com/malpa222/qLink/actions/workflows/ci.yml)
[![Lint: golangci-lint](https://img.shields.io/badge/lint-golangci--lint-00ADD8?style=flat-square&logo=go&logoColor=white)](https://golangci-lint.run/)
[![Release](https://img.shields.io/github/v/release/malpa222/qLink?style=flat-square)](https://github.com/malpa222/qLink/releases)
[![License](https://img.shields.io/badge/License-MIT-blue?style=flat-square)](LICENSE.md)

An architectural memory for your AI agents.

```
- You have your own workflow, so use it
- A common understanding layer for you and your robots
- Make them agents more predictable
```

Built with [Relate DB](https://relatedb.ai/)

## Installation

qlink is a local MCP server. Your harness starts it over stdio. With Node.js 20+
and npm, `npx` downloads the launcher and the matching binary and Relate library.
No global install, Go toolchain or marketplace account is needed.

**Before the first npm release**, use the [local build](#build-from-source)
or a [native archive](#native-archives). The commands below require
`@malpa222/qlink` to be published.

### Claude Code

Run from the repository root:

```sh
claude mcp add --scope local qlink -- npx -y @malpa222/qlink
```

### Codex

```sh
codex mcp add qlink -- npx -y @malpa222/qlink
```

This registers the server in your user configuration. To pin one project
instead, put the following in that trusted project's `.codex/config.toml`:

```toml
[mcp_servers.qlink]
command = "npx"
args = ["-y", "@malpa222/qlink", "--project", "/absolute/path/to/repo"]
```

### Cursor, Gemini CLI and other stdio clients

Merge this entry into `.cursor/mcp.json`, `.gemini/settings.json` or your
client's MCP configuration. For VS Code, use `.vscode/mcp.json` and change
`mcpServers` to `servers`.

```json
{
  "mcpServers": {
    "qlink": {
      "command": "npx",
      "args": ["-y", "@malpa222/qlink", "--project", "/absolute/path/to/repo"]
    }
  }
}
```

Replace the example path with your project root, **not** `docs/adr`. Omit
`--project` and the path if the harness starts the command in the project
root. On Windows, clients that cannot launch `npx.cmd` directly can use
`cmd` as the command and prepend `"/c", "npx"` to the arguments.

Reload the harness, approve `qlink` and ask it to call `list`. An empty list
is normal initially. Harnesses targeting the same project share `docs/adr`.
To pin a release, append `@X.Y.Z` to the npm package name.

### Native archives

Supported platforms: Linux (glibc) and macOS on x64 or ARM64, and Windows x64.
If you prefer not to use Node, download the matching `qlink-<os>-<arch>.tar.gz`
or `.zip` and `SHA256SUMS` from [GitHub Releases](https://github.com/malpa222/qLink/releases).
Verify the archive and extract it to a permanent directory. Keep the shared
library beside `qlink` (`qlink.exe` on Windows). Set the MCP command to the
absolute executable path and remove `-y` and the npm package name from the
arguments.

### Build from source

From the checkout with Go, a C compiler, Node.js, npm, `curl` and `jq`:

```sh
bash .github/package.sh "$(go env GOOS)-$(go env GOARCH)" build
```

On Windows use Git Bash, 7-Zip and MSYS2 with `mingw-w64-ucrt-x86_64-gcc`
and `mingw-w64-ucrt-x86_64-tools`. Set `MSYS_ROOT` to the MSYS2 installation.
The build tests both the native archive and a local install of the npm tarballs
in `dist/`. Filenames use Go platform names (`linux-amd64`, `linux-arm64`,
`darwin-amd64`, `darwin-arm64`, `windows-amd64`).

To try the npm launcher before publishing, run the following in a scratch
directory, substituting your checkout path and platform:

```sh
npm install --offline --no-save /path/to/qlink/dist/qlink.tgz /path/to/qlink/dist/qlink-linux-amd64.tgz
npx --offline -y @malpa222/qlink --help
```

To connect a harness before publication, use `node` as the command and
`["/absolute/path/to/scratch/node_modules/@malpa222/qlink/qlink.cjs", "--project", "/absolute/path/to/repo"]`
as its arguments. Alternatively, extract the native archive from `dist/` and
point your harness at the executable as described above.

### Publishing

A `vX.Y.Z` tag triggers `.github/workflows/ci.yml`. CI stamps the npm packages
with `X.Y.Z` at build time. After all five platforms pass, CI uploads native
archives and checksums to GitHub Releases. It runs `npm publish --access public`
for the five native packages first, then for `@malpa222/qlink` with exact-version
optional dependencies. Keep optional dependencies enabled.

The maintainer must control the `@malpa222` npm scope. For first publication,
set the GitHub Actions secret `NPM_TOKEN` to a short-lived granular token
authorized to create public packages in that scope and publish non-interactively.
The publish job uses Node 24, passes the secret to npm as `NODE_AUTH_TOKEN`
and has `id-token: write` for OIDC.
Afterwards configure [npm trusted publishing](https://docs.npmjs.com/trusted-publishers/)
for the launcher and each native package (`-darwin-arm64`, `-darwin-x64`,
`-linux-arm64`, `-linux-x64`, `-win32-x64`). Authorize GitHub Actions for
`malpa222/qLink`, workflow `ci.yml`, with direct `npm publish` allowed.
Remove the bootstrap secret once all six packages use OIDC.

## Available tools

| Tool   | Description                | MCP command                                        |
| ------ | -------------------------- | -------------------------------------------------- |
| add    | Create an ADR              | `add(title, context, decision, [tags], [related])` |
| list   | List recently changed ADRs | `list([limit])`                                    |
| read   | Read an ADR by exact name  | `read(name)`                                       |
| link   | Link one ADR to another    | `link(source, target, [type])`                     |
| unlink | Remove a directed link     | `unlink(source, target, [type])`                   |
| impact | Follow links in either direction | `impact(name, [limit])`                       |
| search | Search text, filter by tag | `search(phrase, [tags], [limit])`                  |

For `impact`, `limit` counts hops, not results. Omit it for direct links, use `2` to include links one step further, or `0` for all reachable links. Each link appears once in its original direction.

## Core philosophy

AI agents have a tendency of rediscovering some architectural decisions that can only be inferred from the code, but are never written anywhere. Since 
majority of the code is AI generated anyways, filled with stale comments, the old law `Garbage In, Garbage Out` becomes more relevant then ever.
Agents that need to infer stuff from your codebase are less predictable, and the inferring results may vary from model to model, which can also be 
problematic.

The goal of qlink is to give AI agents access to architectural memory that you can edit directly. Think of it like an
Obsidian Vault, shared by humans and robots.


### What it does

 - It allows you to stores architectural decisions in a queryable graph
 - It equips your agent with a solid grasp of the architecture of your project. Stop rediscovering the same problem over and over.
 - It saves time, money, and energy. Some questions reduce the speed and the token spend up to ~50% (see the _Benchmarks_ section).

### What it does not

 - You still need to make the decisions yourself
 - You are fully responsible for the state of your project's knowledge documentation
 - It's not a solution to all of your problems, it's just a graph database for agent memory.
 
## License

MIT
