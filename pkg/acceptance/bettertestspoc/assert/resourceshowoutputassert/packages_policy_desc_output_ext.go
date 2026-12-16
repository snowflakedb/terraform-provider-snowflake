package resourceshowoutputassert

func (p *PackagesPolicyDescribeOutputAssert) HasAllowlist(expected ...string) *PackagesPolicyDescribeOutputAssert {
	p.SetContainsExactlyStringValues("allowlist", expected...)
	return p
}

func (p *PackagesPolicyDescribeOutputAssert) HasBlocklist(expected ...string) *PackagesPolicyDescribeOutputAssert {
	p.SetContainsExactlyStringValues("blocklist", expected...)
	return p
}

func (p *PackagesPolicyDescribeOutputAssert) HasAdditionalCreationBlocklist(expected ...string) *PackagesPolicyDescribeOutputAssert {
	p.SetContainsExactlyStringValues("additional_creation_blocklist", expected...)
	return p
}
