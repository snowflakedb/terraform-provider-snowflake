package resourceshowoutputassert

func (c *GitRepositoryShowOutputAssert) HasGitCredentialsEmpty() *GitRepositoryShowOutputAssert {
	c.StringValueSet("git_credentials", "")
	return c
}
