package resourceshowoutputassert

func (r *ReplicationGroupShowOutputAssert) HasSnowflakeRegionNotEmpty() *ReplicationGroupShowOutputAssert {
	r.ValuePresent("snowflake_region")
	return r
}

func (r *ReplicationGroupShowOutputAssert) HasNextScheduledRefreshNotEmpty() *ReplicationGroupShowOutputAssert {
	r.ValuePresent("next_scheduled_refresh")
	return r
}

func (r *ReplicationGroupShowOutputAssert) HasSecondaryStateEmpty() *ReplicationGroupShowOutputAssert {
	r.StringValueSet("secondary_state", "")
	return r
}

func (r *ReplicationGroupShowOutputAssert) HasAllowedAccounts(expected ...string) *ReplicationGroupShowOutputAssert {
	r.SetContainsExactlyStringValues("allowed_accounts", expected...)
	return r
}
