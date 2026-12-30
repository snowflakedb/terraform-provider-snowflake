package gen

import (
	"fmt"
	"log"
	"slices"
	"strconv"
	"strings"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/ssot/defs"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/collections"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/genhelpers"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/ssot"
)

type ResourceModel struct {
	Name                                string
	NamePlural                          string
	DescribeFailRead                    bool
	DescribeUsesShowId                  bool
	HasPartialOnUpdate                  bool
	AdditionalDescribeOutputDescription string
	DescribeDetailsName                 string
	IdType                              string
	PreviewFeature                      bool
	CreateDoc                           string
	ResourceDescription                 string
	SupportsRenameTo                    bool
	AdditionalIdentityNameDescription   string
	ShowColumns                         []ssot.Column
	// DerivedAttributes are the attributes computed from a SHOW column, see DerivedAttributeModel.
	DerivedAttributes          []DerivedAttributeModel
	DescribeColumns            []ssot.Column
	SdkCreateRequestObjectName string
	VariantOf                  *ssot.Object
	// ShowRowType is the SDK type of the SHOW row that the generated functions take, see ssot.Object.ShowRowName.
	ShowRowType string
	Attributes  []ResourceAttribute
	// Identity is the name, database, and schema fields of the identifier, in New<IdType> argument order.
	Identity []ssot.ClassifiedField
	// ComputedAttributes are the SHOW-sourced computed-only schema fields.
	ComputedAttributes []ResourceAttribute
	// ConfigFieldSets and ComputedFieldSets are the SHOW values that SetConfigFields copies into state, see configFieldSets.
	ConfigFieldSets   []ConfigFieldSet
	ComputedFieldSets []ConfigFieldSet
	// DescribeFieldSets are the DESCRIBE values that the generated HandleExternalChangesInDescribe writes into state, see describeFieldSets.
	DescribeFieldSets []ConfigFieldSet
	// ShowSchemaOwner is the object whose generated SHOW schema and mapper this resource uses. A variant that reuses its base uses the base.
	ShowSchemaOwner           string
	AttributesModification    bool
	ObjectType                string
	Hooks                     ssot.ResourceHooks
	SchemaStateUpgraders      []ssot.StateUpgraderFunc
	AdditionalCustomizeDiffs  []ssot.CustomizeDiffFunc
	ImportPermissiveModeInExt bool
	// ProviderRegistration is registration.Production or registration.Acceptance. Empty leaves the constructor unregistered.
	ProviderRegistration string
	// ParameterHooks are the catalog parameters of the resource, in catalog order.
	ParameterHooks    []ParameterHookModel
	BeforeCreateSteps BeforeCreateSteps
	// SuspendForAlter is the data of WithSuspendForAlter(Generated()). See SuspendForAlterModel.
	SuspendForAlter  *SuspendForAlterModel
	AfterCreateSteps AfterCreateSteps
	AlterStatements  AlterStatementsModel
	// SdkMethods are the SDK methods that the generated hooks call.
	SdkMethods SdkMethodsModel
	*genhelpers.PreambleModel
}

// SdkMethodsModel are the SDK methods that the generated CREATE, DESCRIBE and ALTER hooks call. An object calls Create, Describe and
// Alter. A variant of an object that emits its statements per variant (SdkCreateForVariants, SdkDescribeDetailsForVariants,
// SdkAlterForVariants) calls the method of the variant, such as CreateEmail, DescribeEmailDetails, and AlterEmail.
type SdkMethodsModel struct {
	Create   string
	Describe string
	Alter    string
	// AlterRequestStem is the name that NewAlter<stem>Request is built from. The SET and UNSET requests keep AlterStatementsModel.Stem.
	AlterRequestStem string
}

func newSdkMethodsModel(obj ssot.Object) SdkMethodsModel {
	methods := SdkMethodsModel{Create: "Create", Describe: "Describe", Alter: "Alter", AlterRequestStem: obj.AlterOwner().Name}
	// With SdkDescribeDetailsMethod, Describe returns the rows and DescribeDetails the parsed details.
	if obj.SdkConfig().DescribeDetailsMethod {
		methods.Describe = "DescribeDetails"
	}
	base := obj.VariantBase()
	// Describe returns the raw rows of a property-list DESCRIBE, and DescribeDetails the parsed details that the resource reads.
	if obj.SdkConfig().DescribeDetailsMethod || (base != nil && base.SdkConfig().DescribeDetailsMethod) {
		methods.Describe = "DescribeDetails"
	}
	if base == nil {
		return methods
	}
	baseConfig := base.SdkConfig()
	if baseConfig.CreateForVariants && obj.HasCreateSpec() {
		methods.Create = obj.VariantCreateMethod(base.Name)
	}
	if baseConfig.DescribeDetailsForVariants && obj.SdkConfig().DescribeDetails {
		methods.Describe = "Describe" + obj.VariantStem(base.Name) + "Details"
	}
	if baseConfig.AlterForVariants && obj.HasAlterSpec() {
		methods.Alter = obj.VariantAlterMethod(base.Name)
		methods.AlterRequestStem = obj.Name
		if stem := obj.RequestObjectName(); stem != "" {
			methods.AlterRequestStem = stem
		}
	}
	return methods
}

