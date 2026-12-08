package sdk

import "strings"

// ParseDbtProjectExternalAccessIntegrations parses the external_access_integrations column of SHOW and DESCRIBE DBT PROJECT,
// which Snowflake returns as a JSON array of quoted names. A project with no integrations reports SQL NULL when it never had
// any and the literal string `null` after the last one was unset. Both mean empty, and the shared parser would turn the
// second into one integration named "null".
//
// TODO [next PRs]: a generic parser for collections that report an empty value as `null`. Extend ParseCommaSeparatedStringArray
// instead of adding another one (see ParseOpenflowRuntimeExternalAccessIntegrations and ParseOpenflowConnectorDefinitionCategories).
func ParseDbtProjectExternalAccessIntegrations(value string) ([]AccountObjectIdentifier, error) {
	switch strings.TrimSpace(value) {
	case "", "null", "[]":
		return nil, nil
	}
	return ParseCommaSeparatedAccountObjectIdentifierArray(value)
}

func (r *CreateDbtProjectRequest) GetName() SchemaObjectIdentifier {
	return r.name
}
