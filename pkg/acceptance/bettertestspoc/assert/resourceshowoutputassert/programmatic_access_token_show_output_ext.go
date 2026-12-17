package resourceshowoutputassert

func (p *ProgrammaticAccessTokenShowOutputAssert) HasRoleRestrictionEmpty() *ProgrammaticAccessTokenShowOutputAssert {
	p.StringValueSet("role_restriction", "")
	return p
}