// SuspendForAlterModel is the data of the generated suspend guard of Update. suspend_for_alter.tmpl calls SuspendForAlter
// (suspend_for_alter_commons.go in package resources), which suspends the object through the SDK when one of the attributes
// changes, and resume_after_alter.tmpl brings it back before the final Read.
type SuspendForAlterModel struct {
	// When are the Terraform names of the attributes whose change needs the suspension, see ssot.Object.SuspendForAlterWhen.
	When []string
	// Enabled is the Terraform name of the bool attribute that owns the state. After a successful update the object is resumed
	// when it is true. Empty restores the state the object had before, through the function the SDK returned.
	Enabled string
	// NeededExt calls <prefix>SuspendForAlterNeededExt(d) to decide whether the change needs the suspension.
	NeededExt bool
}

// AfterCreateSteps are the data of the generated AfterCreate. Each kind of step has its own list here and its own block
// in after_create.tmpl. To set another kind of attribute after create, add a list and a block.
type AfterCreateSteps struct {
	// AlterKeywords call an ALTER keyword when a bool attribute is true, such as RESUME for enabled.
	AlterKeywords []AfterCreateAlterKeyword
}

// AfterCreateAlterKeyword calls ALTER <Keyword> after create when the bool attribute is true.
type AfterCreateAlterKeyword struct {
	// Attribute is the Terraform name of the bool attribute.
	Attribute string
	// Keyword is the SQL keyword, such as RESUME.
	Keyword string
	// Field is the Go field of the ALTER request, such as Resume.
	Field string
}

// BeforeCreateSteps are the data of the generated BeforeCreate. Each kind of step has its own field here and its own block
// in before_create.tmpl. To run another kind of step before create, add a field and a block.
type BeforeCreateSteps struct {
	// AdoptExisting adopts an object that Snowflake creates itself, such as the PUBLIC schema, instead of creating it.
	AdoptExisting *BeforeCreateAdoptExisting
}

// BeforeCreateAdoptExisting updates an existing object instead of creating it when the identity name is one of Names.
type BeforeCreateAdoptExisting struct {
	// Names are compared to the identity name ignoring case and outer spaces.
	Names []string
	// ObjectWords is the lowercase object type for the log, such as schema.
	ObjectWords string
}

// AlterStatementsModel lists the fields of the resource ext request struct that hold one ALTER statement each.
// Set and Unset are in send order: the statements of the SSOT definition first, the main set and unset last.
// Requests is Set, then Unset, with the SDK request kind of each field.
type AlterStatementsModel struct {
	// Stem is the SDK request stem of the ALTER, SET and UNSET requests. A variant without an ALTER spec of its own uses
	// the name of its base (ssot.Object.AlterOwner).
	Stem     string
	Set      []string
	Unset    []string
	Requests []AlterStatementRequest
	// SetRequired are the schema keys of the string attributes that every SET has to carry. The SET request takes them
	// from the configuration when it is built, and the SET is sent when one of them changed too.
	SetRequired []string
}

// SetRequiredArgs are the arguments of the SET request constructor.
func (m AlterStatementsModel) SetRequiredArgs() string {
	return strings.Join(collections.Map(m.SetRequired, func(key string) string { return fmt.Sprintf("d.Get(%q).(string)", key) }), ", ")
}

// SetRequiredChanged is the condition that a required SET attribute changed, and ends with the operator that joins it to the next condition.
func (m AlterStatementsModel) SetRequiredChanged() string {
	return strings.Join(collections.Map(m.SetRequired, func(key string) string { return fmt.Sprintf("d.HasChange(%q) ||", key) }), " ")
}

type AlterStatementRequest struct {
	Field string
	// Kind is the SDK request stem: Set or Unset.
	Kind string
}

