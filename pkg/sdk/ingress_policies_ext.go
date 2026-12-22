package sdk

func (r *CreateIngressPolicyRequest) GetName() SchemaObjectIdentifier {
	return r.name
}

func (v *IngressPolicyDetails) ID() SchemaObjectIdentifier {
	return v.Id
}

func validateIngressPolicyDescribed(IngressPolicyDetails) error {
	return nil
}

// ParseIngressPolicyPolicyDefinitionDescribed returns the policy definition in the normalized form, because DESCRIBE returns
// the body exactly as it was sent, including the spaces that the SDK adds around it.
func ParseIngressPolicyPolicyDefinitionDescribed(value string) (string, error) {
	result, err := NormalizePolicyYamlDefinition(value)
	return result, wrapParsingError("policy_definition", err)
}
