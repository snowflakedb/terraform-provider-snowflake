package sdk

func (r *CreateMaintenancePolicyRequest) GetName() SchemaObjectIdentifier {
	return r.name
}

func (v *MaintenancePolicyDetails) ID() SchemaObjectIdentifier {
	return v.Id
}

func validateMaintenancePolicyDescribed(MaintenancePolicyDetails) error {
	return nil
}
