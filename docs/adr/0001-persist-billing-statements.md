# Persist billing statements with a minimal state machine

Statements are currently computed on demand and never stored (`billing_statements.go`),
while `invoices` and `chargebacks` are regenerated from usage by deleting and recreating
the period (`store_usage.go:72`). Finance therefore has no stable document number, no
history, and no way to prove what was reviewed. We will persist `billing_statements`
with row snapshots, a sequence number, a unique key on (period, side, customer), a
server-side exchange-rate snapshot, and only three states: `draft`, `issued`, `void`.
Issuing locks the document; correcting it requires void plus reissue.

## Considered Options

- **Preview-only, keep reconciliation runs as the record of truth** — rejected: no
  auditable statement identity, and regeneration erases prior output.
- **Full document workflow with supplier confirmation and disputes** — deferred until a
  supplier portal exists; nobody could act on those states today.

## Consequences

- A schema migration and a new admin surface (list, detail, issue, void, export).
- Period regeneration must stop being destructive for issued documents, or statements
  must reference immutable snapshots rather than live rows.
