package resources

import (
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// shareAttributesModificationExt makes the comparison of the accounts ignore the case together with the quoting, which the generated one does not do.
// The generated suppressor stays, so the other differences it handles are still suppressed.
func shareAttributesModificationExt(s map[string]*schema.Schema) map[string]*schema.Schema {
	s["accounts"].DiffSuppressFunc = SuppressIfAny(s["accounts"].DiffSuppressFunc, IgnoreCaseAndQuotesInAccountIdentifierSet("accounts"))
	return s
}
