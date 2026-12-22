package sdk

func (r *CreateFeaturePolicyRequest) GetName() SchemaObjectIdentifier {
	return r.name
}

func (v *FeaturePolicyDetails) ID() SchemaObjectIdentifier {
	return v.Id
}

func validateFeaturePolicyDescribed(FeaturePolicyDetails) error {
	return nil
}

func ParseFeaturePolicyBlockedObjectTypesForCreationDescribed(value string) ([]FeaturePolicyObjectType, error) {
	result, err := parseEnumList(value, ToFeaturePolicyObjectType)
	return result, wrapParsingError("blocked_object_types_for_creation", err)
}

// ParseFeaturePolicyPolicyDefinitionDescribed returns the policy definition in the normalized form, because DESCRIBE returns
// the body exactly as it was sent, including the spaces that the SDK adds around it.
func ParseFeaturePolicyPolicyDefinitionDescribed(value string) (string, error) {
	result, err := NormalizePolicyYamlDefinition(value)
	return result, wrapParsingError("policy_definition", err)
}
