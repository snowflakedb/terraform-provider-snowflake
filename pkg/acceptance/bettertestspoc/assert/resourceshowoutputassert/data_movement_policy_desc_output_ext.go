package resourceshowoutputassert

func (d *DataMovementPolicyDescribeOutputAssert) HasEnforceRules(expected ...string) *DataMovementPolicyDescribeOutputAssert {
	d.SetContainsExactlyStringValues("enforce_rules", expected...)
	return d
}

func (d *DataMovementPolicyDescribeOutputAssert) HasAlertRules(expected ...string) *DataMovementPolicyDescribeOutputAssert {
	d.SetContainsExactlyStringValues("alert_rules", expected...)
	return d
}
