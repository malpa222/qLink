# qLink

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

Linux / MacOS (x64 or ARM64)

```bash
curl -fsSL https://raw.githubusercontent.com/malpa222/qLink/main/install.sh -o install.sh
sh install.sh
```

Windows

```powershell
Invoke-WebRequest -UseBasicParsing https://raw.githubusercontent.com/malpa222/qLink/main/install.ps1 -OutFile install.ps1
& .\install.ps1
```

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

So the goal of OpenADR was to equip AI agents with an access to architectural memory layer, which can be freely edited by you, human. Think of it like an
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
