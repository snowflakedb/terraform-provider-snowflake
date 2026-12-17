package resourceshowoutputassert

// TODO [next PRs]: the show output has improper name for the field and the logic is also incorrect for output mapping; solving as a separate change
func (r *ResourceMonitorShowOutputAssert) HasSuspendImmediateAt(expected int) *ResourceMonitorShowOutputAssert {
	r.IntValueSet("suspend_immediate_at", expected)
	return r
}
