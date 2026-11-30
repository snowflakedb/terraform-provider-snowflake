package resourceshowoutputassert

func (f *FileFormatShowOutputAssert) HasFormatOptionsNotEmpty() *FileFormatShowOutputAssert {
	f.ValuePresent("format_options")
	return f
}
