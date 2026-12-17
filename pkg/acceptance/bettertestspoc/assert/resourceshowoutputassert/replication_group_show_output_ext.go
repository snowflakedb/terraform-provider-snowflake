package resourceshowoutputassert

func (r *ReplicationGroupShowOutputAssert) HasSecondaryStateEmpty() *ReplicationGroupShowOutputAssert {
	r.StringValueSet("secondary_state", "")
	return r
}

func (r *ReplicationGroupShowOutputAssert) HasAllowedAccounts(expected ...string) *ReplicationGroupShowOutputAssert {
	r.SetContainsExactlyStringValues("allowed_accounts", expected...)
	return r
}
