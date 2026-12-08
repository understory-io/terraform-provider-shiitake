---
type: Decision
title: An undeclared registration block is not sent
description: shiitake_slice sends clickhouse, trigger and ports only when the configuration declares them, and refreshes only declared blocks, so a slice that declares nothing plans no diff.
resource: https://github.com/understory-io/terraform-provider-shiitake/blob/main/internal/provider/slice_clickhouse.go
tags: [decision, registration, clickhouse]
status: draft
generated: { by: claude-code/claude-opus-5-5, at: 2026-12-08T23:00:00Z }
---

# Context

shiitake-server's `SliceSpec` gained `clickhouse` (shiitake#167): the storage the server
provisions for a slice, as `shiitake generate` writes it into `.shiitake/registration.json`.
The server treats an unset field as "keep what is stored", not as a removal. Every slice
already registered through this provider has no `clickhouse` in its configuration, and some
will gain one on the server through other paths before their configuration catches up.

# Decision

- `clickhouse` is an optional nested attribute with the field names of `registration.json`,
  so a caller passes the decoded block through without renaming.
- Left out, nothing is sent. Removing the block stops declaring it and does not remove the
  storage.
- `Read` refreshes the block only when the state already holds one. Refreshing an undeclared
  block would show a diff that no apply can clear, because the provider never sends it.
- `trigger` and `ports` follow the same rules. `ports` is a set, because the server stores
  ports sorted by ref. `ports = []` declares that the slice produces none; the server reads
  that back as unset, so `Read` turns an unset `ports` back into an empty set once ports are
  declared.

# Consequences

- A plan against an existing slice whose configuration declares nothing shows no diff, and
  registers nothing.
- Drift in a declared block is detected; drift in an undeclared one is not, by design.
- After `terraform import`, a configured `clickhouse` block plans as an addition once, and
  that apply re-registers the slice.
