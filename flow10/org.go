package flow10

import (
	"slices"

	"github.com/invopop/gobl/catalogues/iso"
	"github.com/invopop/gobl/cbc"
	"github.com/invopop/gobl/org"
	"github.com/invopop/gobl/regimes/fr"
	"github.com/invopop/gobl/rules"
	"github.com/invopop/gobl/rules/is"
	"github.com/invopop/gobl/tax"
)

// Identity scheme constants used by Flow 10 reporting.
const (
	// identitySchemeIDSIREN is the ISO scheme ID for SIREN identities.
	identitySchemeIDSIREN = "0002"
	// identitySchemeIDSIRET is the ISO scheme ID for SIRET identities.
	identitySchemeIDSIRET = "0009"
	// identitySchemeIDEUVAT is the ISO scheme ID for EU (non-French)
	// intra-community VAT.
	identitySchemeIDEUVAT = "0223"
	// identitySchemeIDNonEU is the ISO scheme ID for non-EU party
	// identifiers.
	identitySchemeIDNonEU = "0227"
	// identitySchemeIDRIDET is the ISO scheme ID for New Caledonia
	// RIDET.
	identitySchemeIDRIDET = "0228"
	// identitySchemeIDTAHITI is the ISO scheme ID for French Polynesia
	// TAHITI.
	identitySchemeIDTAHITI = "0229"
)

// allowedPartySchemeIDs lists the scheme IDs permitted for the legal
// identity of a Flow 10 B2B party (supplier or customer), per G2.19.
var allowedPartySchemeIDs = []string{
	identitySchemeIDSIREN,
	identitySchemeIDEUVAT,
	identitySchemeIDNonEU,
	identitySchemeIDRIDET,
	identitySchemeIDTAHITI,
}

// schemeIDsRequiringVAT are the scheme IDs for which party.TaxID must
// also be present (G2.33): SIREN (French) and EU non-French VAT.
var schemeIDsRequiringVAT = []string{
	identitySchemeIDSIREN,
	identitySchemeIDEUVAT,
}

func partyLegalSchemeID(party *org.Party) string {
	if party == nil {
		return ""
	}
	var fallback string
	for _, id := range party.Identities {
		if id == nil || id.Ext.IsZero() {
			continue
		}
		scheme := id.Ext.Get(iso.ExtKeySchemeID).String()
		if scheme == "" {
			continue
		}
		if id.Scope == org.IdentityScopeLegal {
			return scheme
		}
		if fallback == "" && slices.Contains(allowedPartySchemeIDs, scheme) {
			fallback = scheme
		}
	}
	return fallback
}

// partyHasSIREN reports whether the party carries a SIREN-scheme
// (0002) identity.
func partyHasSIREN(v any) bool {
	party, ok := v.(*org.Party)
	if !ok || party == nil {
		return false
	}
	for _, id := range party.Identities {
		if id == nil {
			continue
		}
		if id.Type == fr.IdentityTypeSIREN {
			return true
		}
		if !id.Ext.IsZero() && id.Ext.Get(iso.ExtKeySchemeID).String() == identitySchemeIDSIREN {
			return true
		}
	}
	return false
}

func partyHasAllowedLegalScheme(v any) bool {
	party, ok := v.(*org.Party)
	if !ok || party == nil {
		return false
	}
	return slices.Contains(allowedPartySchemeIDs, partyLegalSchemeID(party))
}

func partyHasTaxIDWhenRequired(v any) bool {
	party, ok := v.(*org.Party)
	if !ok || party == nil {
		return true
	}
	scheme := partyLegalSchemeID(party)
	if !slices.Contains(schemeIDsRequiringVAT, scheme) {
		return true
	}
	return party.TaxID != nil && party.TaxID.Code != ""
}

func partyHasVATCode(p *org.Party) bool {
	return p != nil && p.TaxID != nil && p.TaxID.Code != ""
}

func orgPartyRules() *rules.Set {
	return rules.For(new(org.Party),
		rules.Field("identities",
			rules.Assert("01", "party identities must not duplicate iso-scheme-id values (BR-FR-CO-10)",
				is.Func("unique iso-scheme-id", identitiesSchemesUnique),
			),
			rules.Each(
				rules.Field("ext",
					rules.Assert("02", "party identity ext iso-scheme-id is required (BR-FR-CO-10)",
						tax.ExtensionsRequire(iso.ExtKeySchemeID),
					),
				),
			),
		),
	)
}

// identitiesSchemesUnique reports whether the slice contains at most
// one identity per iso-scheme-id value. Empty extensions are ignored
// (the per-identity rule covers them).
func identitiesSchemesUnique(val any) bool {
	identities, ok := val.([]*org.Identity)
	if !ok || len(identities) == 0 {
		return true
	}
	seen := make(map[cbc.Code]bool, len(identities))
	for _, id := range identities {
		if id == nil {
			continue
		}
		schemeID := id.Ext.Get(iso.ExtKeySchemeID)
		if schemeID == cbc.CodeEmpty {
			continue
		}
		if seen[schemeID] {
			return false
		}
		seen[schemeID] = true
	}
	return true
}
