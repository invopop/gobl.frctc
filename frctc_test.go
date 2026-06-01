package frctc_test

import (
	"testing"

	frctc "github.com/invopop/gobl.frctc"
	"github.com/invopop/gobl/bill"
	"github.com/invopop/gobl/cbc"
	"github.com/invopop/gobl/org"
	"github.com/invopop/gobl/regimes/fr"
	"github.com/invopop/gobl/tax"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func frenchParty(name, siren string) *org.Party {
	return &org.Party{
		Name: name,
		Identities: []*org.Identity{{
			Type:  fr.IdentityTypeSIREN,
			Code:  cbc.Code(siren),
			Scope: org.IdentityScopeLegal,
			Ext:   tax.ExtensionsOf(cbc.CodeMap{"iso-scheme-id": "0002"}),
		}},
	}
}

// A domestic B2B invoice with a bad invoice code should trip the Flow 2
// BR-FR-01/02 rule, proving the migrated rules run via Validate.
func TestValidateFlow2InvoiceCodeFault(t *testing.T) {
	inv := &bill.Invoice{
		Code:     "bad code!", // spaces + '!' are not allowed
		Supplier: frenchParty("VENDEUR", "732829320"),
		Customer: frenchParty("ACHETEUR", "200000008"),
	}
	err := frctc.Validate(inv)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "BR-FR-01/02")
}

// A non-document type is a no-op.
func TestValidateIgnoresUnknownType(t *testing.T) {
	assert.NoError(t, frctc.Validate("not a document"))
}
