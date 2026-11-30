package resourceshowoutputassert

func (c *ComputePoolDescribeOutputAssert) HasResumedOnNotEmpty() *ComputePoolDescribeOutputAssert {
	c.ValuePresent("resumed_on")
	return c
}

func (c *ComputePoolDescribeOutputAssert) HasApplicationEmpty() *ComputePoolDescribeOutputAssert {
	c.StringValueSet("application", "")
	return c
}
