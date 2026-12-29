---
type: ADR
created_at: 1798560992
modified_at: 1798560992
name: delegate-markdown-persistence-to-relate
status: accepted
tags:
  - persistence
  - markdown
  - relate
EXTENDS:
  - "[[ADR/qlink-architecture-baseline]]"
---

Delegate Markdown persistence to Relate

## context

People need to edit ADRs as Markdown while agents query the same decisions and links as a graph. A separate file store would require qlink to import existing records and reconcile file edits with graph writes.

## decision

Use Relate’s Markdown directory store under docs/adr. Write records and relationships through graph queries and let Relate serialize them. Keep the title, context, decision and consequences in the body. Keep structured metadata such as status, tags and scope names in frontmatter.

## consequences

Qlink avoids maintaining a second serializer and synchronization process. Relate’s Markdown conventions become part of the project’s storage format. When adding a property, decide where it belongs and verify that it survives reopening the store.
