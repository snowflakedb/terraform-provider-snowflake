package ssot

type ResourceHook struct {
	Present  bool
	Generate bool
}

type ResourceHooks struct {
	ParseIdFromConfig                    ResourceHook
	ParseId                              ResourceHook
	BeforeCreate                         ResourceHook
	NewCreateRequest                     ResourceHook
	ApplyCreateOptionals                 ResourceHook
	CreateInSdk                          ResourceHook
	AfterCreate                          ResourceHook
	ShowByIdSafelyInSdk                  ResourceHook
	AfterShowById                        ResourceHook
	AfterSetConfigFields                 ResourceHook
	DescribeInSdk                        ResourceHook
	HandleExternalChanges                ResourceHook
	AfterHandleExternalChanges           ResourceHook
	HandleExternalChangesInDescribe      ResourceHook
	AfterHandleExternalChangesInDescribe ResourceHook
	SetStateToValuesFromConfig           ResourceHook
	ShowOutputSet                        ResourceHook
	DescribeOutputSet                    ResourceHook
	SetDescribeOutput                    ResourceHook
	FqnSet                               ResourceHook
	SetConfigFields                      ResourceHook
	HierarchyRename                      ResourceHook
	SuspendForAlter                      ResourceHook
	BeforeAlter                          ResourceHook
	ApplySetUnset                        ResourceHook
	AlterSetInSdk                        ResourceHook
	AlterUnsetInSdk                      ResourceHook
	AfterAlter                           ResourceHook
	SetFieldsNotSetByRead                ResourceHook
	AfterSetFieldsNotSetByRead           ResourceHook
	ShowByIdInSdk                        ResourceHook
	DropSafelyInSdk                      ResourceHook
	StateUpgraders                       ResourceHook
	IdentitySchema                       ResourceHook
	AttributesSchema                     ResourceHook
	FqnSchema                            ResourceHook
	ShowOutputSchema                     ResourceHook
	DescribeOutputSchema                 ResourceHook
	ApplyParametersCreate                ResourceHook
	ShowParametersInSdk                  ResourceHook
	ParametersDetailsFromRaw             ResourceHook
	SetParametersFields                  ResourceHook
	ParametersOutputSet                  ResourceHook
	ApplyParametersChanges               ResourceHook
	ParametersAttributesSchema           ResourceHook
	ParametersOutputSchema               ResourceHook
	ParametersFieldNames                 ResourceHook
	ParametersCustomDiff                 ResourceHook
	CustomizeDiff                        ResourceHook
	// Constructor generates the Description and the Create, Read, Update and Importer of the resource constructor.
	// Generated also makes DropSafelyInSdk Generated, so the Delete context is generated too.
	Constructor ResourceHook
}

type ResourceHookOption func(*ResourceHooks)

func ExtCall() ResourceHook {
	return ResourceHook{Present: true, Generate: false}
}

func Generated() ResourceHook {
	return ResourceHook{Present: true, Generate: true}
}

func Omitted() ResourceHook {
	return ResourceHook{}
}

