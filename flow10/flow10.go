// Package flow10 holds the French CTC Flow 10 (e-reporting) compliance
// rules, migrated from the GOBL fr-ctc-flow10 addon. They mirror the
// e-reporting business rules (G1.*/G2.*) a converter's Schematron
// enforces on B2C and cross-border B2B invoices and payment receipts.
package flow10

import "github.com/invopop/gobl/rules"

// Rules returns the Flow 10 rule sets for invoices, payments and parties.
func Rules() []*rules.Set {
	return []*rules.Set{
		billInvoiceRules(),
		billPaymentRules(),
		orgPartyRules(),
	}
}
