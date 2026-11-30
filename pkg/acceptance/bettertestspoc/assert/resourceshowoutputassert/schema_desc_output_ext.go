package resourceshowoutputassert

func (s *SchemaDescribeOutputAssert) HasNameNotEmpty() *SchemaDescribeOutputAssert {
	s.ValuePresent("name")
	return s
}
