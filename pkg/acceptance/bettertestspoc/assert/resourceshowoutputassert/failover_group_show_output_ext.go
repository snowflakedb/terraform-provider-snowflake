package resourceshowoutputassert

func (f *FailoverGroupShowOutputAssert) HasSecondaryStateEmpty() *FailoverGroupShowOutputAssert {
	f.StringValueSet("secondary_state", "")
	return f
}

func (f *FailoverGroupShowOutputAssert) HasAllowedAccounts(expected ...string) *FailoverGroupShowOutputAssert {
	f.SetContainsExactlyStringValues("allowed_accounts", expected...)
	return f
}

func (f *FailoverGroupShowOutputAssert) HasObjectTypes(expected ...string) *FailoverGroupShowOutputAssert {
	f.SetContainsExactlyStringValues("object_types", expected...)
	return f
}

func (f *FailoverGroupShowOutputAssert) HasAllowedIntegrationTypes(expected ...string) *FailoverGroupShowOutputAssert {
	f.SetContainsExactlyStringValues("allowed_integration_types", expected...)
	return f
}
