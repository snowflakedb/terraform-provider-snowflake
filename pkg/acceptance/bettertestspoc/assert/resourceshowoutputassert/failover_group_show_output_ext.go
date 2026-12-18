package resourceshowoutputassert

func (f *FailoverGroupShowOutputAssert) HasSecondaryStateEmpty() *FailoverGroupShowOutputAssert {
	f.StringValueSet("secondary_state", "")
	return f
}

func (f *FailoverGroupShowOutputAssert) HasAllowedAccounts(expected ...string) *FailoverGroupShowOutputAssert {
	f.SetContainsExactlyStringValues("allowed_accounts", expected...)
	return f
}
