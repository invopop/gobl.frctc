package flow6

import (
	"fmt"

	"github.com/invopop/gobl/bill"
	"github.com/invopop/gobl/catalogues/iso"
	"github.com/invopop/gobl/cbc"
	"github.com/invopop/gobl/org"
	"github.com/invopop/gobl/rules"
	"github.com/invopop/gobl/rules/is"
	"github.com/invopop/gobl/tax"
)

// partyHasInboxWhenRequired enforces BR-FR-CDV-08: a party whose role
// is not WK (dematerialisation platform / operator) and not DFH
// (PPF) must carry a URIID (electronic inbox).
func partyHasInboxWhenRequired(v any) bool {
	p, ok := v.(*org.Party)
	if !ok || p == nil {
		return true
	}
	role := p.Ext.Get(ExtKeyRole)
	if role == RolePlatform || role == RolePPF {
		return true
	}
	for _, ib := range p.Inboxes {
		if ib != nil && ib.Code != "" {
			return true
		}
	}
	return false
}

func billStatusRules() *rules.Set {
	return rules.For(new(bill.Status),
		rules.Field("type",
			rules.Assert("01", "status type must be one of: response, update",
				is.In(bill.StatusTypeResponse, bill.StatusTypeUpdate),
			),
		),
		rules.Field("ext",
			rules.Assert("02", "status ext fr-ctc-flow6-status must be a Status-applicable ProcessConditionCode (200-210 or 213); codes 211, 212 belong on bill.Payment",
				tax.ExtensionsHasCodes(ExtKeyStatus, statusProcessCodes...),
			),
		),
		rules.Field("supplier",
			rules.Assert("03", "status supplier is required (BR-FR-CDV-13)",
				is.Present,
			),
			rules.Assert("04", "status supplier must have an inbox when its role is not WK or DFH (BR-FR-CDV-08)",
				is.Func("supplier has inbox unless WK/DFH", partyHasInboxWhenRequired),
			),
			rules.Field("ext",
				rules.Assert("05", fmt.Sprintf("status supplier ext %s is required (BR-FR-CDV-CL-03)", ExtKeyRole),
					tax.ExtensionsRequire(ExtKeyRole),
				),
			),
			rules.Field("identities",
				rules.Assert("06", "status supplier must have an identity with ISO/IEC 6523 scheme 0002 (SIREN)",
					org.IdentitiesExtensionIn(iso.ExtKeySchemeID, identitySchemeIDSIREN),
				),
			),
		),
		rules.Field("customer",
			rules.Assert("07", "status customer is required (BR-FR-CDV-CL-04)",
				is.Present,
			),
			rules.Assert("08", "status customer must have an inbox when its role is not WK or DFH (BR-FR-CDV-08)",
				is.Func("customer has inbox unless WK/DFH", partyHasInboxWhenRequired),
			),
			rules.Field("ext",
				rules.Assert("09", fmt.Sprintf("status customer ext %s is required (BR-FR-CDV-CL-04)", ExtKeyRole),
					tax.ExtensionsRequire(ExtKeyRole),
				),
			),
			rules.Field("identities",
				rules.Assert("10", "status customer must have at least one identity with an iso-scheme-id in the Flow 6 allow-list; STC 0231 is a Flow 2 invoice concept",
					org.IdentitiesExtensionIn(iso.ExtKeySchemeID, allowedFlow6IdentitySchemes...),
				),
			),
		),
		rules.Field("lines",
			rules.Assert("11", "status lines must contain exactly one entry",
				is.Present, is.Length(1, 1),
			),
			rules.Each(
				rules.Field("doc",
					rules.Assert("12", "status line doc is required (BR-FR-CDV-10)",
						is.Present,
					),
					rules.Field("code",
						rules.Assert("13", "status line doc code is required (BR-FR-CDV-10)",
							is.Present,
						),
					),
					rules.Field("issue_date",
						rules.Assert("14", "status line doc issue_date is required (BR-FR-CDV-11)",
							is.Present,
						),
					),
				),
				rules.Field("key",
					rules.Assert("15", "status line key must be a recognised Flow 6 event",
						is.In(
							bill.StatusLineIssued, bill.StatusLineAcknowledged,
							bill.StatusLineProcessing, bill.StatusLineAccepted,
							bill.StatusLineQuerying, bill.StatusLineRejected,
							bill.StatusLineError,
						),
					),
				),
				rules.When(
					bill.StatusLineKeyIn(bill.StatusLineRejected, bill.StatusLineQuerying, bill.StatusLineError),
					rules.Field("reasons",
						rules.Assert("16", "status line reasons require at least one entry when key is rejected, querying or error (BR-FR-CDV-14)",
							is.Present,
						),
					),
				),
				// Each Reason's CDAR ReasonCode must be in the allow-list
				// for the line's ProcessConditionCode (the
				// line.Ext[ExtKeyStatus] value derived by
				// normalizeStatusLine).
				rules.When(
					lineHasStatusCode("200"),
					rules.Field("reasons",
						rules.Each(
							rules.Field("ext",
								rules.Assert("17", "status line reason ext fr-ctc-flow6-reason for status code 200 (Déposée — transmission rejection) must be NON_TRANSMISE (BR-FR-CDV-CL-09)",
									tax.ExtensionsHasCodes(ExtKeyReason, "NON_TRANSMISE"),
								),
							),
						),
					),
				),
				rules.When(
					lineHasStatusCode("206"),
					rules.Field("reasons",
						rules.Each(
							rules.Field("ext",
								rules.Assert("18", "status line reason ext fr-ctc-flow6-reason for status code 206 (Approuvée partiellement) must be one of AUTRE, CMD_ERR, SIRET_ERR, CODE_ROUTAGE_ERR, REF_CT_ABSENT, REF_ERR, PU_ERR, REM_ERR, QTE_ERR, ART_ERR, MODPAI_ERR, QUALITE_ERR, LIVR_INCOMP (BR-FR-CDV-CL-09)",
									tax.ExtensionsHasCodes(ExtKeyReason,
										"AUTRE", "CMD_ERR", "SIRET_ERR", "CODE_ROUTAGE_ERR",
										"REF_CT_ABSENT", "REF_ERR", "PU_ERR", "REM_ERR", "QTE_ERR",
										"ART_ERR", "MODPAI_ERR", "QUALITE_ERR", "LIVR_INCOMP",
									),
								),
							),
						),
					),
				),
				rules.When(
					lineHasStatusCode("207"),
					rules.Field("reasons",
						rules.Each(
							rules.Field("ext",
								rules.Assert("19", "status line reason ext fr-ctc-flow6-reason for status code 207 (En litige) must be one of AUTRE, COORD_BANC_ERR, TX_TVA_ERR, MONTANTTOTAL_ERR, CALCUL_ERR, NON_CONFORME, DOUBLON, DEST_ERR, TRANSAC_INC, EMMET_INC, CONTRAT_TERM, DOUBLE_FACT, CMD_ERR, ADR_ERR, SIRET_ERR, CODE_ROUTAGE_ERR, REF_CT_ABSENT, REF_ERR, PU_ERR, REM_ERR, QTE_ERR, ART_ERR, MODPAI_ERR, QUALITE_ERR, LIVR_INCOMP (BR-FR-CDV-CL-09)",
									tax.ExtensionsHasCodes(ExtKeyReason,
										"AUTRE", "COORD_BANC_ERR", "TX_TVA_ERR", "MONTANTTOTAL_ERR",
										"CALCUL_ERR", "NON_CONFORME", "DOUBLON", "DEST_ERR",
										"TRANSAC_INC", "EMMET_INC", "CONTRAT_TERM", "DOUBLE_FACT",
										"CMD_ERR", "ADR_ERR", "SIRET_ERR", "CODE_ROUTAGE_ERR",
										"REF_CT_ABSENT", "REF_ERR", "PU_ERR", "REM_ERR", "QTE_ERR",
										"ART_ERR", "MODPAI_ERR", "QUALITE_ERR", "LIVR_INCOMP",
									),
								),
							),
						),
					),
				),
				rules.When(
					lineHasStatusCode("208"),
					rules.Field("reasons",
						rules.Each(
							rules.Field("ext",
								rules.Assert("20", "status line reason ext fr-ctc-flow6-reason for status code 208 (Suspendue) must be one of JUSTIF_ABS, COORD_BANC_ERR, CMD_ERR, SIRET_ERR, CODE_ROUTAGE_ERR, REF_CT_ABSENT, REF_ERR (BR-FR-CDV-CL-09)",
									tax.ExtensionsHasCodes(ExtKeyReason,
										"JUSTIF_ABS", "COORD_BANC_ERR", "CMD_ERR", "SIRET_ERR",
										"CODE_ROUTAGE_ERR", "REF_CT_ABSENT", "REF_ERR",
									),
								),
							),
						),
					),
				),
				rules.When(
					lineHasStatusCode("210"),
					rules.Field("reasons",
						rules.Each(
							rules.Field("ext",
								rules.Assert("21", "status line reason ext fr-ctc-flow6-reason for status code 210 (Refusée) must be one of TX_TVA_ERR, MONTANTTOTAL_ERR, CALCUL_ERR, NON_CONFORME, DOUBLON, DEST_ERR, TRANSAC_INC, EMMET_INC, CONTRAT_TERM, DOUBLE_FACT, CMD_ERR, ADR_ERR, REF_CT_ABSENT (BR-FR-CDV-CL-09)",
									tax.ExtensionsHasCodes(ExtKeyReason,
										"TX_TVA_ERR", "MONTANTTOTAL_ERR", "CALCUL_ERR", "NON_CONFORME",
										"DOUBLON", "DEST_ERR", "TRANSAC_INC", "EMMET_INC", "CONTRAT_TERM",
										"DOUBLE_FACT", "CMD_ERR", "ADR_ERR", "REF_CT_ABSENT",
									),
								),
							),
						),
					),
				),
				rules.When(
					lineHasStatusCode("213"),
					rules.Field("reasons",
						rules.Each(
							rules.Field("ext",
								rules.Assert("22", "status line reason ext fr-ctc-flow6-reason for status code 213 (Rejetée sémantique) must be one of MONTANTTOTAL_ERR, CALCUL_ERR, DOUBLON, ADR_ERR, REJ_SEMAN, REJ_UNI, REJ_COH, REJ_ADR, REJ_CONT_B2G, REJ_REF_PJ, REJ_ASS_PJ (BR-FR-CDV-CL-09)",
									tax.ExtensionsHasCodes(ExtKeyReason,
										"MONTANTTOTAL_ERR", "CALCUL_ERR", "DOUBLON", "ADR_ERR",
										"REJ_SEMAN", "REJ_UNI", "REJ_COH", "REJ_ADR", "REJ_CONT_B2G",
										"REJ_REF_PJ", "REJ_ASS_PJ",
									),
								),
							),
						),
					),
				),
			),
		),
		rules.When(
			bill.StatusTypeIn(bill.StatusTypeResponse),
			rules.Field("lines",
				rules.Each(
					rules.Field("key",
						rules.Assert("23", "status line key must be consistent with status type 'response'",
							is.In(
								bill.StatusLineAcknowledged, bill.StatusLineProcessing,
								bill.StatusLineAccepted, bill.StatusLineQuerying,
								bill.StatusLineRejected, bill.StatusLineError,
							),
						),
					),
				),
			),
		),
		rules.When(
			bill.StatusTypeIn(bill.StatusTypeUpdate),
			rules.Field("lines",
				rules.Each(
					rules.Field("key",
						rules.Assert("24", "status line key must be consistent with status type 'update'",
							is.In(
								bill.StatusLineIssued,
							),
						),
					),
				),
			),
		),
	)
}

