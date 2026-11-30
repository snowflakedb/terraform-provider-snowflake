package resourceshowoutputassert

func (p *PostgresInstanceShowOutputAssert) HasIsHa(expected bool) *PostgresInstanceShowOutputAssert {
	p.BoolValueSet("is_ha", expected)
	return p
}
