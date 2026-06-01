package flow10

import (
	ctc10 "github.com/invopop/gobl/addons/fr/ctc/flow10"
	"github.com/invopop/gobl/cbc"
)

// ExtKeyB2CCategory is aliased from the GOBL fr-ctc-flow10 addon so the
// controlled vocabulary (and its registration) stays canonical.
const ExtKeyB2CCategory = ctc10.ExtKeyB2CCategory

// allowedDocumentTypes is the whitelist of UNTDID 1001 codes permitted
// on a Flow 10 invoice (mirrors the addon scenario set).
var allowedDocumentTypes = []cbc.Code{
	"380", "386", "384", "381", "503",
}