func newAlterStatementsModel(obj ssot.Object) AlterStatementsModel {
	obj = obj.AlterOwner()
	// A group is a field in declaration order. The main group is the bare set (unset). A block without one sends an empty
	// main request last, which carries the parameters.
	fields := func(main string, groups []ssot.AlterGroupSpec, hasBlock bool) []string {
		// An object whose ALTER spec has no such block has no such request, such as a SET-only object.
		if obj.HasAlterSpec() && !hasBlock {
			return nil
		}
		names := collections.Map(groups, func(group ssot.AlterGroupSpec) string { return main + group.Name })
		if !slices.ContainsFunc(groups, func(group ssot.AlterGroupSpec) bool { return group.Name == ssot.MainAlterGroup }) {
			names = append(names, main)
		}
		return names
	}
	model := AlterStatementsModel{
		Stem:  obj.SdkAlterStem(),
		Set:   fields("set", obj.AlterSetGroups(), obj.HasAlterSetBlock()),
		Unset: fields("unset", obj.AlterUnsetGroups(), obj.HasAlterUnsetBlock()),
	}
	for _, attr := range obj.RequiredSetAttributes() {
		if attr.SdkType() != ssot.AttrString || len(obj.AlterSetGroups()) != 1 || obj.AlterSetGroups()[0].Name != ssot.MainAlterGroup {
			panic(fmt.Sprintf("object %q: required SET attribute %q has to be a string in the main group, the only group of the SET block", obj.Name, attr.Name))
		}
		model.SetRequired = append(model.SetRequired, attr.Name)
	}
	for _, field := range model.Set {
		model.Requests = append(model.Requests, AlterStatementRequest{Field: field, Kind: "Set"})
	}
	for _, field := range model.Unset {
		model.Requests = append(model.Requests, AlterStatementRequest{Field: field, Kind: "Unset"})
	}
	return model
}

// parameterHooks returns the catalog parameters for the object's parameter level, in catalog order.
func parameterHooks(obj ssot.Object) []ParameterHookModel {
	return collections.Map(defs.ResourceParameters(obj), newParameterHookModel)
}

// resourceIdentityFields are the identifier fields of the resource. An object without an IdType is an account object.
func resourceIdentityFields(obj ssot.Object) []ssot.ClassifiedField {
	if obj.IdType == "" {
		obj.IdType = "AccountObjectIdentifier"
	}
	return ssot.IdentityFields(obj)
}

func (m ResourceModel) Prefix() string {
	return genhelpers.FirstLetterLowercase(m.Name)
}

// AlterRequestsType is the struct that holds the SET and UNSET requests of the update. The generated ApplySetUnset
// declares it in the generated file, with one field per group of the ALTER spec. An object that keeps ApplySetUnset
// in the ext file declares the struct there, because it may carry more than the groups.
func (m ResourceModel) AlterRequestsType() string {
	if m.Hooks.ApplySetUnset.Generate {
		return m.Prefix() + "AlterRequests"
	}
	return m.Prefix() + "AlterRequestsExt"
}

// ReadCollectsDiags reports whether the generated Read gathers diagnostics from hooks (diags) and returns them at the end.
func (m ResourceModel) ReadCollectsDiags() bool {
	return m.ExternalChangesInDescribe() || m.Hooks.AfterShowById.Present
}

// ExternalChangesInDescribe reports whether Read compares the DESCRIBE output with the config to detect external changes.
func (m ResourceModel) ExternalChangesInDescribe() bool {
	return m.Hooks.HandleExternalChangesInDescribe.Present && m.Hooks.DescribeInSdk.Present
}

// DescribeDetailsType is the SDK type of the DESCRIBE details that the resource reads.
func (m ResourceModel) DescribeDetailsType() string {
	if m.DescribeDetailsName != "" {
		return m.DescribeDetailsName
	}
	return m.Name + "Details"
}

// HierarchyRenameParents reports whether the generated Update moves a schema object to another database or schema.
func (m ResourceModel) HierarchyRenameParents() bool {
	return m.HierarchyRenameName() && (m.IdType == "SchemaObjectIdentifier" || m.IdType == "SchemaObjectIdentifierWithArguments")
}

// HierarchyRenameName reports whether the generated Update renames the object name.
func (m ResourceModel) HierarchyRenameName() bool {
	return m.Hooks.HierarchyRename.Generate && m.SupportsRenameTo
}

// ShowObjectName is the name of the SDK object type. A variant's is the parent type.
func (m ResourceModel) ShowObjectName() string {
	if m.VariantOf != nil && m.VariantOf.Name != "" {
		return m.VariantOf.Name
	}
	return m.Name
}

func (m ResourceModel) EffectiveSdkCreateRequestObjectName() string {
	if m.SdkCreateRequestObjectName != "" {
		return m.SdkCreateRequestObjectName
	}
	return m.Name
}

