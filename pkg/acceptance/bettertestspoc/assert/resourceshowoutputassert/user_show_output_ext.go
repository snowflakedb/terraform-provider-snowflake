package resourceshowoutputassert

func (u *UserShowOutputAssert) HasTypeEmpty() *UserShowOutputAssert {
	u.StringValueSet("type", "")
	return u
}
