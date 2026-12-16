package sdk

func (r *CreatePackagesPolicyRequest) GetName() SchemaObjectIdentifier {
	return r.name
}

// parsePackagesPolicyPackageSpecs parses a package spec list returned by DESCRIBE PACKAGES POLICY, for example
// ['numpy','pandas>=1.0,<2.0']. A package spec can contain commas, so the items are split on their single quotes.
func parsePackagesPolicyPackageSpecs(value string) ([]string, error) {
	return ParseCommaSeparatedStringArrayWithWrappingChar(value, true, '\''), nil
}
