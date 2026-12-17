package resourceshowoutputassert

func (c *ComputePoolDescribeOutputAssert) HasApplicationEmpty() *ComputePoolDescribeOutputAssert {
	c.StringValueSet("application", "")
	return c
}
