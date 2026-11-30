package resourceshowoutputassert

func (s *NetworkRuleShowOutputAssert) HasCommentEmpty() *NetworkRuleShowOutputAssert {
	s.StringValueSet("comment", "")
	return s
}
