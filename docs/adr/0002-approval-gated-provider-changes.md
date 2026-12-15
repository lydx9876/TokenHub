# Gate provider listing and price changes behind approvals

Provider models already require a confirmed upstream price before a route may be
published (`catalog_model_policy.go:151`), but price changes are a direct PATCH with an
audit entry only (`provider_models.go:191`), and the approval engine covers just API-key,
quota, model-access, budget, and invoice triggers (`admin_notifications_http.go:190`).
A price change silently moves settlement amounts, so it needs the same control as other
money-affecting changes. We will add approval triggers for resource create/update, model
publish, and price change; a price change opens an Approval Request carrying before/after
content and an effective date, applies only after approval, and cannot be approved by its
requester.

## Considered Options

- **Audit-only, keep direct PATCH** — rejected: the record explains what happened but
  cannot prevent it, and the audit report explicitly lists this as missing control.
- **Approval for every provider write, including health and key rotation** — rejected:
  operational traffic would stall behind approvals for no risk reduction.

## Consequences

- The admin price-change API changes semantics: callers now create a request instead of
  patching immediately. Update internal callers and tests together.
- Approval payloads gain before/after snapshots; the audit UI must render them, not just
  store them.
- Effective dates must align with rate cards, which already reject retroactive prices
  (`metering_http.go:112`).