func (m ResourceModel) EffectiveSdkParametersObjectName() string {
	if m.VariantOf != nil {
		return m.VariantOf.Name
	}
	return m.Name
}

// EffectiveSdkAlterObjectName is the SET and UNSET request stem.
// A variant of a base that emits an ALTER for each variant (SdkAlterForVariants) uses its own name, so WarehouseAdaptive is WarehouseAdaptiveSetRequest.
// A variant of a base that does not uses the requests of the base ALTER, so ProcedureJavascript is ProcedureSetRequest.
func (m ResourceModel) EffectiveSdkAlterObjectName() string {
	if m.VariantOf != nil && !m.VariantOf.SdkConfig().AlterForVariants {
		return m.SdkMethods.AlterRequestStem
	}
	return m.Name
}

func (m ResourceModel) AdditionalDescribeOutputArg() string {
	if m.AdditionalDescribeOutputDescription == "" {
		return ""
	}
	return ", " + strconv.Quote(m.AdditionalDescribeOutputDescription)
}

func (m ResourceModel) ParseIdFunc() string {
	if m.Hooks.ParseId.Generate {
		return m.Prefix() + "ParseId"
	}
	return m.Prefix() + "ParseIdExt"
}

func (m ResourceModel) HasUpdateCalls() bool {
	for _, attr := range m.Attributes {
		if attr.UpdateCall != nil {
			return true
		}
	}
	return false
}

// RequiresUpdate reports whether the schema has a field Terraform can change in place.
// An Update function is rejected when every field is ForceNew or computed without Optional.
func (m ResourceModel) RequiresUpdate() bool {
	if m.Hooks.IdentitySchema.Present && !m.Hooks.IdentitySchema.Generate {
		return true
	}
	if m.Hooks.AttributesSchema.Present && !m.Hooks.AttributesSchema.Generate {
		return true
	}
	if m.AttributesModification {
		return true
	}
	if m.Hooks.ParametersAttributesSchema.Present {
		return true
	}
	if m.Hooks.IdentitySchema.Generate && m.SupportsRenameTo {
		return true
	}
	for _, attr := range m.Attributes {
		if !attr.ForceNew {
			return true
		}
	}
	return false
}

func ModelFromInputObject(input ResourceObject, preamble *genhelpers.PreambleModel, _ *log.Logger) ResourceModel {
	hooks := input.Hooks()
	resourceAttributes := input.ResourceAttributes()
	attributes := applyResourceAttributeRules(input.IdType, resourceAttributes)
	pairs := pairAttributes(resourceAttributes, attributes)
	applyValidationGroups(input.ValidationGroups(), attributes)
	if hooks.NewCreateRequest.Generate || hooks.ApplyCreateOptionals.Generate {
		attachCreateMappings(input.Name, pairs)
	}
	if hooks.ApplySetUnset.Generate {
		attachUpdateMappings(input.Object, pairs)
	}
	model := ResourceModel{
		Name:                                input.Name,
		NamePlural:                          input.NamePlural,
		DescribeFailRead:                    input.DescribeFailRead,
		DescribeUsesShowId:                  input.DescribeUsesShowId,
		HasPartialOnUpdate:                  input.HasPartialOnUpdate,
		AdditionalDescribeOutputDescription: input.AdditionalDescribeOutputDescription,
		DescribeDetailsName:                 input.DescribeDetailsName,
		IdType:                              input.IdType,
		PreviewFeature:                      input.PreviewFeature,
		CreateDoc:                           input.CreateDocURL(),
		ResourceDescription:                 input.ResourceDescription,
		SupportsRenameTo:                    input.SupportsRenameTo,
		AdditionalIdentityNameDescription:   input.AdditionalIdentityNameDescription,
		ShowColumns:                         input.Object.OutputColumns(ssot.ShowOutput),
		DescribeColumns:                     input.Object.OutputColumns(ssot.DescribeOutput),
		SdkCreateRequestObjectName:          input.RequestObjectName(),
		VariantOf:                           input.VariantBase(),
		ShowRowType:                         input.ShowRowName(),
		Attributes:                          attributes,
		Identity:                            resourceIdentityFields(input.Object),
		ShowSchemaOwner:                     input.SchemaShowOwnerName(),
		AttributesModification:              input.AttributesModification,
		ObjectType:                          input.ObjectType(),
		Hooks:                               hooks,
		SchemaStateUpgraders:                input.SchemaStateUpgraders,
		AdditionalCustomizeDiffs:            input.AdditionalCustomizeDiffs,
		ImportPermissiveModeInExt:           input.ImportPermissiveModeInExt,
		ProviderRegistration:                ssot.ObjectGenerators(input.Generators...).Resource.ProviderRegistration.RegistrationIdent(),
		ParameterHooks:                      parameterHooks(input.Object),
		BeforeCreateSteps:                   beforeCreateSteps(input.Object),
		SuspendForAlter:                     suspendForAlterModel(input.Object),
		AfterCreateSteps:                    afterCreateSteps(input.Object, resourceAttributes),
		AlterStatements:                     newAlterStatementsModel(input.Object),
		SdkMethods:                          newSdkMethodsModel(input.Object),
		PreambleModel:                       preamble,
	}
	if computed, columns := showComputedAttributes(input.Object); len(computed) > 0 {
		if !hooks.ShowByIdSafelyInSdk.Present {
			panic(fmt.Sprintf("object %q: computed attributes are set from SHOW and need ShowByIdSafelyInSdk", input.Name))
		}
		model.ComputedAttributes = collections.Map(computed, func(attr ssot.Attribute) ResourceAttribute {
			return computedResourceAttribute(input.Name, attr)
		})
		model.ComputedFieldSets = computedFieldSets(input.Object, columns)
	}
	model.DerivedAttributes = derivedAttributeModels(input.Object, attributes, model.ShowColumns)
	model.applyReadFromShow(pairs)
	model.applyDerivedOutputDiffSuppress(pairs)
	model.ConfigFieldSets = configFieldSets(input.Object, model)
	model.DescribeFieldSets = describeFieldSets(input.Object, model)
	if model.comparesNoShowColumn() {
		model.Hooks = input.Hooks(ssot.WithHandleExternalChanges(ssot.Omitted()))
	}
	// Building the mappings panics when a generated hook cannot describe a column.
	model.ShowExternalChanges()
	model.DescribeExternalChanges()
	model.IdentityStateSets()
	model.ImportAttributeSets()
	model.DescribeStateSets()
	return model
}

