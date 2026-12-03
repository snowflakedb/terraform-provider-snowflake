package resources

import (
	"fmt"
	"strings"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/provider/docs"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/provider/experimentalfeatures"
	providerresources "github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/provider/resources"
)

func possibleValuesListed[T ~string | ~int](values []T) string {
	return docs.PossibleValuesListed(values)
}

func characterList(values []rune) string {
	valuesWrapped := make([]string, len(values))
	for i, value := range values {
		valuesWrapped[i] = fmt.Sprintf("`%c`", value)
	}
	return strings.Join(valuesWrapped, ", ")
}

func booleanStringFieldDescription(description string) string {
	return fmt.Sprintf(`%s Available options are: "%s" or "%s". When the value is not set in the configuration the provider will put "%s" there which means to use the Snowflake default for this value.`, description, BooleanTrue, BooleanFalse, BooleanDefault)
}

func externalChangesNotDetectedFieldDescription(description string) string {
	return fmt.Sprintf(`%s External changes for this field won't be detected. In case you want to apply external changes, you can re-create the resource manually using "terraform taint".`, description)
}

func withPrivilegedRolesDescription(description, paramName string) string {
	return fmt.Sprintf(`%s By default, this list includes the ACCOUNTADMIN, ORGADMIN and SECURITYADMIN roles. To remove these privileged roles from the list, use the ALTER ACCOUNT command to set the %s account parameter to FALSE.`, description, paramName)
}

func blocklistedCharactersFieldDescription(description string) string {
	return fmt.Sprintf(`%s Due to technical limitations (read more [here](../guides/identifiers_rework_design_decisions#known-limitations-and-identifier-recommendations)), avoid using the following characters: %s.`, description, characterList([]rune{'|', '.', '"'}))
}

func blocklistedPipesFieldDescription(description string) string {
	return fmt.Sprintf(`%s Due to technical limitations (read more [here](../guides/identifiers_rework_design_decisions#known-limitations-and-identifier-recommendations)), avoid using pipes (%s).`, description, characterList([]rune{'|'}))
}

func caseSensitiveFieldDoubleQuotes(description string) string {
	return fmt.Sprintf(`%s This field is case-sensitive - the provider uses double quotes to wrap it when sending the SQL to Snowflake.`, description)
}

func caseSensitiveListItemDoubleQuotes(description string, listItemNamePlural string) string {
	return fmt.Sprintf(`%s %s in this list are case-sensitive - the provider uses double quotes to wrap each of them when sending the SQL to Snowflake.`, description, listItemNamePlural)
}

func diffSuppressStatementFieldDescription(description string) string {
	return fmt.Sprintf(`%s To mitigate permadiff on this field, the provider replaces blank characters with a space. This can lead to false positives in cases where a change in case or run of whitespace is semantically significant.`, description)
}

func dataTypeFieldDescription(description string) string {
	return fmt.Sprintf(`%s For more information about data types, check [Snowflake docs](https://docs.snowflake.com/en/sql-reference/intro-summary-data-types).`, description)
}

// deprecatedResourceDescription lists the given alternatives quoted, like all other listings in the descriptions.
// The quoted alternatives are turned into documentation links when the docs are generated (check schema.ResourceDescriptionBuilder).
func deprecatedResourceDescription(alternatives ...string) string {
	return fmt.Sprintf(`This resource is deprecated and will be removed in a future major version release. Please use one of the new resources instead: %s.`, possibleValuesListed(alternatives))
}

func copyGrantsDescription(description string) string {
	return fmt.Sprintf("%s This is used when the provider detects changes for fields that can not be changed by ALTER. This value will not have any effect during creating a new object with Terraform. When set to `true`, `COPY GRANTS` is added to the CREATE OR REPLACE statement. When set to `false` explicitly, `IGNORE GRANTS` is added. When not set, neither of them is added and Snowflake applies its default behavior.", description)
}

func relatedResourceDescription(description string, resource providerresources.Resource) string {
	return fmt.Sprintf(`%s For more information about this resource, see [docs](./%s).`, description, strings.TrimPrefix(resource.String(), "snowflake_"))
}

func joinWithSpace(parts ...string) string {
	return strings.Join(parts, " ")
}

func exampleSchemaObjectIdentifier(schemaObjectName string) string {
	return fmt.Sprintf("Example: `\"\\\"<db_name>\\\".\\\"<schema_name>\\\".\\\"<%s_name>\\\"\"`.", schemaObjectName)
}

func experimentalFeatureDescription(feature experimentalfeatures.ExperimentalFeature) string {
	return fmt.Sprintf("This field can be only used when `%s` option is specified in provider block in the [`experimental_features_enabled`](../#experimental_features_enabled-1) field.", feature)
}

func experimentalFeatureEnabledByDefaultDescription(feature experimentalfeatures.ExperimentalFeature) string {
	description := fmt.Sprintf("This field is enabled by default as part of the `%s` experimental feature. You can opt out by listing `%s` in [`experimental_features_disabled`](../#experimental_features_disabled-1) in the provider block.", feature, feature)
	if experiment, ok := experimentalfeatures.GetExperiment(feature); ok {
		if versions := experiment.RemoveInVersionsPhrase(); versions != "" {
			return joinWithSpace(description, fmt.Sprintf("This experiment will be promoted in %s.", versions))
		}
	}
	return description
}

func ignoredAfterCreationDescription() string {
	return "This field is used only when creating the object. Changes on this field are ignored after creation."
}

func enumValuesDescription[T ~string](values []T) string {
	return fmt.Sprintf("Valid values are (case-insensitive): %s.", possibleValuesListed(values))
}

func objectTypeExamplesDescription[T ~string](description string, examples []T) string {
	return fmt.Sprintf("%s Known examples (case-insensitive): %s. Snowflake validates the type at apply time.", description, possibleValuesListed(examples))
}

const (
	snowflakeGrantOwnershipRequiredParametersDocs = "https://docs.snowflake.com/en/sql-reference/sql/grant-ownership#required-parameters"
	snowflakeGrantPrivilegeRequiredParametersDocs = "https://docs.snowflake.com/en/sql-reference/sql/grant-privilege#required-parameters"
	snowflakeObjectTaggingSupportedObjectsDocs    = "https://docs.snowflake.com/en/user-guide/object-tagging#supported-objects"
)

func snowflakeDocumentationLink(url string) string {
	return fmt.Sprintf("For more information head over to [Snowflake documentation](%s).", url)
}

func doubleDollarQuotesDescription() string {
	return "The provider wraps it in `$$` by default, so be aware of that while referencing the argument in the spec definition. Using `$$` in this field is disallowed."
}

func writeOnlyFieldDescription(description string, versionFieldName string) string {
	return fmt.Sprintf("%s The value of this field is never saved in the Terraform plan or state, so it can be set from an ephemeral resource. Requires Terraform 1.11 or later. Because Terraform can not detect changes to a write-only value, changes to this field are applied only when `%[2]s` changes. External changes for this field won't be detected; to push the value from your configuration to Snowflake again, increment `%[2]s`. Conflicts with the non-write-only variant of this field.", description, versionFieldName)
}

func writeOnlyVersionFieldDescription(writeOnlyFieldName string) string {
	return fmt.Sprintf("Version counter for `%[1]s`. Because Terraform can not detect changes to a write-only value, increment this field to push the current value of `%[1]s` to Snowflake. Removing both fields unsets the value.", writeOnlyFieldName)
}
