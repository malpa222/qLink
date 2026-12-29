---
type: ADR
created_at: 1797457330
modified_at: 1797457330
name: qlink-architecture-baseline
tags:
  - baseline
  - architecture
  - mcp
  - relate
---

qlink architecture baseline

## context

Code shows how qlink works today but rarely explains why a design was chosen. Contributors and AI agents need to consult the same decisions, edit them directly, and trace which other decisions a change may affect. This should work locally without running a separate database service.

## decision

Use qlink itself to record architectural decisions for this repository. Run qlink as a Go MCP server over stdio, scoped to the working directory or the directory selected by --project. Store decisions and directed links in an embedded Relate graph under docs/adr. Markdown snapshots keep the title, context, and decision readable and editable, while full-text search, tags, and link traversal let agents find relevant decisions and follow their impact. Use this record as the starting point for later decisions that change the baseline. This repository ignores docs/adr in Git, so a fresh clone does not include this decision history.
