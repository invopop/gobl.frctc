// Package flow6 holds the French CTC Flow 6 (Cycle de Vie / lifecycle)
// compliance rules, migrated from the GOBL fr-ctc-flow6 addon. They
// mirror the CDAR business rules (BR-FR-CDV-*) a converter's Schematron
// enforces on status and payment lifecycle messages.
package flow6

import "github.com/invopop/gobl/rules"

// Rules returns the Flow 6 rule sets for statuses, payments, reasons,
// actions and their parties.
func Rules() []*rules.Set {
	return []*rules.Set{
		billStatusRules(),
		billPaymentRules(),
		billReasonRules(),
		billActionRules(),
		orgPartyRules(),
	}
}