func DefaultResourceExtHooks(opts ...ResourceHookOption) ResourceHooks {
	h := ResourceHooks{
		ParseIdFromConfig:                    ExtCall(),
		ParseId:                              ExtCall(),
		BeforeCreate:                         Omitted(),
		NewCreateRequest:                     ExtCall(),
		ApplyCreateOptionals:                 ExtCall(),
		CreateInSdk:                          ExtCall(),
		AfterCreate:                          Omitted(),
		ShowByIdSafelyInSdk:                  ExtCall(),
		AfterShowById:                        Omitted(),
		AfterSetConfigFields:                 Omitted(),
		DescribeInSdk:                        ExtCall(),
		HandleExternalChanges:                ExtCall(),
		AfterHandleExternalChanges:           Omitted(),
		HandleExternalChangesInDescribe:      Omitted(),
		AfterHandleExternalChangesInDescribe: Omitted(),
		SetStateToValuesFromConfig:           Generated(),
		ShowOutputSet:                        Generated(),
		DescribeOutputSet:                    Generated(),
		SetDescribeOutput:                    Omitted(),
		FqnSet:                               Generated(),
		SetConfigFields:                      ExtCall(),
		HierarchyRename:                      Omitted(),
		SuspendForAlter:                      Omitted(),
		BeforeAlter:                          Omitted(),
		ApplySetUnset:                        ExtCall(),
		AlterSetInSdk:                        ExtCall(),
		AlterUnsetInSdk:                      ExtCall(),
		AfterAlter:                           Omitted(),
		SetFieldsNotSetByRead:                ExtCall(),
		AfterSetFieldsNotSetByRead:           Omitted(),
		ShowByIdInSdk:                        ExtCall(),
		DropSafelyInSdk:                      Omitted(),
		StateUpgraders:                       Omitted(),
		IdentitySchema:                       Generated(),
		AttributesSchema:                     Generated(),
		FqnSchema:                            Generated(),
		ShowOutputSchema:                     Generated(),
		DescribeOutputSchema:                 Generated(),
		ApplyParametersCreate:                Omitted(),
		ShowParametersInSdk:                  Omitted(),
		ParametersDetailsFromRaw:             Omitted(),
		SetParametersFields:                  Omitted(),
		ParametersOutputSet:                  Omitted(),
		ApplyParametersChanges:               Omitted(),
		ParametersAttributesSchema:           Omitted(),
		ParametersOutputSchema:               Omitted(),
		ParametersFieldNames:                 Omitted(),
		ParametersCustomDiff:                 Omitted(),
		CustomizeDiff:                        ExtCall(),
		Constructor:                          ExtCall(),
	}
	for _, opt := range opts {
		opt(&h)
	}
	deriveOutputSetHooks(&h)
	deriveConstructorHooks(&h)
	validateImportHooks(h)
	return h
}

// Hooks are the object's hooks with the defaults applied. Hooks the spec makes pointless start as Omitted, so an option
// of the definition still wins. The derived options are applied before the definition's own.
func (obj Object) Hooks(derived ...ResourceHookOption) ResourceHooks {
	if !obj.HasAlterUnsetBlock() {
		derived = append(derived, WithAlterUnsetInSdk(Omitted()))
	}
	return DefaultResourceExtHooks(append(derived, obj.ResourceHooks...)...)
}

// deriveConstructorHooks makes a generated constructor generate Delete as well, so the constructor never mixes generated
// and ext contexts. It overrides an explicit DropSafelyInSdk setting.
func deriveConstructorHooks(h *ResourceHooks) {
	if h.Constructor.Generate {
		h.DropSafelyInSdk = Generated()
	}
}

// validateImportHooks rejects an AfterSetFieldsNotSetByRead without the generated SetFieldsNotSetByRead, and an
// AfterHandleExternalChanges without the generated HandleExternalChanges, and an AfterHandleExternalChangesInDescribe without the
// generated HandleExternalChangesInDescribe, which would call them.
func validateImportHooks(h ResourceHooks) {
	if h.AfterHandleExternalChangesInDescribe.Present && !h.HandleExternalChangesInDescribe.Generate {
		panic("AfterHandleExternalChangesInDescribe requires HandleExternalChangesInDescribe to be generated")
	}
	if h.AfterHandleExternalChanges.Present && !h.HandleExternalChanges.Generate {
		panic("AfterHandleExternalChanges requires HandleExternalChanges to be generated")
	}
	if h.AfterSetFieldsNotSetByRead.Present && !h.SetFieldsNotSetByRead.Generate {
		panic("AfterSetFieldsNotSetByRead requires SetFieldsNotSetByRead to be generated")
	}
}

// deriveOutputSetHooks drops a generated output set call when the state it fills does not exist.
// It only turns Generated into Omitted, so an explicit ExtCall or Omitted stays as it was set.
func deriveOutputSetHooks(h *ResourceHooks) {
	// show_output is only in the schema when the show output schema is present.
	if h.ShowOutputSet.Generate && !h.ShowOutputSchema.Present {
		h.ShowOutputSet = Omitted()
	}
	// describe_output needs the describe step and its schema.
	if h.DescribeOutputSet.Generate && (!h.DescribeInSdk.Present || !h.DescribeOutputSchema.Present) {
		h.DescribeOutputSet = Omitted()
	}
}

func WithParseIdFromConfig(h ResourceHook) ResourceHookOption {
	return func(hooks *ResourceHooks) { hooks.ParseIdFromConfig = h }
}

func WithParseId(h ResourceHook) ResourceHookOption {
	return func(hooks *ResourceHooks) { hooks.ParseId = h }
}

func WithBeforeCreate(h ResourceHook) ResourceHookOption {
	return func(hooks *ResourceHooks) { hooks.BeforeCreate = h }
}

