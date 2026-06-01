package flow2

import "github.com/invopop/gobl/cbc"

// UNTDID 1001 document-type code lists used by the Flow 2 validation
// rules. These mirror the scenario set registered by the GOBL
// fr-ctc-flow2 addon; they are re-declared here (close to the
// specification) so the converter's rules are self-contained.

// allowedInvoiceDocumentTypes is the whitelist of UNTDID 1001 codes
// permitted on a Flow 2 invoice. Includes 262 for consolidated credit
// notes (caller sets the extension explicitly; not driven by a
// scenario).
var allowedInvoiceDocumentTypes = []cbc.Code{
	"380", "389", "393", "501",
	"386", "500",
	"384", "471", "472", "473",
	"381", "261", "396", "502", "503",
	"262",
}

// selfBilledDocumentTypes are the self-billed UNTDID codes (BR-FR-21/22).
var selfBilledDocumentTypes = []cbc.Code{
	"389", "501", "500", "471", "473", "261", "502",
}

// correctiveInvoiceTypes are the corrective UNTDID codes (BR-FR-CO-04).
var correctiveInvoiceTypes = []cbc.Code{
	"384", "471", "472", "473",
}

// creditNoteTypes are the credit-note UNTDID codes (BR-FR-CO-05).
var creditNoteTypes = []cbc.Code{
	"261", "381", "396", "502", "503",
}

// advancePaymentDocumentTypes are the UNTDID 1001 codes representing
// advance-payment invoices (forbidden combined with B4/S4/M4 modes).
var advancePaymentDocumentTypes = []cbc.Code{
	"386", "500", "503",
}
