package gen

import (
	"fmt"
	"slices"
	"strings"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/genhelpers"
)

// legacyOutputSdkTypes says which string fields of the SDK structs that the show and describe output assertions are generated from hold an
// SDK enum, by the name of the struct without the sdk prefix and then by the Go name of the field. The generator then adds the typed
// Has<Field>Enum next to the string one, like it does for an enum column of an ssot object. An object generated from ssot gets the types from its definition.
// TODO [SNOW-1501905]: remove together with the other overrides, when the objects are migrated to ssot
var legacyOutputSdkTypes = map[string]map[string]genhelpers.SdkTypeHint{
	"ApiIntegrationAllDetails": {
		"UserAuthType": genhelpers.EnumHint("ApiIntegrationUserAuthType"),
	},
	"ApiIntegrationAzureDetails": {
		"ApiProvider": genhelpers.EnumHint("ApiIntegrationAzureApiProviderType"),
	},
	"ApiIntegrationExternalMcpDetails": {
		"OauthClientAuthMethod": genhelpers.EnumHint("ApiIntegrationOauthClientAuthMethod"),
		"UserAuthType":          genhelpers.EnumHint("ApiIntegrationUserAuthType"),
	},
	"ApiIntegrationGitHttpsApiDetails": {
		"ApiProvider":  genhelpers.EnumHint("ApiIntegrationGitApiProviderType"),
		"UserAuthType": genhelpers.EnumHint("ApiIntegrationUserAuthType"),
	},
	"MaskingPolicy":   {"Kind": genhelpers.EnumHint("PolicyKind")},
	"PasswordPolicy":  {"Kind": genhelpers.EnumHint("PolicyKind")},
	"RowAccessPolicy": {"Kind": genhelpers.EnumHint("PolicyKind")},
	"Secret":          {"SecretType": genhelpers.EnumHint("SecretType")},
	"SecretDetails":   {"SecretType": genhelpers.EnumHint("SecretType")},
	"SessionPolicy":   {"Kind": genhelpers.EnumHint("PolicyKind")},
	"StorageIntegrationAwsDetails": {
		"Provider": genhelpers.EnumHint("S3Protocol"),
	},
	"User":        {"Type": genhelpers.EnumHint("UserType")},
	"UserDetails": {"Type": genhelpers.EnumHint("UserType")},
}

// withLegacySdkTypes sets the enum of every hinted field of the reflected details. It panics when a hint cannot be applied: the struct or the field
// does not exist, the field is not a string, the hint is not an enum, or the struct is generated from ssot, where the type comes from the definition.
func withLegacySdkTypes(details []SdkObjectShowOutputDetails, hints map[string]map[string]genhelpers.SdkTypeHint, generatedFromSsot func(name string) bool) []SdkObjectShowOutputDetails {
	names := make([]string, 0, len(hints))
	for name := range hints {
		names = append(names, name)
	}
	slices.Sort(names)
	for _, name := range names {
		idx := slices.IndexFunc(details, func(d SdkObjectShowOutputDetails) bool { return strings.TrimPrefix(d.Name, "sdk.") == name })
		if idx < 0 {
			panic(fmt.Sprintf("legacy output sdk types: there is no output assertion of the sdk struct %q", name))
		}
		if generatedFromSsot != nil && generatedFromSsot(details[idx].Name) {
			panic(fmt.Sprintf("legacy output sdk types: %q is generated from ssot, so its types come from the definition; remove the hints", name))
		}
		enums := make(map[string]string, len(hints[name]))
		for field, hint := range hints[name] {
			fieldIdx := slices.IndexFunc(details[idx].Fields, func(f genhelpers.Field) bool { return f.Name == field })
			if fieldIdx < 0 {
				panic(fmt.Sprintf("legacy output sdk types: %q has no field %q", name, field))
			}
			if details[idx].Fields[fieldIdx].ConcreteType != "string" {
				panic(fmt.Sprintf("legacy output sdk types: %s.%s is %s, not a string", name, field, details[idx].Fields[fieldIdx].ConcreteType))
			}
			if hint.SdkKind != "enum" || !strings.HasPrefix(hint.SdkType, "sdk.") {
				panic(fmt.Sprintf("legacy output sdk types: %s.%s needs an enum hint, got %+v", name, field, hint))
			}
			enums[field] = hint.SdkType
		}
		details[idx].enumFields = enums
	}
	return details
}
