package flow6

import (
	"regexp"

	ctc6 "github.com/invopop/gobl/addons/fr/ctc/flow6"
	"github.com/invopop/gobl/cbc"
)

// Extension keys and controlled-vocabulary code lists used by the Flow 6
// validation rules. The keys and the CDAR Condition/Role code constants
// are aliased from the GOBL fr-ctc-flow6 addon so they stay canonical
// (and so the addon's extension registration is in scope for
// tax.ExtensionHasValidCode). The unexported code-list slices are
// re-declared here from the specification.

const (
	ExtKeyRole      = ctc6.ExtKeyRole
	ExtKeyReason    = ctc6.ExtKeyReason
	ExtKeyStatus    = ctc6.ExtKeyStatus
	ExtKeyAction    = ctc6.ExtKeyAction
	ExtKeyCondition = ctc6.ExtKeyCondition

	// Role codes referenced directly by the rules.
	RolePlatform = ctc6.RolePlatform
	RolePPF      = ctc6.RolePPF
)

const (
	identitySchemeIDSIREN   = "0002"
	identitySchemeIDPrivate = "0224"

	inboxSchemeSIREN cbc.Code = "0225"
)

// sirenInboxFormatRegex enforces the alphanumeric + `-+_/` format shared
// by SIREN-scope inboxes and private-id identity codes.
var sirenInboxFormatRegex = regexp.MustCompile(`^[A-Za-z0-9+\-_/]+$`)

// statusProcessCodes — ProcessConditionCodes (MDT-9) valid on bill.Status.
var statusProcessCodes = []cbc.Code{
	"200", "201", "202", "203", "204", "205",
	"206", "207", "208", "209", "210", "213",
}

// paymentProcessCodes — ProcessConditionCodes valid on bill.Payment.
var paymentProcessCodes = []cbc.Code{"211", "212"}

// statusConditionCodes — CharacteristicTypeCodes (MDT-207) valid on a
// bill.Reason under bill.Status.
var statusConditionCodes = []cbc.Code{
	ctc6.ConditionBankDetailsUpdate, ctc6.ConditionInvalidData,
	ctc6.ConditionExpectedData, ctc6.ConditionReplacementData,
	ctc6.ConditionAmountApprovedHT, ctc6.ConditionAmountApprovedTTC,
	ctc6.ConditionAmountRejectedHT, ctc6.ConditionAmountRejectedTTC,
	ctc6.ConditionDiscount, ctc6.ConditionRebate, ctc6.ConditionReduction,
}

// paymentConditionCodes — CharacteristicTypeCodes valid on bill.Payment.
var paymentConditionCodes = []cbc.Code{
	ctc6.ConditionAmountReceived,  // MEN
	ctc6.ConditionAmountPaid,      // MPA
	ctc6.ConditionAmountRemaining, // RAP
}

// allowedFlow6IdentitySchemes — the ICD 6523 subset CDAR accepts on Flow 6
// party identities (STC 0231 is intentionally absent).
var allowedFlow6IdentitySchemes = []cbc.Code{
	"0002", "0009", "0223", "0224", "0226", "0227", "0228", "0229", "0238",
}

// allowedRoleCodes — the UNCL 3035 subset the fr-ctc-flow6-role ext accepts.
var allowedRoleCodes = []cbc.Code{
	ctc6.RoleSeller, ctc6.RoleBuyer, ctc6.RolePlatform, ctc6.RolePPF,
	ctc6.RoleBuyerAgent, ctc6.RoleSellerAgent, ctc6.RoleFactor,
	ctc6.RolePayee, ctc6.RolePayer, ctc6.RoleIssuer, ctc6.RoleInvoicee,
}
