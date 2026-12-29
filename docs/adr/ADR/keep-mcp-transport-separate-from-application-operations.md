---
type: ADR
created_at: 1798560993
modified_at: 1798560993
name: keep-mcp-transport-separate-from-application-operations
status: accepted
tags:
  - architecture
  - mcp
EXTENDS:
  - "[[ADR/qlink-architecture-baseline]]"
---

Keep MCP transport separate from application operations

## context

An operation such as searching ADRs has to work with graph data. Registering it with an MCP server also involves protocol schemas, callbacks and response handling. Putting both responsibilities in the same package would make the operation depend on the MCP SDK.

## decision

Keep tool registration and protocol handling in internal/mcp. Give each operation a sibling package that owns its inputs, results, application rules and queries. Call those operations through ordinary Go functions.

## consequences

Callers can reuse operations and test them without starting an MCP session. The central registration code grows with the tool set. Changes to tool contracts need tests at the MCP boundary as well as tests of the operation itself.