// lineHasStatusCode gates a rules.When on the line's CDAR
// ProcessConditionCode (line.Ext[ExtKeyStatus] — set by
// normalizeStatusLine from the (Status.Type, line.Key) pair). Used to
// branch BR-FR-CDV-CL-09's per-process-code reason allow-lists.
func lineHasStatusCode(code cbc.Code) rules.Test {
	return is.Func(fmt.Sprintf("line status code %s", code), func(v any) bool {
		line, ok := v.(*bill.StatusLine)
		return ok && line != nil && line.Ext.Get(ExtKeyStatus) == code
	})
}

// billActionRules validates the fr-ctc-flow6-action extension carried
// on a bill.Action under a bill.Status. tax.ExtensionHasValidCode
// reads the registered Values list of ExtKeyAction.
func billActionRules() *rules.Set {
	return rules.For(new(bill.Action),
		rules.Field("ext",
			rules.Assert("01", "action ext fr-ctc-flow6-action must be a known CDAR RequestedActionCode (MDT-121)",
				tax.ExtensionHasValidCode(ExtKeyAction),
			),
		),
	)
}

func billReasonRules() *rules.Set {
	return rules.For(new(bill.Reason),
		rules.Field("ext",
			rules.Assert("01", "reason ext fr-ctc-flow6-reason must be a known CDAR ReasonCode",
				tax.ExtensionHasValidCode(ExtKeyReason),
			),
			rules.Assert("02", "reason ext fr-ctc-flow6-condition must be a Status-applicable CharacteristicTypeCode (CBB, DIV, DVA, MAJ, MAP, MAPTTC, MNA, MNATTC, ESC, RAB, REM); MEN, MPA, RAP belong on bill.Payment",
				tax.ExtensionsHasCodes(ExtKeyCondition, statusConditionCodes...),
			),
		),
	)
}