func WithNewCreateRequest(h ResourceHook) ResourceHookOption {
	return func(hooks *ResourceHooks) { hooks.NewCreateRequest = h }
}

func WithApplyCreateOptionals(h ResourceHook) ResourceHookOption {
	return func(hooks *ResourceHooks) { hooks.ApplyCreateOptionals = h }
}

func WithCreateInSdk(h ResourceHook) ResourceHookOption {
	return func(hooks *ResourceHooks) { hooks.CreateInSdk = h }
}

func WithAfterCreate(h ResourceHook) ResourceHookOption {
	return func(hooks *ResourceHooks) { hooks.AfterCreate = h }
}

func WithShowByIdSafelyInSdk(h ResourceHook) ResourceHookOption {
	return func(hooks *ResourceHooks) { hooks.ShowByIdSafelyInSdk = h }
}

func WithAfterShowById(h ResourceHook) ResourceHookOption {
	return func(hooks *ResourceHooks) { hooks.AfterShowById = h }
}

func WithAfterSetConfigFields(h ResourceHook) ResourceHookOption {
	return func(hooks *ResourceHooks) { hooks.AfterSetConfigFields = h }
}

func WithDescribeInSdk(h ResourceHook) ResourceHookOption {
	return func(hooks *ResourceHooks) { hooks.DescribeInSdk = h }
}

func WithHandleExternalChanges(h ResourceHook) ResourceHookOption {
	return func(hooks *ResourceHooks) { hooks.HandleExternalChanges = h }
}

func WithHandleExternalChangesInDescribe(h ResourceHook) ResourceHookOption {
	return func(hooks *ResourceHooks) { hooks.HandleExternalChangesInDescribe = h }
}

func WithSetStateToValuesFromConfig(h ResourceHook) ResourceHookOption {
	return func(hooks *ResourceHooks) { hooks.SetStateToValuesFromConfig = h }
}

func WithShowOutputSet(h ResourceHook) ResourceHookOption {
	return func(hooks *ResourceHooks) { hooks.ShowOutputSet = h }
}

func WithDescribeOutputSet(h ResourceHook) ResourceHookOption {
	return func(hooks *ResourceHooks) { hooks.DescribeOutputSet = h }
}

func WithSetDescribeOutput(h ResourceHook) ResourceHookOption {
	return func(hooks *ResourceHooks) { hooks.SetDescribeOutput = h }
}

func WithFqnSet(h ResourceHook) ResourceHookOption {
	return func(hooks *ResourceHooks) { hooks.FqnSet = h }
}

func WithSetConfigFields(h ResourceHook) ResourceHookOption {
	return func(hooks *ResourceHooks) { hooks.SetConfigFields = h }
}

func WithHierarchyRename(h ResourceHook) ResourceHookOption {
	return func(hooks *ResourceHooks) { hooks.HierarchyRename = h }
}

// WithSuspendForAlter switches the generated suspend guard of Update. It is generated or omitted: Generated suspends the
// object declared in Object.SuspendForAlter before the alters and brings it back after them.
func WithSuspendForAlter(h ResourceHook) ResourceHookOption {
	return func(hooks *ResourceHooks) { hooks.SuspendForAlter = h }
}

func WithBeforeAlter(h ResourceHook) ResourceHookOption {
	return func(hooks *ResourceHooks) { hooks.BeforeAlter = h }
}

func WithApplySetUnset(h ResourceHook) ResourceHookOption {
	return func(hooks *ResourceHooks) { hooks.ApplySetUnset = h }
}

func WithAlterSetInSdk(h ResourceHook) ResourceHookOption {
	return func(hooks *ResourceHooks) { hooks.AlterSetInSdk = h }
}

func WithAlterUnsetInSdk(h ResourceHook) ResourceHookOption {
	return func(hooks *ResourceHooks) { hooks.AlterUnsetInSdk = h }
}

func WithAfterAlter(h ResourceHook) ResourceHookOption {
	return func(hooks *ResourceHooks) { hooks.AfterAlter = h }
}

func WithSetFieldsNotSetByRead(h ResourceHook) ResourceHookOption {
	return func(hooks *ResourceHooks) { hooks.SetFieldsNotSetByRead = h }
}

