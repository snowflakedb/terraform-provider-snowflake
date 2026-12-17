package resourceshowoutputassert

func (p *PipeShowOutputAssert) HasErrorIntegrationEmpty() *PipeShowOutputAssert {
	p.StringValueSet("error_integration", "")
	return p
}
