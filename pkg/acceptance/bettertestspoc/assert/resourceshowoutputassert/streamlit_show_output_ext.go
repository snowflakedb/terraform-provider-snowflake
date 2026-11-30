package resourceshowoutputassert

func (s *StreamlitShowOutputAssert) HasUrlIdNotEmpty() *StreamlitShowOutputAssert {
	s.ValuePresent("url_id")
	return s
}

func (s *StreamlitShowOutputAssert) HasOwnerNotEmpty() *StreamlitShowOutputAssert {
	s.ValuePresent("owner")
	return s
}