// afterCreateSteps collects the SetAfterCreate attributes. A bool calls the ALTER keyword linked to true, because CREATE
// leaves the object in the false state. Validation rejects any other SetAfterCreate attribute for now.
func afterCreateSteps(obj ssot.Object, attributes []ssot.Attribute) AfterCreateSteps {
	var steps AfterCreateSteps
	for _, attribute := range attributes {
		if !attribute.SetAfterCreate {
			continue
		}
		if clause, ok := obj.LinkedAlterKeyword(attribute.Name, true); ok {
			steps.AlterKeywords = append(steps.AlterKeywords, AfterCreateAlterKeyword{
				Attribute: attribute.Name,
				Keyword:   clause.SQL,
				Field:     genhelpers.SqlToGoName(clause.SQL, true),
			})
		}
	}
	return steps
}

func beforeCreateSteps(obj ssot.Object) BeforeCreateSteps {
	var steps BeforeCreateSteps
	if len(obj.IdentityNamesCreatedBySnowflake) > 0 {
		steps.AdoptExisting = &BeforeCreateAdoptExisting{
			Names:       obj.IdentityNamesCreatedBySnowflake,
			ObjectWords: strings.ToLower(obj.ObjectType()),
		}
	}
	return steps
}

func suspendForAlterModel(obj ssot.Object) *SuspendForAlterModel {
	if obj.SuspendForAlter == nil {
		return nil
	}
	model := &SuspendForAlterModel{When: obj.SuspendForAlterWhen(), NeededExt: obj.SuspendForAlter.NeededExt}
	if obj.SuspendForAlter.Enabled != nil {
		model.Enabled = obj.SuspendForAlter.Enabled.Name
	}
	return model
}

// findColumn is the column with the attribute name. A resource attribute and its SHOW or DESCRIBE column are one
// attribute, so they share Name.
func findColumn(columns []ssot.Column, name string) (ssot.Column, bool) {
	for _, column := range columns {
		if column.Attr.Name == name {
			return column, true
		}
	}
	return ssot.Column{}, false
}

func (m ResourceModel) applyReadFromShow(pairs []attributePair) {
	for _, pair := range pairs {
		_, hasShowColumn := findAttributeColumn(m.ShowColumns, pair.def.Name, pair.def.EffectiveShowName())
		pair.out.ReadFromShow = readFromShow(pair.def, hasShowColumn) || m.readsDerivedAttribute(pair.def)
		pair.out.HasSnowflakeDefault = pair.def.HasSnowflakeDefault
		pair.out.ShowValueAdjusted = pair.def.ShowValueAdjusted
		pair.out.FixedValue = pair.def.FixedValue
		pair.out.ShowKey = pair.def.EffectiveShowName()
		pair.out.ConvertsInPlace = pair.def.UpdateMapping != nil
	}
}
