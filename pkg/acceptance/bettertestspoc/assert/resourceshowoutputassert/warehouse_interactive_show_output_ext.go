package resourceshowoutputassert

func (w *WarehouseInteractiveShowOutputAssert) HasTables(expected ...string) *WarehouseInteractiveShowOutputAssert {
	w.SetContainsExactlyStringValues("tables", expected...)
	return w
}
