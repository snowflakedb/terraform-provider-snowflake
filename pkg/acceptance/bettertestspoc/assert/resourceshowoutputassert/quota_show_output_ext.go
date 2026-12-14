package resourceshowoutputassert

func (q *QuotaShowOutputAssert) HasOwnerNotEmpty() *QuotaShowOutputAssert {
	q.ValuePresent("owner")
	return q
}
