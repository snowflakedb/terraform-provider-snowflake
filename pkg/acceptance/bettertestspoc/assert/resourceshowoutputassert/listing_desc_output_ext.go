package resourceshowoutputassert

func (l *ListingDescribeOutputAssert) HasApplicationPackageEmpty() *ListingDescribeOutputAssert {
	l.StringValueSet("application_package", "")
	return l
}
