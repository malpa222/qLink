---
type: ADR
created_at: 1798560992
modified_at: 1798560992
name: let-consumers-interpret-scope-patterns
status: accepted
tags:
  - scopes
  - configuration
  - agents
EXTENDS:
  - "[[ADR/qlink-architecture-baseline]]"
---

Let consumers interpret scope patterns

## context

An ADR can govern several directories, and a directory can move without changing the decision. Copying paths into every affected ADR makes a repository move a documentation migration. Resolving paths inside qlink would also require it to define matching rules for every consumer.

## decision

Define named scopes and their patterns in the project’s qlink.yaml. Store only scope names on ADRs. Qlink exposes the definitions, checks scope names on add and search, and filters by exact name. The agent or shell decides which patterns apply to a file.

## consequences

A directory move can be handled in one configuration entry. Renaming a scope still requires updating references. Consumers may disagree about a pattern, so a scope search alone cannot establish every decision that governs a file.