// WithAfterSetFieldsNotSetByRead adds the ext call that writes the rest of the import after the generated SetFieldsNotSetByRead:
// <prefix>AfterSetFieldsNotSetByReadExt(ctx, d, meta, id, row, importPermissiveMode). The row is the SHOW row, or the DESCRIBE details
// when the import describes.
func WithAfterSetFieldsNotSetByRead(h ResourceHook) ResourceHookOption {
	return func(hooks *ResourceHooks) { hooks.AfterSetFieldsNotSetByRead = h }
}

// WithAfterHandleExternalChanges adds the ext call that handles the rest of the external changes after the generated
// HandleExternalChanges: <prefix>AfterHandleExternalChangesExt(d, row, withExternalChangesMarking).
func WithAfterHandleExternalChanges(h ResourceHook) ResourceHookOption {
	return func(hooks *ResourceHooks) { hooks.AfterHandleExternalChanges = h }
}

// WithAfterHandleExternalChangesInDescribe adds the ext call that handles the rest of the DESCRIBE values after the generated one.
func WithAfterHandleExternalChangesInDescribe(h ResourceHook) ResourceHookOption {
	return func(hooks *ResourceHooks) { hooks.AfterHandleExternalChangesInDescribe = h }
}

func WithShowByIdInSdk(h ResourceHook) ResourceHookOption {
	return func(hooks *ResourceHooks) { hooks.ShowByIdInSdk = h }
}

func WithDropSafelyInSdk(h ResourceHook) ResourceHookOption {
	return func(hooks *ResourceHooks) { hooks.DropSafelyInSdk = h }
}

func WithStateUpgraders(h ResourceHook) ResourceHookOption {
	return func(hooks *ResourceHooks) { hooks.StateUpgraders = h }
}

func WithIdentitySchema(h ResourceHook) ResourceHookOption {
	return func(hooks *ResourceHooks) { hooks.IdentitySchema = h }
}

func WithAttributesSchema(h ResourceHook) ResourceHookOption {
	return func(hooks *ResourceHooks) { hooks.AttributesSchema = h }
}

func WithFqnSchema(h ResourceHook) ResourceHookOption {
	return func(hooks *ResourceHooks) { hooks.FqnSchema = h }
}

func WithShowOutputSchema(h ResourceHook) ResourceHookOption {
	return func(hooks *ResourceHooks) { hooks.ShowOutputSchema = h }
}

func WithDescribeOutputSchema(h ResourceHook) ResourceHookOption {
	return func(hooks *ResourceHooks) { hooks.DescribeOutputSchema = h }
}

func WithApplyParametersCreate(h ResourceHook) ResourceHookOption {
	return func(hooks *ResourceHooks) { hooks.ApplyParametersCreate = h }
}

func WithShowParametersInSdk(h ResourceHook) ResourceHookOption {
	return func(hooks *ResourceHooks) { hooks.ShowParametersInSdk = h }
}

func WithParametersDetailsFromRaw(h ResourceHook) ResourceHookOption {
	return func(hooks *ResourceHooks) { hooks.ParametersDetailsFromRaw = h }
}

func WithSetParametersFields(h ResourceHook) ResourceHookOption {
	return func(hooks *ResourceHooks) { hooks.SetParametersFields = h }
}

func WithParametersOutputSet(h ResourceHook) ResourceHookOption {
	return func(hooks *ResourceHooks) { hooks.ParametersOutputSet = h }
}

func WithApplyParametersChanges(h ResourceHook) ResourceHookOption {
	return func(hooks *ResourceHooks) { hooks.ApplyParametersChanges = h }
}

func WithParametersAttributesSchema(h ResourceHook) ResourceHookOption {
	return func(hooks *ResourceHooks) { hooks.ParametersAttributesSchema = h }
}

func WithParametersOutputSchema(h ResourceHook) ResourceHookOption {
	return func(hooks *ResourceHooks) { hooks.ParametersOutputSchema = h }
}

func WithParametersFieldNames(h ResourceHook) ResourceHookOption {
	return func(hooks *ResourceHooks) { hooks.ParametersFieldNames = h }
}

func WithParametersCustomDiff(h ResourceHook) ResourceHookOption {
	return func(hooks *ResourceHooks) { hooks.ParametersCustomDiff = h }
}

func WithCustomizeDiff(h ResourceHook) ResourceHookOption {
	return func(hooks *ResourceHooks) { hooks.CustomizeDiff = h }
}

func WithConstructor(h ResourceHook) ResourceHookOption {
	return func(hooks *ResourceHooks) { hooks.Constructor = h }
}
