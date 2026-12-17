package resourceshowoutputassert

func (w *WarehouseAdaptiveShowOutputAssert) HasCommentEmpty() *WarehouseAdaptiveShowOutputAssert {
	w.StringValueSet("comment", "")
	return w
}

func (w *WarehouseAdaptiveShowOutputAssert) HasResourceMonitorEmpty() *WarehouseAdaptiveShowOutputAssert {
	w.StringValueSet("resource_monitor", "")
	return w
}
