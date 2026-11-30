package resourceshowoutputassert

func (p *MaskingPolicyShowOutputAssert) HasOwnerNotEmpty() *MaskingPolicyShowOutputAssert {
	p.ValuePresent("owner")
	return p
}

func (p *MaskingPolicyShowOutputAssert) HasOwnerRoleTypeNotEmpty() *MaskingPolicyShowOutputAssert {
	p.ValuePresent("owner_role_type")
	return p
}
