[![CI](https://github.com/malpa222/qLink/actions/workflows/ci.yml/badge.svg)](https://github.com/malpa222/qLink/actions/workflows/ci.yml)
[![Lint: golangci-lint](https://img.shields.io/badge/lint-golangci--lint-00ADD8?style=flat-square&logo=go&logoColor=white)](https://golangci-lint.run/)
[![Release](https://img.shields.io/github/v/release/malpa222/qLink?style=flat-square)](https://github.com/malpa222/qLink/releases)
[![License](https://img.shields.io/badge/License-MIT-blue?style=flat-square)](LICENSE.md)

**qLink - The memory that makes your agents noticeably better**

Architecture is never a collection of isolated choices. So gift your AI agents with a searchable, retrievable and manageable context for your project. Your agents will perform up to 50%* 
better. 

Use it to figure out what decisions made the module look the way it looks, why a Rust rewrite might not be the best choice and who made the decision to store refresh tokens in Redis. 

```
-> One, shared understanding of your codebase - Don't Repeat Yourself
-> Discreet - its there to help you, not to force you into a framework
-> Straightforward - the MCP surface only exposes what's needed
-> Discoverable - make the agents know the context of the module
```

Built with [Relate DB](https://relatedb.ai/)

\* _based on my trust-me-bro benchmarks_

## Why use _qLink_?

LLMs, by their nature are stateless machines. The code they interact with is their context. However, some decisions, that might seem obvious to _you_ or _me_, are completely beyond their
understanding, if the evidence is buried deep in git's history and session transcripts. With _qlink_, I tried to bridge the gap between implicit developer knowledge, and AI agents.

## Features

 - **Architectural memory** — Record what you decided, why you decided it,
  and what consequences are you willing to endure.

 - **Context on demand** — Let your agents know which decisions govern the modules
 they are working on. 

 - **Scopes** — Associate decisions with specific parts of your codebase.
 Clear scope [means](https://www.trychroma.com/research/context-rot) better understanding.

 - **Impact analysis** — Decisions are linked together, so you might want to know what's at stake before
 commiting to something/

 - **Human-readable, git-friendly** — Everything lives in Markdown.

 - **Agent agnostic** — Claude Code, Codex, OpenCode, Cursor and many more; what you use does not matter.

### Why not _openspec_?

While openspec has it's time and place, I think its workflow became too heavy for what I wanted to do. It really insisted on doing things the _openspec_ way, and the specifications easily
drifted apart from the actual code. Instead, _qlink_ is not there to alter your workflow (don't worry, you can stil _slop out_ features with lightning speed). Its a tool, your agents will
use to investigate, and find out what governs the modules they are about to change. Its a tool that you should use to make your future self less annoyed with spelling out the same decisions
to clueless agents.

## Quickstart

### Claude Code

```sh
claude mcp add qlink -- npx -y @malpa222/qlink
```

### Codex

```sh
codex mcp add qlink -- npx -y @malpa222/qlink
```

### mcp.json

```json
{
  "mcpServers": {
    "qlink": {
      "command": "npx",
      "args": ["-y", "@malpa222/qlink" ]
    }
  }
}
```

### Configuration

### Scopes

Define which parts of your codebase a decision applies to in `qlink.yaml`.

```yaml
scopes:
  frontend:
    description: Web application
    patterns:
      - apps/web/**

  payments:
    description: Payment processing and billing
    patterns:
      - services/payments/**
      - internal/billing/**

  infrastructure:
    description: Infrastructure and deployment
    patterns:
      - terraform/**
      - .github/workflows/**
```
 
## License

MIT
