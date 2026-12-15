# TokenHub

Gateway, billing, and provider-settlement vocabulary for the TokenHub admin domain.
This glossary holds domain terms only; implementation details belong in code or ADRs.

## Money and billing

**Billing Statement**:
A period-and-party snapshot of billable amounts for reconciliation (tenant side,
provider side, or expected margin). It is a reviewable document, not a payment
instrument.
_Avoid_: bill, report, settlement

**Chargeback**:
A per-cost-center, per-project allocation of actual usage cost for one billing period.
_Avoid_: invoice, allocation report

**Invoice**:
A per-cost-center period total assembled from chargebacks and awaiting confirmation.
_Avoid_: statement, bill

**Reconciliation Run**:
One execution that compares provider-reported amounts with TokenHub-recorded amounts
line by line, and can be locked, recalculated, and exported.
_Avoid_: statement, audit, settlement

**Settlement Amount**:
What TokenHub owes a provider for a period: the provider-reported amount minus the
platform commission.
_Avoid_: payout, revenue, margin

**Platform Commission**:
The share TokenHub retains from provider usage, configured per provider or model.
_Avoid_: fee, markup, margin

**Cost Center**:
The organizational unit that chargebacks and invoices are grouped by. It is distinct
from a team.
_Avoid_: department, team, account

**Display Currency**:
A presentation-only currency conversion for a statement; accounting stays in USD.
_Avoid_: billing currency, settlement currency

## Providers and approvals

**Provider Onboarding**:
The admin-side process of recording a provider, its resources, and its cooperation
status. In this phase providers do not sign in.
_Avoid_: signup, registration, self-service

**Price Change**:
A change to a provider resource or model price. It takes effect only after approval
and on its effective date.
_Avoid_: price update, repricing

**Approval Request**:
One record of a gated change: its trigger, before/after content, and the approver's
decision.
_Avoid_: ticket, review, task
