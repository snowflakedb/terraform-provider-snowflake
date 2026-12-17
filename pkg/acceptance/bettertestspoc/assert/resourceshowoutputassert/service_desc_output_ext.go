package resourceshowoutputassert

func (s *ServiceDescribeOutputAssert) HasResumedOnEmpty() *ServiceDescribeOutputAssert {
	s.StringValueSet("resumed_on", "")
	return s
}

func (s *ServiceDescribeOutputAssert) HasSuspendedOnEmpty() *ServiceDescribeOutputAssert {
	s.StringValueSet("suspended_on", "")
	return s
}
