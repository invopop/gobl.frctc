package flow6

import (
	"slices"
	"strings"

	"github.com/invopop/gobl/catalogues/iso"
	"github.com/invopop/gobl/cbc"
	"github.com/invopop/gobl/org"
	"github.com/invopop/gobl/regimes/fr"
	"github.com/invopop/gobl/rules"
	"github.com/invopop/gobl/rules/is"
	"github.com/invopop/gobl/tax"
)

// extValue unwraps a tax.Extensions value whether the rules engine
// passed it by value or by pointer.
func extValue(v any) tax.Extensions {
	switch e := v.(type) {
	case tax.Extensions:
		return e
	case *tax.Extensions:
		if e == nil {
			return tax.Extensions{}
		}
		return *e
	}
	return tax.Extensions{}
}

func orgPartyRules() *rules.Set {
	return rules.For(new(org.Party),
		rules.Field("ext",
			rules.Assert("01", "party ext fr-ctc-flow6-role must be one of the UNCL 3035 subset: SE, BY, WK, DFH, AB, SR, DL, PE, PR, II, IV",
				is.Func("known fr-ctc-flow6-role", partyRoleKnown),
			),
		),
		rules.Field("identities",
			rules.Assert("02", "party identities SIRET and SIREN codes must be coherent (BR-FR-09/10)",
				is.Func("SIRET/SIREN coherent", identitiesSIRETSIRENCoherent),
			),
			rules.Assert("03", "party identities must not duplicate iso-scheme-id values (BR-FR-CO-10)",
				is.Func("unique iso-scheme-id", identitiesSchemesUnique),
			),
			rules.Each(
				rules.Field("ext",
					rules.Assert("04", "party identity ext iso-scheme-id is required (BR-FR-CO-10)",
						tax.ExtensionsRequire(iso.ExtKeySchemeID),
					),
					rules.Assert("05", "party identity ext iso-scheme-id must be one of the Flow 6 allowed schemes (BR-FR-CO-10)",
						tax.ExtensionsHasCodes(iso.ExtKeySchemeID, allowedFlow6IdentitySchemes...),
					),
				),
				rules.When(
					is.Func("scheme 0224 (private-id)", identitySchemeIsPrivate),
					rules.Field("code",
						rules.Assert("06", "party identity code for private-id (0224) must not exceed 100 characters (BR-FR-26)",
							is.Length(0, 100),
						),
						rules.Assert("07", "party identity code for private-id (0224) must contain only alphanumeric characters and +, -, _, / (BR-FR-24)",
							is.MatchesRegexp(sirenInboxFormatRegex),
						),
					),
				),
			),
		),
		rules.Field("inboxes",
			rules.Each(
				rules.Assert("08", "party inbox code format is invalid",
					is.Func("valid inbox", inboxCodeValid),
				),
			),
		),
	)
}

func partyRoleKnown(v any) bool {
	ext := extValue(v)
	role := ext.Get(ExtKeyRole)
	if role == "" {
		return true
	}
	return slices.Contains(allowedRoleCodes, role)
}

func identitiesSIRETSIRENCoherent(val any) bool {
	identities, ok := val.([]*org.Identity)
	if !ok || len(identities) == 0 {
		return true
	}
	var siret, siren *org.Identity
	for _, id := range identities {
		if id == nil {
			continue
		}
		if id.Type == fr.IdentityTypeSIRET {
			siret = id
		}
		if id.Type == fr.IdentityTypeSIREN {
			siren = id
		}
	}
	if siret != nil && siren != nil {
		siretCode := string(siret.Code)
		sirenCode := string(siren.Code)
		if len(siretCode) == 14 && len(sirenCode) == 9 {
			if !strings.HasPrefix(siretCode, sirenCode) {
				return false
			}
		}
	}
	return true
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

// identitySchemeIsPrivate reports whether the identity carries the
// private-id (0224) iso-scheme-id extension. Used to gate the
// 0224-specific length/format rules.
func identitySchemeIsPrivate(val any) bool {
	id, ok := val.(*org.Identity)
	return ok && id != nil && id.Ext.Get(iso.ExtKeySchemeID) == identitySchemeIDPrivate
}

func inboxCodeValid(val any) bool {
	inbox, ok := val.(*org.Inbox)
	if !ok || inbox == nil {
		return true
	}
	if inbox.Scheme != inboxSchemeSIREN {
		return true
	}
	code := string(inbox.Code)
	if code == "" {
		return true
	}
	if len(code) > 125 {
		return false
	}
	return sirenInboxFormatRegex.MatchString(code)
}
