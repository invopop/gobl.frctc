# GOBL → French CTC

Conversion and **compliance validation** for the French Continuous Transaction
Control (CTC) e-invoicing reform, built on [GOBL](https://github.com/invopop/gobl).

## Scope

GOBL's `fr-ctc-*` addons own the **data model**: the French CTC extensions
(roles, reason/status/condition/action codes, billing modes, B2C categories),
their normalization, and the minimal rules that protect the integrity of those
extensions and document shapes.

This project owns **format compliance**: the business rules of the French CTC
specifications — the "Spécifications Externes" / XP Z12 annexes and the
EN16931 syntax binding — mapped closely to their Schematron. These are the
`BR-FR-*`, `BR-FR-CDV-*`, `G1.*`/`G2.*` and `MDT-*` rules that determine whether
a document would be accepted or rejected by the PPF / a PDP, and they produce
the detailed rejection feedback a sender needs.

The split mirrors the project philosophy: GOBL enforces *minimum complexity for
legal correctness*; converters own the *format* and are the compliance arbiter.

## Status

Early scaffolding. The validation rules have been migrated here from the GOBL
`fr-ctc` addons; XML conversion (Factur-X CII / CDAR) and profile selection are
still to come.

## Layout

- `frctc.go` — package entry point: `Validate` dispatches a GOBL document to the
  relevant flow rule sets.
- `flow2_*.go` — Flow 2 (domestic B2B clearance invoices).
- `flow6_*.go` — Flow 6 (Cycle de Vie / lifecycle status + payments).
- `flow10_*.go` — Flow 10 (e-reporting: B2C and cross-border B2B).
- `predicates.go` — shared validation predicates.

## License

[Apache 2.0](LICENSE).
