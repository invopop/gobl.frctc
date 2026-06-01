// Package flow2 holds the French CTC Flow 2 (domestic B2B clearance)
// compliance rules, migrated from the GOBL fr-ctc-flow2 addon. They
// mirror the "Spécifications Externes" / EN16931 CIUS-FR format rules
// (BR-FR-*) that a converter's Schematron enforces.
package flow2

import "github.com/invopop/gobl/rules"

// Rules returns the Flow 2 rule sets for invoices and their parties.
func Rules() []*rules.Set {
	return []*rules.Set{
		billInvoiceRules(),
		orgPartyRules(),
		orgIdentityRules(),
		orgInboxRules(),
		orgItemRules(),
	}
}
