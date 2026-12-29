---
type: ADR
created_at: 1798560993
modified_at: 1798560993
name: distribute-native-bundles-through-a-thin-npm-launcher
status: accepted
tags:
  - distribution
  - npm
  - relate
EXTENDS:
  - "[[ADR/qlink-architecture-baseline]]"
---

Distribute native bundles through a thin npm launcher

## context

An MCP client should be able to launch qlink with one command. The Go executable needs a compatible Relate shared library, and the library and its loading rules vary by platform.

## decision

Package the executable and matching Relate library together for each supported platform. Ship that bundle as a standalone archive and as a platform-specific npm package. The npm launcher selects the native package and starts the executable with inherited standard streams.

## consequences

Users can launch qlink through npx without installing Relate separately. Standalone archives work without Node.js. Releases must keep the launcher and native packages at matching versions and verify library loading on each platform.
