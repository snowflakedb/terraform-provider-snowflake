package resources

// The type is fixed at creation, so it is only read, to detect a replacement made outside of Terraform. SHOW has it in the type column.
var notificationIntegrationEmailRecreateWhenTypeChanged = RecreateWhenResourceStringFieldChangedExternally("type", "EMAIL")
