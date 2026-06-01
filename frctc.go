// Package frctc provides French CTC (Continuous Transaction Control)
// format-compliance validation for GOBL documents.
//
// GOBL's fr-ctc-* addons own the data model — the French CTC extensions
// and their normalization — and validate only the integrity of those
// extensions and document shapes. This package owns the *format*
// compliance: the business rules of the "Spécifications Externes" / XP
// Z12 annexes and the EN16931 binding, mapped closely to their
// Schematron (the BR-FR-*, BR-FR-CDV-*, G1.*/G2.* rules). It is the
// compliance arbiter and the source of detailed rejection feedback.
//
// Documents are expected to have been normalized by the GOBL addons
// already (so the extensions this package reads are populated).
package frctc

import (
	"errors"

	flow10rules "github.com/invopop/gobl.frctc/flow10"
	flow2rules "github.com/invopop/gobl.frctc/flow2"
	flow6rules "github.com/invopop/gobl.frctc/flow6"
	"github.com/invopop/gobl/bill"
	"github.com/invopop/gobl/l10n"
	"github.com/invopop/gobl/org"
	"github.com/invopop/gobl/regimes/fr"
	"github.com/invopop/gobl/rules"
)

// Validate runs the relevant French CTC compliance rule sets against a
// GOBL document (bill.Invoice, bill.Status or bill.Payment), selecting
// the flow the same way the fr-ctc meta-addon does. It returns the
// combined faults, or nil when the document satisfies the rules.
//
// NOTE: this currently runs the document-level rule sets. Recursion
// into nested parties/identities (for the org-level rule sets) and
// global-registry wiring are still to be added.
func Validate(doc any) error {
	var sets []*rules.Set
	switch obj := doc.(type) {
	case *bill.Invoice:
		sets = invoiceRuleSets(obj)
	case *bill.Status:
		sets = flow6rules.Rules()
	case *bill.Payment:
		sets = paymentRuleSets(obj)
	default:
		return nil
	}
	var errs []error
	for _, s := range sets {
		if fs := s.Validate(doc); fs != nil {
			errs = append(errs, fs)
		}
	}
	return errors.Join(errs...)
}

func invoiceRuleSets(inv *bill.Invoice) []*rules.Set {
	if partyIsFrench(inv.Supplier) && partyIsFrench(inv.Customer) {
		return flow2rules.Rules()
	}
	return flow10rules.Rules()
}

func paymentRuleSets(pmt *bill.Payment) []*rules.Set {
	if pmt != nil &&
		(pmt.Type == bill.PaymentTypeAdvice || pmt.Type == bill.PaymentTypeReceipt) &&
		partyIsFrench(pmt.Supplier) && partyIsFrench(pmt.Customer) {
		return flow6rules.Rules()
	}
	return flow10rules.Rules()
}

// partyIsFrench mirrors the fr-ctc meta-addon helper: a SIREN identity
// or a French TaxID marks a party as French.
func partyIsFrench(party *org.Party) bool {
	if party == nil {
		return false
	}
	if party.TaxID != nil && l10n.Code(party.TaxID.Country) == l10n.FR {
		return true
	}
	for _, id := range party.Identities {
		if id == nil {
			continue
		}
		if id.Type == fr.IdentityTypeSIREN {
			return true
		}
		if !id.Ext.IsZero() && id.Ext.Get("iso-scheme-id").String() == "0002" {
			return true
		}
	}
	return false
}
