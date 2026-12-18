package resourceshowoutputassert

func (c *ComputePoolShowOutputAssert) HasApplicationEmpty() *ComputePoolShowOutputAssert {
	c.StringValueSet("application", "")
	return c
}
