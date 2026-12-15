# Settlement amount is provider amount minus platform commission

Reconciliation currently computes provider-reported amounts, TokenHub-recorded amounts,
and their difference (`reconciliation/engine.go:65`), with no notion of what TokenHub
earns. Statements also label themselves as review-only. We will define the Settlement
Amount as provider-reported amount minus Platform Commission, with the commission
configured per provider or model and snapshotted onto each reconciliation run. Taxes and
currency conversion stay out of the settlement amount: display currency remains
presentation-only, and documents must state that tax is excluded.

## Considered Options

- **Pass-through, provider amount only** — rejected: the gateway has no recorded revenue,
  and margin cannot be reconciled against anything.
- **Commission plus tax plus FX in one formula** — deferred: requires tax tables and a
  rate source; the browser-only manual rate is not an accounting input.

## Consequences

- Commission configuration becomes a prerequisite for settlement documents; runs without
  it must be marked incomplete rather than silently treated as zero.
- Existing reconciliation comparisons stay valid, but their totals no longer equal the
  settlement amount; reports must name both.
