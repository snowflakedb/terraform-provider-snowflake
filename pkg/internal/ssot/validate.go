package ssot

import (
	"fmt"
	"go/token"
	"slices"
	"strings"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/collections"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/genhelpers"
)

// TODO [next PRs]: replace panics with errors and handle them higher up;
// genhelpers does not yet have a uniform way to surface generator validation failures.
func ValidateObject(obj Object) {
	if obj.Name == "" {
		panic("ssot object has empty Name")
	}
	attrs := make(map[string]struct{})
	sqlOnly := make(map[string]struct{})
	seen := make(map[string]struct{})
	for _, a := range obj.Attributes {
		if marker := a.ClauseMarkerName(); marker != "" {
			panic(fmt.Sprintf("object %q: %s is not an attribute", obj.Name, marker))
		}
		if a.Name == "" {
			panic(fmt.Sprintf("object %q: attribute has empty Name", obj.Name))
		}
		if a.Readonly {
			panic(fmt.Sprintf("object %q: CREATE/ALTER attribute %q is marked Readonly", obj.Name, a.Name))
		}
		if a.SqlOnly && (!a.CreateSql.Present || a.CreateSql.Kind != SqlKindStatic || a.SetSql.Present || a.UnsetSql.Present) {
			panic(fmt.Sprintf("object %q: SQL-only attribute %q needs a static CREATE clause", obj.Name, a.Name))
		}
		if _, dup := seen[a.Name]; dup {
			panic(fmt.Sprintf("object %q: duplicate attribute %q", obj.Name, a.Name))
		}
		seen[a.Name] = struct{}{}
		attrs[a.Name] = struct{}{}
		if a.SqlOnly {
			sqlOnly[a.Name] = struct{}{}
		}
		validateSdkString(obj, a)
		validateBooleanStringDefault(obj, a)
		validateBounds(obj, a)
		validateNestedAttribute(obj, a)
		validateAttribute(obj, a)
		validateSqlClauses(obj, a)
		validateAttributeOptions(obj.Name, a, false)
	}
	validateCreateSpec(obj, attrs)
	validateObjectValidations(obj)
	switch {
	case obj.Variant != nil:
		if obj.BaseVariant != nil {
			panic(fmt.Sprintf("object %q: Variant and BaseVariant are both set", obj.Name))
		}
		if obj.Variant.Of == nil || obj.Variant.Of.Name == "" {
			panic(fmt.Sprintf("object %q: Variant.Of needs a base", obj.Name))
		}
		if obj.Create.Sql != "" {
			panic(fmt.Sprintf("object %q: variant CREATE words are Variant.CreateName", obj.Name))
		}
	case obj.Create.WithoutOrReplace:
		panic(fmt.Sprintf("object %q: Create.WithoutOrReplace is for a variant", obj.Name))
	}
	for _, show := range obj.ShowVariants() {
		if show == nil || show.VariantBase() == nil || show.VariantBase().Name != obj.Name {
			panic(fmt.Sprintf("object %q: every ShowVariants entry must be a variant of it", obj.Name))
		}
	}
	// A variant without its own ALTER is updated through the ALTER of its base, which sends the SET and UNSET clauses.
	if obj.VariantBase() == nil || obj.HasAlterSpec() {
		validateSqlSequence(obj, "SET", obj.SetAttributes(), attrs, func(attr Attribute) SqlClause { return attr.SetSql })
		validateSqlSequence(obj, "UNSET", obj.UnsetAttributes(), attrs, func(attr Attribute) SqlClause { return attr.UnsetSql })
	}
	validateAlterSpec(obj)
	validateAlterGroups(obj)
	validateCustomOperations(obj, attrs)
	validateCustomInterfaceMethods(obj)
	for _, a := range obj.Attributes {
		if a.CreateOnly && (a.Type != AttrBool || a.Required) {
			panic(fmt.Sprintf("object %q: CreateOnly attribute %q must be an optional bool", obj.Name, a.Name))
		}
		if a.NativeBool && a.Type != AttrBool {
			panic(fmt.Sprintf("object %q: NativeBool attribute %q must be a bool", obj.Name, a.Name))
		}
		if a.BoolTrueValue != "" && !a.StoredAsText {
			panic(fmt.Sprintf("object %q: attribute %q sets BoolTrueValue without StoredAsText", obj.Name, a.Name))
		}
		if a.IsFixed() && a.SqlOnly {
			panic(fmt.Sprintf("object %q: fixed attribute %q is a resource attribute", obj.Name, a.Name))
		}
		if a.IsFixed() && a.Required {
			panic(fmt.Sprintf("object %q: fixed attribute %q is not required", obj.Name, a.Name))
		}
		if a.IsFixed() && (a.SetSql.Present || a.UnsetSql.Present) {
			panic(fmt.Sprintf("object %q: fixed attribute %q is not set or unset", obj.Name, a.Name))
		}
	}
	nested := nestedAttributeNames(obj)
	validateColumnList(obj, "SHOW", obj.Show.Columns, attrs, sqlOnly, nested)
	validateColumnList(obj, "DESCRIBE", obj.Describe.Columns, attrs, sqlOnly, nested)
	validateColumnList(obj, "DESCRIBE rows", obj.DescribeRows.Columns, attrs, sqlOnly, nested)
	validateSchemaKeys(obj, obj.Name, obj.PairedShowColumns())
	validateSchemaKeys(obj, obj.DescribePlainName(), obj.PairedDescribeColumns())
	validateDescribeRows(obj)
	validateDescribeDetails(obj)
	validateDescribePlainOnlyFields(obj)
	validateDescribeDetailsFromIdentifier(obj)
	validateShowPlainOnlyFields(obj)
	validateShowByIDFromIdentifier(obj)
	g := ObjectGenerators(obj.Generators...)
	validateGeneratorSkips(obj, "object-assertion", "SHOW", g.ObjectAssert.Show, obj.PairedShowColumns(), g.ObjectAssert.ShowSkipFields)
	validateGeneratorSkips(obj, "object-assertion", "DESCRIBE", g.ObjectAssert.Describe, obj.Describe.Columns, g.ObjectAssert.DescribeSkipFields)
	validateGeneratorSkips(obj, "object-assertion nested", "SHOW", g.ObjectAssert.Show, obj.Show.Columns, nestedAttributes(g.ObjectAssert.ShowNestedFields))
	validateGeneratorSkips(obj, "object-assertion nested", "DESCRIBE", g.ObjectAssert.Describe, obj.Describe.Columns, nestedAttributes(g.ObjectAssert.DescribeNestedFields))
	validateGeneratorSkips(obj, "show-output", "SHOW", g.ShowOutputAssert.Show, obj.PairedShowColumns(), g.ShowOutputAssert.ShowSkipFields)
	validateGeneratorSkips(obj, "show-output", "DESCRIBE", g.ShowOutputAssert.Describe, obj.Describe.Columns, g.ShowOutputAssert.DescribeSkipFields)
	obj.ShowFromBase()
	if g.Schema.UsedAsListEntry && len(obj.DescribeRows.Columns) == 0 {
		panic(fmt.Sprintf("object %q: schema used as a list entry needs DESCRIBE rows", obj.Name))
	}
	validateShowReuse(obj, g)
	validateShowOutputAssertReuse(obj, g)
	obj.ParameterAssertionNames()
	validateSchemaStateUpgraders(obj)
	validateCustomizeDiff(obj)
	validateResourceParameters(obj)
	validateSetAfterCreate(obj)
	validateIdentityNamesCreatedBySnowflake(obj)
	validateSuspendForAlter(obj)
	validateDerivedAttributes(obj)
	validateShowValueAdjusted(obj)
	validateConstructor(obj)
	validateDataSource(obj, g)
	validateIntegrationTests(obj, g)
	validateProviderRegistration(obj, g)
}

// validateProviderRegistration rejects a constructor that asks for both providers, and a registration on a generator that is off.
func validateProviderRegistration(obj Object, g Generators) {
	validateOneProviderRegistration(obj, "resource", g.Resource.Enabled, g.Resource.ProviderRegistration, g.Resource.providerRegistrationConflict)
	validateOneProviderRegistration(obj, "datasource", g.DataSource.Enabled, g.DataSource.ProviderRegistration, g.DataSource.providerRegistrationConflict)
}

func validateOneProviderRegistration(obj Object, kind string, enabled bool, target ProviderRegistration, conflict bool) {
	if conflict {
		panic(fmt.Sprintf("object %q: %s registers in both the acceptance provider and the production provider", obj.Name, kind))
	}
	if target != ProviderRegistrationNone && !enabled {
		panic(fmt.Sprintf("object %q: %s provider registration needs the generator enabled", obj.Name, kind))
	}
}

// validateDataSource rejects data source settings that cannot take effect.
func validateDataSource(obj Object, g Generators) {
	if len(obj.DataSourceHooks) > 0 {
		if !g.DataSource.Enabled {
			panic(fmt.Sprintf("object %q: DataSourceHooks need WithDataSource()", obj.Name))
		}
		if obj.VariantBase() != nil {
			panic(fmt.Sprintf("object %q: DataSourceHooks belong to the base, a variant is covered by it", obj.Name))
		}
	}
	validateDataSourceModel(obj, g)
	if !g.DataSource.Enabled || obj.VariantBase() != nil {
		return
	}
	hooks := obj.EffectiveDataSourceHooks()
	if method := g.DataSource.DescribeMethod; method != "" {
		op := obj.customOperation(method)
		if op == nil {
			panic(fmt.Sprintf("object %q: DataSourceDescribeMethod %q is not a custom operation", obj.Name, method))
		}
		if op.Paired == nil {
			panic(fmt.Sprintf("object %q: DataSourceDescribeMethod %q needs paired DESCRIBE rows", obj.Name, method))
		}
	} else if (hooks.DescribeInSdk.Generate || hooks.DescribeOutputSchema.Generate) && !obj.HasDataSourceDescribe() {
		panic(fmt.Sprintf("object %q: the generated data source describe needs SdkDescribe() and DESCRIBE columns, or DataSourceDescribeMethod", obj.Name))
	}
	if hooks.DescribeInSdk.Generate && hooks.DescribeOutputSet.Generate && obj.DataSourceDescribe().Method == "Describe" && len(obj.DescribeRows.Columns) > 0 {
		panic(fmt.Sprintf("object %q: the generated data source describe of a property-list DESCRIBE needs SdkDescribeDetailsMethod()", obj.Name))
	}
	if hooks.ShowParametersInSdk.Generate && !obj.HasDataSourceParameters() {
		panic(fmt.Sprintf("object %q: the generated data source parameters need SdkShowParameters()", obj.Name))
	}
	if hooks.DescribeInSdk.Present && !obj.HasDataSourceDescribe() {
		panic(fmt.Sprintf("object %q: the data source describe step needs SdkDescribe() and DESCRIBE columns, or DataSourceDescribeMethod", obj.Name))
	}
	if hooks.ShowParametersInSdk.Present && !obj.HasDataSourceParameters() {
		panic(fmt.Sprintf("object %q: the data source parameters step needs SdkShowParameters()", obj.Name))
	}
	validateDataSourceAssertions(obj, g, hooks)
}

// validateDataSourceModel rejects a data source model builder for a data source whose top-level attributes are not all known:
// hand-written filters or switches, or an additional schema.
func validateDataSourceModel(obj Object, g Generators) {
	if !g.DataSourceModel.Enabled || !g.DataSource.Enabled {
		return
	}
	hooks := obj.EffectiveDataSourceHooks()
	if hooks.FiltersSchema.Present && !hooks.FiltersSchema.Generate {
		panic(fmt.Sprintf("object %q: WithDataSourceModel() needs the generated data source filters schema", obj.Name))
	}
	if hooks.SwitchesSchema.Present && !hooks.SwitchesSchema.Generate {
		panic(fmt.Sprintf("object %q: WithDataSourceModel() needs the generated data source switches schema", obj.Name))
	}
	if hooks.AdditionalSchema.Present {
		panic(fmt.Sprintf("object %q: WithDataSourceModel() does not know the attributes of the data source additional schema", obj.Name))
	}
}

// validateDataSourceAssertions rejects a generated data source whose outputs have no assertion generator. The data source
// assertion constructors are emitted by those generators, so without them the data source has no constructors.
func validateDataSourceAssertions(obj Object, g Generators, hooks DataSourceHooks) {
	if obj.DataSourceAssertName() == "" {
		return
	}
	if obj.HasShowOutput() && !g.ShowOutputAssert.Show {
		panic(fmt.Sprintf("object %q: the generated data source show output needs WithShowOutputAssert(ShowOutputShow())", obj.Name))
	}
	if hooks.DescribeOutputSchema.Generate && obj.HasDescribeOutput() && !g.ShowOutputAssert.Describe {
		panic(fmt.Sprintf("object %q: the generated data source describe output needs WithShowOutputAssert(ShowOutputDescribe())", obj.Name))
	}
	if hooks.ParametersOutputSchema.Generate && !g.ResourceParametersAssert.Enabled {
		panic(fmt.Sprintf("object %q: the generated data source parameters need WithResourceParametersAssert()", obj.Name))
	}
}

// validateBooleanStringDefault rejects a boolean string read from SHOW that does not set HasSnowflakeDefault. The "default" value
// of a boolean string means "use the Snowflake default", so such an attribute always has one. Reading the SHOW value straight
// into the state would replace "default" with "true" or "false" and plan a diff on every run.
func validateBooleanStringDefault(obj Object, a Attribute) {
	if a.Type != AttrBool || a.Required || a.NativeBool || a.HasSnowflakeDefault {
		return
	}
	for _, column := range obj.PairedShowColumns() {
		if column != nil && column.Name == a.Name {
			panic(fmt.Sprintf("object %q: boolean string attribute %q is a SHOW column and must set HasSnowflakeDefault", obj.Name, a.Name))
		}
	}
}

func validateAttribute(obj Object, a Attribute) {
	if a.Type == AttrIdentifier && a.IdentifierType == "" {
		name := a.Name
		if name == "" {
			name = "<elem>"
		}
		panic(fmt.Sprintf("object %q: identifier attribute %q has no IdentifierType", obj.Name, name))
	}
	if a.Type == AttrEnum {
		enum := a.ColumnEnum()
		if enum == nil || enum.Name == "" {
			name := a.Name
			if name == "" {
				name = "<elem>"
			}
			panic(fmt.Sprintf("object %q: enum attribute %q has no Enum", obj.Name, name))
		}
	}
	if a.Type == AttrEnum && a.FixedValue != "" {
		if _, ok := a.ColumnEnum().ConstantName(a.FixedValue); !ok {
			panic(fmt.Sprintf("object %q: the fixed value %q of attribute %q is not a value of the %s enum", obj.Name, a.FixedValue, a.Name, a.ColumnEnum().Name))
		}
	}
	if a.Required && a.HasSnowflakeDefault {
		panic(fmt.Sprintf("object %q: attribute %q is Required and sets HasSnowflakeDefault, which is only for an optional attribute", obj.Name, a.Name))
	}
	if a.DescribeString && a.DescribeEnum != nil {
		panic(fmt.Sprintf("object %q: attribute %q sets DescribeString and DescribeEnum", obj.Name, a.Name))
	}
	if a.DescribeEnum != nil && a.Type != AttrEnum {
		panic(fmt.Sprintf("object %q: attribute %q sets DescribeEnum and is not an enum", obj.Name, a.Name))
	}
	if a.Elem != nil {
		validateAttribute(obj, *a.Elem)
	}
	for _, child := range a.Children {
		validateAttribute(obj, child)
	}
}

// validateConstructor rejects a generated constructor that cannot build the Delete and Import contexts it implies.
func validateConstructor(obj Object) {
	hooks := DefaultResourceExtHooks(obj.ResourceHooks...)
	if !hooks.Constructor.Generate {
		if obj.ResourceDescription != "" {
			panic(fmt.Sprintf("object %q: ResourceDescription needs WithConstructor(Generated()), because only the generated constructor reads it", obj.Name))
		}
		return
	}
	if obj.IdType == "" {
		panic(fmt.Sprintf("object %q: WithConstructor(Generated()) needs IdType, because it generates Delete", obj.Name))
	}
	if !hooks.ShowByIdInSdk.Present {
		if hooks.SetFieldsNotSetByRead.Present {
			panic(fmt.Sprintf("object %q: WithConstructor(Generated()) with ShowByIdInSdk omitted uses ImportName and requires WithSetFieldsNotSetByRead(Omitted())", obj.Name))
		}
		switch obj.IdType {
		case "AccountObjectIdentifier", "DatabaseObjectIdentifier", "SchemaObjectIdentifier", "AccountIdentifier":
		default:
			panic(fmt.Sprintf("object %q: WithConstructor(Generated()) with ShowByIdInSdk omitted uses ImportName, which does not support IdType %q", obj.Name, obj.IdType))
		}
	}
	if obj.IdType == "DatabaseObjectIdentifier" && obj.SupportsRenameTo && hooks.HierarchyRename.Generate && hooks.IdentitySchema.Generate {
		panic(fmt.Sprintf("object %q: generated HierarchyRename for DatabaseObjectIdentifier only renames name in place and needs WithIdentitySchema(ExtCall()) so database stays ForceNew", obj.Name))
	}
}

func validateCustomizeDiff(obj Object) {
	hooks := DefaultResourceExtHooks(obj.ResourceHooks...)
	for _, diff := range obj.AdditionalCustomizeDiffs {
		name := string(diff)
		if name == "" {
			panic(fmt.Sprintf("object %q: AdditionalCustomizeDiffs entry is empty", obj.Name))
		}
		if !token.IsIdentifier(name) || token.IsKeyword(name) {
			panic(fmt.Sprintf("object %q: AdditionalCustomizeDiffs entry %q is not a function name", obj.Name, name))
		}
	}
	if len(obj.AdditionalCustomizeDiffs) > 0 && !hooks.CustomizeDiff.Generate {
		panic(fmt.Sprintf("object %q: AdditionalCustomizeDiffs require WithCustomizeDiff(Generated())", obj.Name))
	}
}

func validateResourceParameters(obj Object) {
	level := obj.ParameterLevel()
	seen := make(map[string]struct{}, len(obj.ResourceParameters))
	for _, p := range obj.ResourceParameters {
		if p.SqlName == "" {
			panic(fmt.Sprintf("object %q: ResourceParameters entry has empty SqlName", obj.Name))
		}
		if _, dup := seen[p.SqlName]; dup {
			panic(fmt.Sprintf("object %q: duplicate ResourceParameters entry %q", obj.Name, p.SqlName))
		}
		seen[p.SqlName] = struct{}{}
		if !slices.Contains(p.Levels, level) {
			panic(fmt.Sprintf("object %q: ResourceParameters entry %q is not in the %s catalog", obj.Name, p.SqlName, level))
		}
	}
}

// validateSetAfterCreate checks the attributes that ALTER applies after create and the keyword clauses linked to
// attributes. The generated AfterCreate is the only user of SetAfterCreate, so the two go together.
func validateSetAfterCreate(obj Object) {
	hooks := DefaultResourceExtHooks(obj.ResourceHooks...)
	for _, clause := range obj.Alter.Clauses {
		if clause.Attribute == nil {
			continue
		}
		if clause.Kind != AlterClauseKeyword {
			panic(fmt.Sprintf("object %q: ALTER clause %q links an attribute but is not a keyword", obj.Name, clause.SQL))
		}
		if !slices.ContainsFunc(obj.Attributes, func(a Attribute) bool { return a.Name == clause.Attribute.Name && a.Type == AttrBool && a.NativeBool }) {
			panic(fmt.Sprintf("object %q: ALTER keyword %q links %q, which is not a NativeBool attribute of the object", obj.Name, clause.SQL, clause.Attribute.Name))
		}
	}
	count := 0
	for _, a := range obj.Attributes {
		if !a.SetAfterCreate {
			continue
		}
		count++
		if !a.SkipCreate {
			panic(fmt.Sprintf("object %q: attribute %q is SetAfterCreate and needs SkipCreate; CREATE would set it", obj.Name, a.Name))
		}
		if a.Type != AttrBool || !a.NativeBool {
			panic(fmt.Sprintf("object %q: attribute %q is SetAfterCreate, which supports only NativeBool attributes for now; another type needs a new kind of AfterCreate step", obj.Name, a.Name))
		}
		if _, ok := obj.LinkedAlterKeyword(a.Name, true); !ok {
			panic(fmt.Sprintf("object %q: attribute %q is SetAfterCreate and needs an ALTER keyword linked to true (AlterKeywordFor)", obj.Name, a.Name))
		}
	}
	if count > 0 && !hooks.AfterCreate.Generate {
		panic(fmt.Sprintf("object %q: SetAfterCreate attributes require WithAfterCreate(Generated())", obj.Name))
	}
	if hooks.AfterCreate.Generate && count == 0 {
		panic(fmt.Sprintf("object %q: WithAfterCreate(Generated()) needs a SetAfterCreate attribute", obj.Name))
	}
}

// validateIdentityNamesCreatedBySnowflake checks the names that the generated BeforeCreate adopts. The generated
// BeforeCreate is the only user of these names, so the two go together.
func validateIdentityNamesCreatedBySnowflake(obj Object) {
	hooks := DefaultResourceExtHooks(obj.ResourceHooks...)
	names := obj.IdentityNamesCreatedBySnowflake
	for _, name := range names {
		if strings.TrimSpace(name) == "" || strings.ContainsAny(name, `"\`) {
			panic(fmt.Sprintf("object %q: IdentityNamesCreatedBySnowflake name %q must be set and must not contain quotes or backslashes", obj.Name, name))
		}
	}
	if len(names) > 0 && !hooks.BeforeCreate.Generate {
		panic(fmt.Sprintf("object %q: IdentityNamesCreatedBySnowflake requires WithBeforeCreate(Generated())", obj.Name))
	}
	if hooks.BeforeCreate.Generate && len(names) == 0 {
		panic(fmt.Sprintf("object %q: WithBeforeCreate(Generated()) needs IdentityNamesCreatedBySnowflake", obj.Name))
	}
	if len(names) > 0 && !hooks.IdentitySchema.Present {
		panic(fmt.Sprintf("object %q: IdentityNamesCreatedBySnowflake reads the identity name and needs the identity schema", obj.Name))
	}
	if len(names) > 0 && !obj.HasAlterSpec() {
		panic(fmt.Sprintf("object %q: IdentityNamesCreatedBySnowflake runs Update and needs ALTER to update the object", obj.Name))
	}
}

// validateShowValueAdjusted checks that an attribute whose SHOW value is adjusted is a SHOW column of the object without a
// Snowflake default, and that the AfterSetConfigFields ext that writes it exists.
func validateShowValueAdjusted(obj Object) {
	hooks := DefaultResourceExtHooks(obj.ResourceHooks...)
	for _, attribute := range obj.Attributes {
		if !attribute.ShowValueAdjusted {
			continue
		}
		if !slices.ContainsFunc(obj.PairedShowColumns(), func(c *Attribute) bool { return c != nil && c.Name == attribute.Name }) {
			panic(fmt.Sprintf("object %q: attribute %q sets ShowValueAdjusted but is not a SHOW column", obj.Name, attribute.Name))
		}
		if attribute.HasSnowflakeDefault {
			panic(fmt.Sprintf("object %q: attribute %q sets ShowValueAdjusted and HasSnowflakeDefault, but the ext writes it on every read", obj.Name, attribute.Name))
		}
		if !hooks.AfterSetConfigFields.Present || hooks.AfterSetConfigFields.Generate {
			panic(fmt.Sprintf("object %q: attribute %q sets ShowValueAdjusted, which needs WithAfterSetConfigFields(ExtCall())", obj.Name, attribute.Name))
		}
	}
}

// validateDerivedAttributes checks that a derived attribute is a resource attribute that SHOW does not return by name, and that
// its column is a string or an enum SHOW column.
func validateDerivedAttributes(obj Object) {
	for _, derived := range obj.DerivedAttributes {
		if derived.Attribute == nil || derived.Column == nil || derived.Mapping == "" {
			panic(fmt.Sprintf("object %q: a derived attribute needs Attribute, Column, and Mapping", obj.Name))
		}
		attribute := derived.Attribute
		if !slices.ContainsFunc(obj.Attributes, func(a Attribute) bool { return a.Name == attribute.Name }) {
			panic(fmt.Sprintf("object %q: derived attribute %q is not in Attributes", obj.Name, attribute.Name))
		}
		if attribute.Readonly || attribute.CreateOnly {
			panic(fmt.Sprintf("object %q: derived attribute %q cannot be Readonly or CreateOnly", obj.Name, attribute.Name))
		}
		switch {
		case attribute.HasSnowflakeDefault && attribute.Type != AttrBool:
			panic(fmt.Sprintf("object %q: derived attribute %q with a Snowflake default must be a bool, other types are not supported yet", obj.Name, attribute.Name))
		case attribute.Type != AttrBool && attribute.Type != AttrString && attribute.Type != AttrEnum:
			panic(fmt.Sprintf("object %q: derived attribute %q must be a bool, a string, or an enum", obj.Name, attribute.Name))
		}
		if slices.ContainsFunc(obj.Show.Columns, func(c *Attribute) bool { return c.Name == attribute.Name }) {
			panic(fmt.Sprintf("object %q: derived attribute %q is also a SHOW column, so it is not derived", obj.Name, attribute.Name))
		}
		if !slices.ContainsFunc(obj.Show.Columns, func(c *Attribute) bool { return c.Name == derived.Column.Name }) {
			panic(fmt.Sprintf("object %q: the column %q of derived attribute %q is not a SHOW column", obj.Name, derived.Column.Name, attribute.Name))
		}
		if derived.Column.Type != AttrString && derived.Column.Type != AttrEnum {
			panic(fmt.Sprintf("object %q: the column %q of derived attribute %q must be a string or an enum", obj.Name, derived.Column.Name, attribute.Name))
		}
	}
}

// validateSuspendForAlter checks the declaration of an object that is suspended while it is altered. The SDK method and the
// generated suspend guard are its users, so they go together. A variant shares the SDK interface of its base, so it uses
// the base's SuspendIfStarted and declares only its own triggers.
func validateSuspendForAlter(obj Object) {
	hooks := DefaultResourceExtHooks(obj.ResourceHooks...)
	suspend := obj.SuspendForAlter
	if hooks.SuspendForAlter.Present && !hooks.SuspendForAlter.Generate {
		panic(fmt.Sprintf("object %q: WithSuspendForAlter is Generated or Omitted, there is no ext call", obj.Name))
	}
	if suspend == nil {
		if obj.SdkConfig().SuspendIfStarted {
			panic(fmt.Sprintf("object %q: SdkSuspendIfStarted needs SuspendForAlter", obj.Name))
		}
		if hooks.SuspendForAlter.Generate {
			panic(fmt.Sprintf("object %q: WithSuspendForAlter(Generated()) needs SuspendForAlter", obj.Name))
		}
		return
	}
	if !hooks.SuspendForAlter.Generate {
		panic(fmt.Sprintf("object %q: SuspendForAlter requires WithSuspendForAlter(Generated())", obj.Name))
	}
	for _, attribute := range suspend.When {
		if !slices.ContainsFunc(obj.Attributes, func(a Attribute) bool { return a.Name == attribute.Name && a.ChangesInPlace() }) {
			panic(fmt.Sprintf("object %q: SuspendForAlter.When attribute %q is not an attribute that changes in place", obj.Name, attribute.Name))
		}
	}
	if len(obj.SuspendForAlterWhen()) == 0 {
		panic(fmt.Sprintf("object %q: SuspendForAlter needs an attribute that changes in place", obj.Name))
	}
	if suspend.Enabled != nil && !slices.ContainsFunc(obj.Attributes, func(a Attribute) bool { return a.Name == suspend.Enabled.Name && a.Type == AttrBool && a.NativeBool }) {
		panic(fmt.Sprintf("object %q: SuspendForAlter.Enabled %q is not a NativeBool attribute of the object", obj.Name, suspend.Enabled.Name))
	}
	if obj.VariantBase() != nil {
		if suspend.State != nil || suspend.Started != "" || suspend.Suspended != "" {
			panic(fmt.Sprintf("object %q: a variant uses SuspendIfStarted of %q, so SuspendForAlter sets only When and Enabled", obj.Name, obj.VariantBase().Name))
		}
		if obj.VariantBase().SuspendForAlter == nil || !obj.VariantBase().SdkConfig().SuspendIfStarted {
			panic(fmt.Sprintf("object %q: SuspendForAlter needs SuspendIfStarted on the base %q", obj.Name, obj.VariantBase().Name))
		}
		return
	}
	if !obj.SdkConfig().SuspendIfStarted {
		panic(fmt.Sprintf("object %q: SuspendForAlter needs SdkSuspendIfStarted, because the resource calls the SDK method", obj.Name))
	}
	if suspend.State == nil || suspend.State.Type != AttrEnum || suspend.State.Enum == nil {
		panic(fmt.Sprintf("object %q: SuspendForAlter.State must be an enum column", obj.Name))
	}
	if !slices.ContainsFunc(obj.Show.Columns, func(c *Attribute) bool { return c.Name == suspend.State.Name }) {
		panic(fmt.Sprintf("object %q: SuspendForAlter.State %q is not a SHOW column", obj.Name, suspend.State.Name))
	}
	for _, value := range []string{suspend.Started, suspend.Suspended} {
		if _, ok := suspend.State.Enum.ConstantName(value); !ok {
			panic(fmt.Sprintf("object %q: SuspendForAlter value %q is not a value of the %s enum", obj.Name, value, suspend.State.Enum.Name))
		}
	}
	for _, keyword := range []string{"SUSPEND", "RESUME"} {
		if !slices.ContainsFunc(obj.Alter.Clauses, func(c AlterClause) bool { return c.Kind == AlterClauseKeyword && c.SQL == keyword }) {
			panic(fmt.Sprintf("object %q: SuspendForAlter needs the %s ALTER keyword", obj.Name, keyword))
		}
	}
}

func validateSchemaStateUpgraders(obj Object) {
	hooks := DefaultResourceExtHooks(obj.ResourceHooks...)
	for _, upgrade := range obj.SchemaStateUpgraders {
		name := string(upgrade)
		if name == "" {
			panic(fmt.Sprintf("object %q: SchemaStateUpgraders entry is empty", obj.Name))
		}
		if !token.IsIdentifier(name) || token.IsKeyword(name) {
			panic(fmt.Sprintf("object %q: SchemaStateUpgraders entry %q is not a function name", obj.Name, name))
		}
	}
	if len(obj.SchemaStateUpgraders) > 0 && !hooks.StateUpgraders.Generate {
		panic(fmt.Sprintf("object %q: SchemaStateUpgraders require WithStateUpgraders(Generated())", obj.Name))
	}
	if hooks.StateUpgraders.Generate && len(obj.SchemaStateUpgraders) == 0 {
		panic(fmt.Sprintf("object %q: WithStateUpgraders(Generated()) needs upgrade functions", obj.Name))
	}
}

func validateNestedAttribute(obj Object, attr Attribute) {
	validateNestedShape(obj, attr)
	fields := attr.NestedSqlFields()
	if len(fields) == 0 {
		return
	}
	// The fields of an object element carry their own CREATE clause when the element has an object clause.
	// A SqlOnly object may also project SET and UNSET from the same Children.
	parentObjectClause := attr.CreateSql.Kind == SqlKindObject || attr.SetSql.Kind == SqlKindObject || attr.UnsetSql.Kind == SqlKindObject
	sqlFields := (attr.IsObjectList() && attr.Elem.CreateSql.Kind == SqlKindObject) || (attr.Type == AttrObject && parentObjectClause)
	seen := make(map[string]struct{}, len(fields))
	for _, child := range fields {
		if child.Name == "" {
			panic(fmt.Sprintf("object %q: attribute %q has a nested attribute with empty Name", obj.Name, attr.Name))
		}
		if _, dup := seen[child.Name]; dup {
			panic(fmt.Sprintf("object %q: attribute %q has duplicate nested attribute %q", obj.Name, attr.Name, child.Name))
		}
		seen[child.Name] = struct{}{}
		if child.SqlOnly && (!sqlFields || !isNestedSqlOnlyClause(child)) {
			panic(fmt.Sprintf("object %q: nested attribute %q.%q is SQL-only but not a static clause, a keyword, an identifier, a parameter, a predefined type, a preexisting struct, or a nested struct of an object clause", obj.Name, attr.Name, child.Name))
		}
		if child.SqlOnly {
			validateSqlClause(obj, child, "CREATE", child.CreateSql)
		} else {
			validateExplicitSqlClause(obj, child, "CREATE", child.CreateSql)
		}
		validateSqlClauses(obj, child)
		if statement, ok := sqlClauseStatement(child); ok {
			if !sqlFields {
				panic(fmt.Sprintf("object %q: nested attribute %q.%q has a %s clause", obj.Name, attr.Name, child.Name, statement))
			}
			if attr.IsObjectList() && (child.SetSql.Present || child.UnsetSql.Present) {
				setOrUnset, _ := sqlClauseStatement(Attribute{SetSql: child.SetSql, UnsetSql: child.UnsetSql})
				panic(fmt.Sprintf("object %q: nested attribute %q.%q has a %s clause", obj.Name, attr.Name, child.Name, setOrUnset))
			}
		}
		validateBounds(obj, child)
		validateNestedAttribute(obj, child)
	}
	if attr.IsObjectList() {
		validateObjectVariants(obj, attr)
		if attr.Elem != nil && attr.Elem.Type == AttrObject && len(attr.Elem.Validations) > 0 {
			validateNestedShape(obj, *attr.Elem)
		}
	}
}

// isNestedSqlOnlyClause reports whether a SqlOnly child can be a part of an object clause: a fixed text, a keyword,
// an identifier, a parameter, a predefined type, a preexisting struct, or a nested struct. Any of CreateSql, SetSql, and
// UnsetSql may carry that shape.
func isNestedSqlOnlyClause(child Attribute) bool {
	for _, clause := range []SqlClause{child.CreateSql, child.SetSql, child.UnsetSql} {
		if !clause.Present {
			continue
		}
		switch clause.Kind {
		case SqlKindStatic, SqlKindKeyword, SqlKindIdentifier, SqlKindParameter, SqlKindPredefined, SqlKindPreexistingStruct:
			return true
		case SqlKindObject:
			if child.Type == AttrObject {
				return true
			}
		}
	}
	return false
}

// validateNestedShape allows two shapes for a nested object: an object, and a list or set whose Elem
// is an object. The fields are the Children of the object. Children is valid only on an object.
// A single object sets no Min or Max: bounds are valid only on an int, list, or set.
func validateNestedShape(obj Object, attr Attribute) {
	if len(attr.Children) > 0 && attr.Type != AttrObject {
		panic(fmt.Sprintf("object %q: attribute %q has Children but is not an object; declare the fields of a list or set on an object Elem (ObjectElem)", obj.Name, attr.Name))
	}
	if attr.Type == AttrObject {
		// A preexisting struct embeds another attribute's struct, so it has no Children.
		if attr.CreateSql.Kind != SqlKindPreexistingStruct && (len(attr.Children) == 0 || (!attr.SqlOnly && len(attr.NestedFields()) == 0)) {
			panic(fmt.Sprintf("object %q: attribute %q is an object with no Children", obj.Name, attr.Name))
		}
		if attr.Elem != nil {
			panic(fmt.Sprintf("object %q: attribute %q is an object and has an Elem; the fields of an object are its Children", obj.Name, attr.Name))
		}
	}
	validateAttributeValidations(obj, attr)
	if attr.Elem != nil && attr.Elem.Type == AttrObject {
		if attr.Type != AttrList && attr.Type != AttrSet {
			panic(fmt.Sprintf("object %q: attribute %q has an object Elem and needs to be a list or set", obj.Name, attr.Name))
		}
		if len(attr.NestedSqlFields()) == 0 {
			panic(fmt.Sprintf("object %q: attribute %q has an object Elem with no Children", obj.Name, attr.Name))
		}
	}
}

// validateObjectVariants checks the variants of the Elem object of a list: the attributes each one refers to.
func validateObjectVariants(obj Object, list Attribute) {
	clause := list.Elem.CreateSql
	if len(clause.Variants) == 0 {
		return
	}
	if clause.Kind != SqlKindObject {
		panic(fmt.Sprintf("object %q: attribute %q has variants but its Elem has no object clause", obj.Name, list.Name))
	}
	keys := make(map[string]struct{}, len(clause.Variants))
	for _, variant := range clause.Variants {
		if _, dup := keys[variant.Key]; dup || variant.Key == "" {
			panic(fmt.Sprintf("object %q: attribute %q has an empty or duplicate variant %q", obj.Name, list.Name, variant.Key))
		}
		keys[variant.Key] = struct{}{}
		if len(variant.Fields) == 0 {
			panic(fmt.Sprintf("object %q: attribute %q variant %q has no fields", obj.Name, list.Name, variant.Key))
		}
		fields := make(map[string]struct{}, len(variant.Fields))
		for _, field := range variant.Fields {
			if field == nil {
				panic(fmt.Sprintf("object %q: attribute %q variant %q has a nil field", obj.Name, list.Name, variant.Key))
			}
			if _, dup := fields[field.Name]; dup {
				panic(fmt.Sprintf("object %q: attribute %q variant %q has duplicate field %q", obj.Name, list.Name, variant.Key, field.Name))
			}
			fields[field.Name] = struct{}{}
			validateVariantField(obj, list, variant, *field)
		}
	}
}

// validateVariantField checks one attribute a variant refers to: a child of the element, or a SqlOnly static or nested struct.
// The variant list places the field. A typed field with no clause uses the type default. A field with no type default writes its clause.
func validateVariantField(obj Object, list Attribute, variant SqlVariant, field Attribute) {
	if field.SqlOnly {
		switch field.CreateSql.Kind {
		case SqlKindStatic:
		case SqlKindObject:
			if field.Type != AttrObject || len(field.Children) == 0 {
				panic(fmt.Sprintf("object %q: attribute %q variant %q field %q needs Children", obj.Name, list.Name, variant.Key, field.Name))
			}
			for _, child := range field.Children {
				if !variantFieldHasClause(child) {
					panic(fmt.Sprintf("object %q: attribute %q variant %q struct %q field %q has no CREATE clause", obj.Name, list.Name, variant.Key, field.Name, child.Name))
				}
			}
		default:
			panic(fmt.Sprintf("object %q: attribute %q variant %q field %q is SQL-only but not static or an object", obj.Name, list.Name, variant.Key, field.Name))
		}
		return
	}
	if !variantFieldHasClause(field) {
		panic(fmt.Sprintf("object %q: attribute %q variant %q field %q has no CREATE clause", obj.Name, list.Name, variant.Key, field.Name))
	}
	if !slices.ContainsFunc(list.Elem.Children, func(c Attribute) bool { return c.Name == field.Name }) {
		panic(fmt.Sprintf("object %q: attribute %q variant %q field %q is not a child of the element", obj.Name, list.Name, variant.Key, field.Name))
	}
}

// variantFieldHasClause reports that the field can be emitted. A present clause is one. A zero clause is one when the type has a default.
func variantFieldHasClause(field Attribute) bool {
	return field.CreateSql.Present || field.hasSqlDefault(ClauseCreate)
}

func validateBounds(obj Object, attr Attribute) {
	if attr.Min == nil && attr.Max == nil {
		return
	}
	if attr.Type != AttrInt && attr.Type != AttrList && attr.Type != AttrSet {
		panic(fmt.Sprintf("object %q: attribute %q bounds require an int, list, or set", obj.Name, attr.Name))
	}
	if attr.Type == AttrList || attr.Type == AttrSet {
		if (attr.Min != nil && *attr.Min < 0) || (attr.Max != nil && *attr.Max < 0) {
			panic(fmt.Sprintf("object %q: attribute %q collection bounds cannot be negative", obj.Name, attr.Name))
		}
	}
	if attr.Type == AttrList && attr.Required && attr.Min != nil {
		if *attr.Min == 0 {
			panic(fmt.Sprintf("object %q: attribute %q is a required list and cannot have Min 0", obj.Name, attr.Name))
		}
		if *attr.Min == 1 {
			panic(fmt.Sprintf("object %q: attribute %q is a required list, so Min 1 is deduced automatically; omit Min", obj.Name, attr.Name))
		}
	}
	if attr.Min != nil && attr.Max != nil && *attr.Min > *attr.Max {
		panic(fmt.Sprintf("object %q: attribute %q Min %d is greater than Max %d", obj.Name, attr.Name, *attr.Min, *attr.Max))
	}
	if attr.Type == AttrList && attr.IsObjectList() && attr.Max != nil && *attr.Max == 1 {
		panic(fmt.Sprintf("object %q: attribute %q is a list of objects with Max 1; use AttrObject instead", obj.Name, attr.Name))
	}
}

func nestedAttributeNames(obj Object) map[string]struct{} {
	names := make(map[string]struct{})
	for _, attr := range obj.Attributes {
		if len(attr.NestedFields()) > 0 {
			names[attr.Name] = struct{}{}
		}
	}
	return names
}

func sqlClauseStatement(attr Attribute) (string, bool) {
	switch {
	case attr.CreateSql.Present:
		return "CREATE", true
	case attr.SetSql.Present:
		return "SET", true
	case attr.UnsetSql.Present:
		return "UNSET", true
	default:
		return "", false
	}
}

// validateObjectValidations checks Object.Validations: each names at least two optional top-level attributes that are not
// SqlOnly. See validateValidations for the rules shared with Attribute.Validations.
func validateObjectValidations(obj Object) {
	candidates := collections.Filter(obj.Attributes, func(a Attribute) bool { return !a.SqlOnly && !a.Required })
	for i, v := range obj.Validations {
		if len(v.Fields) == 0 {
			panic(fmt.Sprintf("object %q: validation %d names no attributes", obj.Name, i))
		}
	}
	validateValidations(fmt.Sprintf("object %q", obj.Name), "an optional attribute of the object", obj.Validations, candidates)
}

// validateAttributeValidations checks Attribute.Validations: the attribute is an object, and each validation names at least
// two Children that are candidates (ValidationCandidatesFor CREATE). Only a sole validation may leave Fields empty.
func validateAttributeValidations(obj Object, attr Attribute) {
	if len(attr.Validations) == 0 {
		return
	}
	owner := fmt.Sprintf("object %q: attribute %q", obj.Name, attr.Name)
	if attr.Type != AttrObject {
		panic(fmt.Sprintf("%s sets Validations but is not an object", owner))
	}
	candidates := attr.ValidationCandidatesFor(ClauseCreate)
	for i, v := range attr.Validations {
		if len(v.Fields) == 0 && len(attr.Validations) > 1 {
			panic(fmt.Sprintf("%s: validation %d names no Children, which is valid only for its sole validation", owner, i))
		}
		if len(v.Fields) == 0 && len(candidates) < 2 {
			panic(fmt.Sprintf("%s: validation %d needs at least two Children that are fields", owner, i))
		}
	}
	validateValidations(owner, "a Child that is a field and not Required", attr.Validations, candidates)
}

// validateValidations checks the rules shared by both levels. A kind is known, and the named fields are candidates, at least
// two and none twice. A field is in at most one AtLeastOne and one ExactlyOne validation, because the Terraform schema has one
// list for each. Conflicting validations may share a field, but not a pair of fields.
func validateValidations(owner, candidate string, validations []Validation, candidates []Attribute) {
	inKind := make(map[ValidationKind]map[string]struct{})
	conflictingPairs := make(map[[2]string]struct{})
	for i, v := range validations {
		switch v.Kind {
		case ValidationAtLeastOne, ValidationExactlyOne, ValidationConflicting:
		default:
			panic(fmt.Sprintf("%s: validation %d has unknown kind %q", owner, i, v.Kind))
		}
		if len(v.Fields) == 1 {
			panic(fmt.Sprintf("%s: %s validation %d needs at least two fields", owner, v.Kind, i))
		}
		seen := make(map[string]struct{}, len(v.Fields))
		for _, field := range v.Fields {
			if !slices.ContainsFunc(candidates, func(a Attribute) bool { return a.Name == field.Name }) {
				panic(fmt.Sprintf("%s: %s validation %d field %q is not %s", owner, v.Kind, i, field.Name, candidate))
			}
			if _, dup := seen[field.Name]; dup {
				panic(fmt.Sprintf("%s: %s validation %d names %q twice", owner, v.Kind, i, field.Name))
			}
			seen[field.Name] = struct{}{}
		}
		if v.Kind == ValidationConflicting {
			for a := range v.Fields {
				for b := a + 1; b < len(v.Fields); b++ {
					pair := [2]string{min(v.Fields[a].Name, v.Fields[b].Name), max(v.Fields[a].Name, v.Fields[b].Name)}
					if _, dup := conflictingPairs[pair]; dup {
						panic(fmt.Sprintf("%s: fields %q and %q are in more than one conflicting validation", owner, pair[0], pair[1]))
					}
					conflictingPairs[pair] = struct{}{}
				}
			}
			continue
		}
		if inKind[v.Kind] == nil {
			inKind[v.Kind] = make(map[string]struct{})
		}
		for _, field := range v.Fields {
			if _, dup := inKind[v.Kind][field.Name]; dup {
				panic(fmt.Sprintf("%s: field %q is in more than one %s validation", owner, field.Name, v.Kind))
			}
			inKind[v.Kind][field.Name] = struct{}{}
		}
	}
}

// validateAlterGroups checks the groups of the SET and UNSET blocks. A block does not mix attributes and groups.
// Each attribute is in one group. A named group has an exported Go identifier name that no other group repeats, and a
// block has at most one main group.
func validateAlterGroups(obj Object) {
	validateAlterBlockGroups(obj, "SET", AlterClauseSet)
	validateAlterBlockGroups(obj, "UNSET", AlterClauseUnset)
}

func validateAlterBlockGroups(obj Object, block string, kind AlterClauseKind) {
	if clause, _ := obj.alterClause(kind); clause.MixedForms {
		panic(fmt.Sprintf("object %q: %s mixes attributes and groups, enclose the attributes in AlterGroup(MainAlterGroup, ...)", obj.Name, block))
	}
	if clause, ok := obj.alterClause(kind); ok && len(clause.Groups) == 0 {
		panic(fmt.Sprintf("object %q: %s has no attributes", obj.Name, block))
	}
	names := make(map[string]struct{})
	owner := make(map[string]string)
	mains := 0
	for _, group := range obj.alterGroups(kind) {
		label := "main " + block + " group"
		if group.Name == MainAlterGroup {
			mains++
			if mains > 1 {
				panic(fmt.Sprintf("object %q: %s has more than one main group", obj.Name, block))
			}
		} else {
			if !token.IsIdentifier(group.Name) || !token.IsExported(group.Name) {
				panic(fmt.Sprintf("object %q: %s group name %q is not an exported Go identifier", obj.Name, block, group.Name))
			}
			if _, dup := names[group.Name]; dup {
				panic(fmt.Sprintf("object %q: %s group name %q is repeated", obj.Name, block, group.Name))
			}
			names[group.Name] = struct{}{}
			label = fmt.Sprintf("%s group %q", block, group.Name)
		}
		if len(group.Attributes) == 0 {
			panic(fmt.Sprintf("object %q: %s has no attributes", obj.Name, label))
		}
		for _, member := range group.Attributes {
			if member == nil {
				panic(fmt.Sprintf("object %q: %s has a nil attribute", obj.Name, label))
			}
			if other, ok := owner[member.Name]; ok {
				panic(fmt.Sprintf("object %q: %s attribute %q is in both %s and %s", obj.Name, block, member.Name, other, label))
			}
			owner[member.Name] = label
		}
	}
}

func validateCreateSpec(obj Object, attrs map[string]struct{}) {
	seen := make(map[string]struct{})
	clause := func(attr Attribute) SqlClause { return attr.CreateSql }
	walkSqlSequence(obj, "KeywordsBefore", obj.Create.KeywordsBefore, attrs, seen, false)
	walkSqlSequence(obj, "CREATE", obj.Create.Clauses, attrs, seen, true)
	requirePresentClausesListed(obj, "CREATE", clause, seen)
}

func validateAlterSpec(obj Object) {
	seen := make(map[AlterClauseKind]struct{})
	seenList := make(map[string]struct{})
	for _, clause := range obj.Alter.Clauses {
		switch clause.Kind {
		case AlterClauseKeyword:
			if clause.SQL == "" {
				panic(fmt.Sprintf("object %q: ALTER keyword is empty", obj.Name))
			}
		case AlterClauseList:
			if clause.NotExactlyOne {
				panic(fmt.Sprintf("object %q: ALTER list %q is an exactly-one branch", obj.Name, clause.SQL))
			}
			if clause.SQL == "" {
				panic(fmt.Sprintf("object %q: ALTER list is empty", obj.Name))
			}
			if clause.ListItem == "" {
				panic(fmt.Sprintf("object %q: ALTER list %q has no item type", obj.Name, clause.SQL))
			}
			if _, dup := seenList[clause.SQL]; dup {
				panic(fmt.Sprintf("object %q: duplicate ALTER list %q", obj.Name, clause.SQL))
			}
			seenList[clause.SQL] = struct{}{}
		case AlterClauseText:
			if clause.SQL == "" {
				panic(fmt.Sprintf("object %q: ALTER text is empty", obj.Name))
			}
			if _, dup := seenList[clause.SQL]; dup {
				panic(fmt.Sprintf("object %q: duplicate ALTER clause %q", obj.Name, clause.SQL))
			}
			seenList[clause.SQL] = struct{}{}
		case AlterClauseKeywordList:
			if clause.NotExactlyOne {
				panic(fmt.Sprintf("object %q: ALTER keyword list %q is an exactly-one branch", obj.Name, clause.SQL))
			}
			if clause.Field == "" || clause.SQL == "" || clause.ListItem == "" {
				panic(fmt.Sprintf("object %q: ALTER keyword list needs a field, SQL, and an item type", obj.Name))
			}
			if _, dup := seenList[clause.SQL]; dup {
				panic(fmt.Sprintf("object %q: duplicate ALTER clause %q", obj.Name, clause.SQL))
			}
			seenList[clause.SQL] = struct{}{}
		case AlterClausePlainText:
			if clause.Field == "" || clause.SQL == "" {
				panic(fmt.Sprintf("object %q: ALTER plain text needs a field and SQL", obj.Name))
			}
			if _, dup := seenList[clause.SQL]; dup {
				panic(fmt.Sprintf("object %q: duplicate ALTER clause %q", obj.Name, clause.SQL))
			}
			seenList[clause.SQL] = struct{}{}
		case AlterClauseEnum:
			if clause.Field == "" || clause.SQL == "" || clause.Enum == nil {
				panic(fmt.Sprintf("object %q: ALTER enum needs a field, SQL, and an enum", obj.Name))
			}
			if _, dup := seenList[clause.SQL]; dup {
				panic(fmt.Sprintf("object %q: duplicate ALTER clause %q", obj.Name, clause.SQL))
			}
			seenList[clause.SQL] = struct{}{}
		case AlterClauseBlock:
			if clause.Field == "" || clause.Block == nil {
				panic(fmt.Sprintf("object %q: ALTER block needs a field and an attribute", obj.Name))
			}
			if clause.Block != nil && !clause.Block.IsObjectList() && (clause.Block.Type != AttrObject || len(clause.Block.Children) == 0) {
				panic(fmt.Sprintf("object %q: ALTER block %q needs a list of objects or an object with Children", obj.Name, clause.Field))
			}
			switch clause.BlockJoin {
			case AlterBlockJoinParameter, AlterBlockJoinKeyword, AlterBlockJoinComma:
			default:
				panic(fmt.Sprintf("object %q: ALTER block %q has unknown join %q", obj.Name, clause.Field, clause.BlockJoin))
			}
			key := clause.SQL
			if key == "" {
				key = clause.Field
			}
			if _, dup := seenList[key]; dup {
				panic(fmt.Sprintf("object %q: duplicate ALTER clause %q", obj.Name, key))
			}
			seenList[key] = struct{}{}
		case AlterClauseRenameTo, AlterClauseSwapWith, AlterClauseSet, AlterClauseUnset, AlterClauseSetTags, AlterClauseUnsetTags:
			if clause.NotExactlyOne {
				panic(fmt.Sprintf("object %q: ALTER %s cannot leave exactly-one", obj.Name, clause.Kind))
			}
			if _, dup := seen[clause.Kind]; dup {
				panic(fmt.Sprintf("object %q: duplicate ALTER %s", obj.Name, clause.Kind))
			}
			seen[clause.Kind] = struct{}{}
		default:
			panic(fmt.Sprintf("object %q: ALTER clause has kind %q", obj.Name, clause.Kind))
		}
	}
}

// TODO [next PRs]: CustomOperationsFromObject and CustomInterfaceMethodsFromObject repeat these
// checks. make generate-sdk does not call ValidateObject, and the generator tests call the emitters
// on a fake object without it. Share one checker and delete the copies. See that TODO.

func validateCustomInterfaceMethods(obj Object) {
	seen := make(map[string]struct{})
	for _, spec := range obj.CustomInterfaceMethods {
		if spec.Name == "" {
			panic(fmt.Sprintf("object %q: custom interface method name is empty", obj.Name))
		}
		if _, dup := seen[spec.Name]; dup {
			panic(fmt.Sprintf("object %q: duplicate custom interface method %q", obj.Name, spec.Name))
		}
		seen[spec.Name] = struct{}{}
		if spec.Parameters == nil && obj.IdType == "" {
			panic(fmt.Sprintf("object %q: custom interface method %q needs IdType", obj.Name, spec.Name))
		}
		for _, param := range spec.Parameters {
			if param.Name == "" {
				panic(fmt.Sprintf("object %q: custom interface method %q parameter name is empty", obj.Name, spec.Name))
			}
			if param.Kind == "" && obj.IdType == "" {
				panic(fmt.Sprintf("object %q: custom interface method %q parameter %q needs a type", obj.Name, spec.Name, param.Name))
			}
		}
	}
}

func validateCustomOperations(obj Object, attrs map[string]struct{}) {
	seenKind := make(map[string]struct{})
	for _, spec := range obj.CustomOperations {
		if spec.Kind == "" {
			panic(fmt.Sprintf("object %q: custom operation kind is empty", obj.Name))
		}
		if _, dup := seenKind[spec.Kind]; dup {
			panic(fmt.Sprintf("object %q: duplicate custom operation %q", obj.Name, spec.Kind))
		}
		seenKind[spec.Kind] = struct{}{}
		validateCustomOperationClauses(obj, spec, attrs)
	}
}

func validateCustomOperationClauses(obj Object, spec CustomOperationSpec, attrs map[string]struct{}) {
	seen := make(map[CustomOperationClauseKind]struct{})
	seenAttr := make(map[string]struct{})
	seenPredefined := make(map[string]struct{})
	singleton := func(kind CustomOperationClauseKind) {
		if _, dup := seen[kind]; dup {
			panic(fmt.Sprintf("object %q: custom operation %q has duplicate %s", obj.Name, spec.Kind, kind))
		}
		seen[kind] = struct{}{}
	}
	for _, clause := range spec.Clauses {
		switch clause.Kind {
		case CustomOperationClauseStaticSQL:
			if clause.SQL == "" {
				panic(fmt.Sprintf("object %q: custom operation %q static SQL is empty", obj.Name, spec.Kind))
			}
		case CustomOperationClauseOrReplace, CustomOperationClauseIfNotExists, CustomOperationClauseObjectWords, CustomOperationClauseName:
			singleton(clause.Kind)
		case CustomOperationClauseAttribute:
			if clause.Attribute == nil {
				panic(fmt.Sprintf("object %q: custom operation %q attribute is empty", obj.Name, spec.Kind))
			}
			if marker := clause.Attribute.ClauseMarkerName(); marker != "" {
				panic(fmt.Sprintf("object %q: custom operation %q attribute is %s", obj.Name, spec.Kind, marker))
			}
			name := clause.Attribute.Name
			if name == "" {
				panic(fmt.Sprintf("object %q: custom operation %q attribute has empty Name", obj.Name, spec.Kind))
			}
			if _, dup := seenAttr[name]; dup {
				panic(fmt.Sprintf("object %q: custom operation %q has duplicate attribute %q", obj.Name, spec.Kind, name))
			}
			seenAttr[name] = struct{}{}
			validateSqlClause(obj, *clause.Attribute, "CREATE", clause.Attribute.EffectiveSqlClause(ClauseCreate))
			if _, ok := attrs[name]; !ok {
				validateNestedAttribute(obj, *clause.Attribute)
			}
		case CustomOperationClausePredefined:
			if clause.Predefined == "" {
				panic(fmt.Sprintf("object %q: custom operation %q predefined type is empty", obj.Name, spec.Kind))
			}
			if _, dup := seenPredefined[clause.Predefined]; dup {
				panic(fmt.Sprintf("object %q: custom operation %q has duplicate predefined %q", obj.Name, spec.Kind, clause.Predefined))
			}
			seenPredefined[clause.Predefined] = struct{}{}
		case CustomOperationClauseStaticField:
			if clause.Field == "" || clause.SQL == "" {
				panic(fmt.Sprintf("object %q: custom operation %q static field is empty", obj.Name, spec.Kind))
			}
		case CustomOperationClauseIdentifier:
			if clause.Field == "" || clause.IdType == "" {
				panic(fmt.Sprintf("object %q: custom operation %q identifier is empty", obj.Name, spec.Kind))
			}
		case CustomOperationClauseText:
			if clause.SQL == "" {
				panic(fmt.Sprintf("object %q: custom operation %q text assignment is empty", obj.Name, spec.Kind))
			}
		default:
			panic(fmt.Sprintf("object %q: custom operation %q clause has kind %q", obj.Name, spec.Kind, clause.Kind))
		}
	}
	if spec.Paired == nil {
		return
	}
	if spec.Paired.DbRow == "" || spec.Paired.Plain == "" || len(spec.Paired.Columns) == 0 {
		panic(fmt.Sprintf("object %q: custom operation %q paired show needs a db row, a plain struct, and columns", obj.Name, spec.Kind))
	}
	for _, column := range spec.Paired.Columns {
		if column == nil || column.Name == "" {
			panic(fmt.Sprintf("object %q: custom operation %q paired column is empty", obj.Name, spec.Kind))
		}
		if column.PlainOnlyKind != "" {
			continue
		}
		if column.BoolTrueValue != "" && !column.StoredAsText {
			panic(fmt.Sprintf("object %q: attribute %q sets BoolTrueValue without StoredAsText", obj.Name, column.Name))
		}
	}
	validateSchemaKeys(obj, spec.Paired.Plain, spec.Paired.Columns)
}

// validateSchemaKeys rejects two columns of one plain struct that emit the same Terraform key,
// and an OutputSchemaKey that collides with another column's generated key.
func validateSchemaKeys(obj Object, structName string, columns []*Attribute) {
	if structName == "" {
		return
	}
	emitted := make(map[string]string)
	generated := make(map[string]*Attribute)
	for _, column := range columns {
		if column == nil || column.Name == "" {
			continue
		}
		generated[genhelpers.ToSnakeCase(column.PlainGoName())] = column
		key := column.EffectiveOutputSchemaKey()
		if prev, ok := emitted[key]; ok {
			panic(fmt.Sprintf("object %q: %s columns %q and %q share schema key %q", obj.Name, structName, prev, column.Name, key))
		}
		emitted[key] = column.Name
	}
	for _, column := range columns {
		if column == nil || column.OutputSchemaKey == "" {
			continue
		}
		other, ok := generated[column.OutputSchemaKey]
		if ok && other.Name != column.Name {
			panic(fmt.Sprintf("object %q: %s column %q schema name %q collides with the generated key of %q", obj.Name, structName, column.Name, column.OutputSchemaKey, other.Name))
		}
	}
}

// OutputSchemaKeyIndex maps "sdk." plus the plain struct name to Go field name to OutputSchemaKey.
// Columns with an empty OutputSchemaKey are left out.
func OutputSchemaKeyIndex(objects []Object) map[string]map[string]string {
	index := make(map[string]map[string]string)
	add := func(obj Object, structName string, columns []*Attribute) {
		validateSchemaKeys(obj, structName, columns)
		for _, column := range columns {
			if column == nil || column.OutputSchemaKey == "" {
				continue
			}
			key := "sdk." + structName
			if index[key] == nil {
				index[key] = make(map[string]string)
			}
			goName := column.PlainGoName()
			if prev, ok := index[key][goName]; ok && prev != column.OutputSchemaKey {
				panic(fmt.Sprintf("object %q: %s field %q has schema names %q and %q", obj.Name, structName, goName, prev, column.OutputSchemaKey))
			}
			index[key][goName] = column.OutputSchemaKey
		}
	}
	for _, obj := range objects {
		add(obj, obj.Name, obj.PairedShowColumns())
		add(obj, obj.DescribePlainName(), obj.PairedDescribeColumns())
		for _, spec := range obj.CustomOperations {
			if spec.Paired == nil {
				continue
			}
			add(obj, spec.Paired.Plain, spec.Paired.Columns)
		}
	}
	return index
}

func validateSqlSequence(obj Object, statement string, list []*Attribute, attrs map[string]struct{}, clause func(Attribute) SqlClause) {
	seen := make(map[string]struct{})
	walkSqlSequence(obj, statement, list, attrs, seen, statement == "CREATE")
	requirePresentClausesListed(obj, statement, clause, seen)
}

func requirePresentClausesListed(obj Object, statement string, clause func(Attribute) SqlClause, seen map[string]struct{}) {
	for _, attr := range obj.Attributes {
		if !clause(attr).Present {
			continue
		}
		// SkipUpdate attributes are altered outside SET/UNSET (for example ALTER ... SET AGGREGATION POLICY).
		if attr.SkipUpdate && (statement == "SET" || statement == "UNSET") {
			continue
		}
		if _, ok := seen[attr.Name]; !ok {
			panic(fmt.Sprintf("object %q: attribute %q %s clause is not in the %s sequence", obj.Name, attr.Name, statement, statement))
		}
	}
}

func walkSqlSequence(obj Object, statement string, list []*Attribute, attrs map[string]struct{}, seen map[string]struct{}, allowTags bool) {
	for _, field := range list {
		if field == nil {
			panic(fmt.Sprintf("object %q: nil %s entry", obj.Name, statement))
		}
		if field.IsTags() {
			if !allowTags {
				panic(fmt.Sprintf("object %q: %s list contains tags", obj.Name, statement))
			}
			continue
		}
		if field.IsParameters() {
			if statement != "CREATE" && statement != "SET" && statement != "UNSET" {
				panic(fmt.Sprintf("object %q: %s list contains parameters", obj.Name, statement))
			}
			if _, dup := seen["parameters"]; dup {
				panic(fmt.Sprintf("object %q: duplicate parameters in %s", obj.Name, statement))
			}
			seen["parameters"] = struct{}{}
			continue
		}
		name := field.Name
		if _, dup := seen[name]; dup {
			panic(fmt.Sprintf("object %q: duplicate %s field %q", obj.Name, statement, name))
		}
		seen[name] = struct{}{}
		if field.SqlOnly && field.Type == AttrObject {
			// An attribute that a nested struct holds is written inside it.
			for _, child := range field.Children {
				seen[child.Name] = struct{}{}
			}
		}
		if _, ok := attrs[name]; !ok {
			validateAttribute(obj, *field)
			validateSqlClauses(obj, *field)
			// A CREATE-only object is not an attribute, so its children are checked here.
			// A PreexistingStructOf clause has no Children; the embedded attribute does.
			if field.EffectiveSqlClause(clauseUse(statement)).Kind == SqlKindObject {
				validateNestedAttribute(obj, *field)
			}
		}
		validateSqlClause(obj, *field, statement, field.EffectiveSqlClause(clauseUse(statement)))
	}
}

func clauseUse(statement string) ClauseUse {
	switch statement {
	case "CREATE", "KeywordsBefore":
		return ClauseCreate
	case "SET":
		return ClauseSet
	case "UNSET":
		return ClauseUnset
	default:
		panic(fmt.Sprintf("unknown sql statement %q", statement))
	}
}

func validateSqlClauses(obj Object, attr Attribute) {
	validateExplicitSqlClause(obj, attr, "CREATE", attr.CreateSql)
	validateExplicitSqlClause(obj, attr, "SET", attr.SetSql)
	validateExplicitSqlClause(obj, attr, "UNSET", attr.UnsetSql)
}

func validateExplicitSqlClause(obj Object, attr Attribute, statement string, clause SqlClause) {
	if !clause.Present || clause.fromType {
		return
	}
	validateSqlClause(obj, attr, statement, clause)
}

func validateSqlClause(obj Object, attr Attribute, statement string, clause SqlClause) {
	if !clause.Present {
		return
	}
	if clause.AllowEmpty && (clause.Kind != SqlKindParameter || attr.SdkType() != AttrString) {
		panic(fmt.Sprintf("object %q: attribute %q %s clause allows an empty value but is not a string parameter", obj.Name, attr.Name, statement))
	}
	if clause.TextValue && clause.ValueKeyword {
		panic(fmt.Sprintf("object %q: attribute %q %s text keyword is not a value keyword", obj.Name, attr.Name, statement))
	}
	if clause.SharedToOpts && clause.Kind != SqlKindObject {
		panic(fmt.Sprintf("object %q: attribute %q %s shared toOpts clause is not an object clause", obj.Name, attr.Name, statement))
	}
	if clause.StructName != "" && clause.Kind != SqlKindPreexistingStruct {
		if clause.Kind != SqlKindObject && !((clause.Kind == SqlKindParameter || clause.Kind == SqlKindKeyword) && attr.IsObjectList()) {
			panic(fmt.Sprintf("object %q: attribute %q %s struct name is for a nested struct or a list of objects", obj.Name, attr.Name, statement))
		}
		if !token.IsIdentifier(clause.StructName) || !token.IsExported(clause.StructName) {
			panic(fmt.Sprintf("object %q: attribute %q %s struct name %q is not an exported name", obj.Name, attr.Name, statement, clause.StructName))
		}
	}
	switch clause.Kind {
	case SqlKindParameter:
		switch attr.SdkType() {
		case AttrInt, AttrBool, AttrString:
		case AttrIdentifier:
			// An identifier with a parameter clause is quoted text.
		case AttrEnum:
			if enum := attr.ColumnEnum(); enum == nil || enum.Name == "" {
				panic(fmt.Sprintf("object %q: attribute %q %s enum parameter has no Enum", obj.Name, attr.Name, statement))
			}
		case AttrList, AttrSet:
			if !attr.IsObjectList() && clause.ItemStruct == "" && !attr.IsStringCollection() && (attr.Elem == nil || attr.Elem.Type != AttrIdentifier || attr.Elem.IdentifierType == "") {
				panic(fmt.Sprintf("object %q: attribute %q %s list parameter has no item struct", obj.Name, attr.Name, statement))
			}
		default:
			panic(fmt.Sprintf("object %q: attribute %q %s parameter has type %q", obj.Name, attr.Name, statement, attr.Type))
		}
	case SqlKindKeyword:
		// A keyword marks presence. Unset keeps the attribute's value type.
		if clause.TextValue {
			if attr.SdkType() != AttrString {
				panic(fmt.Sprintf("object %q: attribute %q %s text keyword has type %q", obj.Name, attr.Name, statement, attr.Type))
			}
			break
		}
		if clause.ValueKeyword {
			enum := clause.Enum
			if enum == nil {
				enum = attr.ColumnEnum()
			}
			identifiers := (attr.Type == AttrList || attr.Type == AttrSet) && attr.Elem != nil && attr.Elem.Type == AttrIdentifier && attr.Elem.IdentifierType != ""
			stringsList := (attr.Type == AttrList || attr.Type == AttrSet) && attr.Elem != nil && attr.Elem.Type == AttrString
			objectList := attr.IsObjectList()
			switch {
			case identifiers:
			case stringsList:
				if clause.Quotes != "" || clause.Equals != "" {
					panic(fmt.Sprintf("object %q: attribute %q %s string list keyword has quotes or equals", obj.Name, attr.Name, statement))
				}
			case objectList:
				if clause.Quotes != "" || clause.Equals != "" {
					panic(fmt.Sprintf("object %q: attribute %q %s object list keyword has quotes or equals", obj.Name, attr.Name, statement))
				}
			case attr.Type == AttrString && clause.Quotes == "" && clause.Parentheses == "" && clause.Equals == "":
			case attr.Type == AttrEnum && enum != nil && enum.Name != "":
			default:
				panic(fmt.Sprintf("object %q: attribute %q %s value keyword needs an enum attribute with an Enum, a string, a list of identifiers, a list of strings, or a list of objects", obj.Name, attr.Name, statement))
			}
		}
	case SqlKindIdentifier:
		if attr.Type != AttrIdentifier {
			panic(fmt.Sprintf("object %q: attribute %q %s identifier has type %q", obj.Name, attr.Name, statement, attr.Type))
		}
		if clause.IdType == "" {
			panic(fmt.Sprintf("object %q: attribute %q %s identifier has no IdType", obj.Name, attr.Name, statement))
		}
	case SqlKindObject:
		// The shape of an element or of a nested struct. Its fields and variants are checked with the list.
		if clause.AsParameter && (clause.SQL == "" || clause.Parentheses != "") {
			panic(fmt.Sprintf("object %q: attribute %q %s object clause as a parameter needs Sql and no parentheses", obj.Name, attr.Name, statement))
		}
	case SqlKindPreexistingStruct:
		requireCreateOnlyClause(obj, attr, statement, clause)
		if clause.StructAttr == nil {
			panic(fmt.Sprintf("object %q: attribute %q preexisting struct clause has no attribute", obj.Name, attr.Name))
		}
		if clause.StructName != "" {
			panic(fmt.Sprintf("object %q: attribute %q preexisting struct clause names a nested struct, not an attribute", obj.Name, attr.Name))
		}
	case SqlKindPredefined:
		if clause.GoType == "" {
			panic(fmt.Sprintf("object %q: attribute %q predefined type clause has no Go type", obj.Name, attr.Name))
		}
	case SqlKindWrapString:
		if attr.Type != AttrString {
			panic(fmt.Sprintf("object %q: attribute %q %s wrapped string is not a string", obj.Name, attr.Name, statement))
		}
		if clause.Before.Field == "" && clause.After.Field == "" {
			panic(fmt.Sprintf("object %q: attribute %q %s wrapped string has no SQL", obj.Name, attr.Name, statement))
		}
		seenWrap := map[string]struct{}{genhelpers.SnakeCaseToCamel(attr.Name): {}}
		for _, part := range []WrapSQL{clause.Before, clause.After} {
			if part.Field == "" && part.SQL == "" {
				continue
			}
			if part.Field == "" || part.SQL == "" {
				panic(fmt.Sprintf("object %q: attribute %q %s wrapped string needs a field name and SQL", obj.Name, attr.Name, statement))
			}
			if !token.IsIdentifier(part.Field) || token.IsExported(part.Field) {
				panic(fmt.Sprintf("object %q: attribute %q %s wrapped string field %q is not private", obj.Name, attr.Name, statement, part.Field))
			}
			if _, dup := seenWrap[part.Field]; dup {
				panic(fmt.Sprintf("object %q: attribute %q %s wrapped string field %q is duplicated", obj.Name, attr.Name, statement, part.Field))
			}
			seenWrap[part.Field] = struct{}{}
		}
	case SqlKindStatic:
		requireCreateOnlyClause(obj, attr, statement, clause)
		if !attr.SqlOnly {
			panic(fmt.Sprintf("object %q: attribute %q static clause is SQL-only", obj.Name, attr.Name))
		}
		if clause.Field == "" || clause.SQL == "" {
			panic(fmt.Sprintf("object %q: attribute %q static clause needs a field name and SQL", obj.Name, attr.Name))
		}
		if !token.IsIdentifier(clause.Field) || token.IsExported(clause.Field) {
			panic(fmt.Sprintf("object %q: attribute %q static field %q is not private", obj.Name, attr.Name, clause.Field))
		}
	case SqlKindTags:
		// A tags clause carries no data. The statement that holds it picks TAG, SET TAG, or UNSET TAG.
	case SqlKindParameters:
		// A list entry never reaches here, so this is a nested field: the catalog spread belongs in a clause list.
		panic(fmt.Sprintf("object %q: attribute %q %s parameters clause is a clause list entry, not a nested field", obj.Name, attr.Name, statement))
	default:
		panic(fmt.Sprintf("object %q: attribute %q %s has sql kind %q", obj.Name, attr.Name, statement, clause.Kind))
	}
}

func requireCreateOnlyClause(obj Object, attr Attribute, statement string, clause SqlClause) {
	if clause.Kind == SqlKindStatic {
		return
	}
	if statement != "CREATE" {
		panic(fmt.Sprintf("object %q: attribute %q %s clause is CREATE only", obj.Name, attr.Name, clause.Kind))
	}
}

func validateAttributeOptions(objectName string, attr Attribute, asElem bool) {
	if attr.DiffSuppress != nil {
		for _, suppress := range attr.DiffSuppress.Suppressors() {
			switch suppress.Kind {
			case SuppressNormalized:
				if attr.Type != AttrString || suppress.Key == "" {
					panic(fmt.Sprintf("object %q: invalid normalized suppression for attribute %q: a string attribute and a normalizer in the key are required", objectName, attr.Name))
				}
			case SuppressShow, SuppressDescribe:
				if asElem {
					panic(fmt.Sprintf("object %q: output suppression on collection elem %q", objectName, attr.Name))
				}
			case SuppressAlways:
				if suppress.Key != "" || len(attr.DiffSuppress.Suppressors()) != 1 {
					panic(fmt.Sprintf("object %q: ignore-always suppression for attribute %q stands alone", objectName, attr.Name))
				}
			default:
				panic(fmt.Sprintf("object %q: unknown suppression %q for attribute %q", objectName, suppress.Kind, attr.Name))
			}
		}
	}
	if attr.Elem != nil {
		validateAttributeOptions(objectName, *attr.Elem, true)
	}
}

func validateColumnList(obj Object, kind string, list []*Attribute, attrs map[string]struct{}, sqlOnly map[string]struct{}, nested map[string]struct{}) {
	seenKey := make(map[string]struct{})
	seenName := make(map[string]struct{})
	for _, a := range list {
		if a == nil {
			panic(fmt.Sprintf("object %q: nil %s entry", obj.Name, kind))
		}
		if marker := a.ClauseMarkerName(); marker != "" {
			panic(fmt.Sprintf("object %q: %s is not a %s column", obj.Name, marker, kind))
		}
		if a.Name == "" {
			panic(fmt.Sprintf("object %q: %s entry has empty Name", obj.Name, kind))
		}
		if _, ok := sqlOnly[a.Name]; ok {
			panic(fmt.Sprintf("object %q: %s entry %q is SQL-only", obj.Name, kind, a.Name))
		}
		// A variant SHOW struct reuses the parent's show attributes, not this object's resource fields. A base that is not a
		// resource has no resource fields to match.
		if obj.VariantBase() == nil && !obj.IsVariantBaseOnly() {
			if a.Readonly {
				if _, w := attrs[a.Name]; w {
					panic(fmt.Sprintf("object %q: %s Readonly %q duplicates a CREATE/ALTER attribute", obj.Name, kind, a.Name))
				}
			} else if _, w := attrs[a.Name]; !w {
				panic(fmt.Sprintf("object %q: %s entry %q is writable but not in Attributes", obj.Name, kind, a.Name))
			}
		}
		key := a.EffectiveShowName()
		if _, dup := seenKey[key]; dup {
			panic(fmt.Sprintf("object %q: duplicate %s output key %q", obj.Name, kind, key))
		}
		if _, dup := seenName[a.Name]; dup {
			panic(fmt.Sprintf("object %q: duplicate %s attribute %q", obj.Name, kind, a.Name))
		}
		// A column that is an object is a nested struct of the details, from the Children of the attribute. A list marked
		// with SdkDescribeDetailsNestedField is a slice of a hand-written struct.
		// TODO (next PRs): Support the other nested attributes.
		_, nestedAttr := nested[a.Name]
		asString := (kind == "SHOW" && a.ShowString) || (kind == "DESCRIBE" && a.DescribeString)
		sdk := ObjectGenerators(obj.Generators...).Sdk
		// The details of a variant are the details of its base.
		if base := obj.VariantBase(); base != nil && !sdk.DescribeDetails {
			sdk = base.SdkConfig()
		}
		detailsStruct := kind == "DESCRIBE" && sdk.DescribeDetails && (a.Type == AttrObject || slices.Contains(sdk.DescribeDetailsNestedFields, a))
		// A list or set parsed by CustomParser is one text column that the SDK parses into a slice, also of objects.
		parsedCollection := a.CustomParser != "" && (a.Type == AttrList || a.Type == AttrSet)
		if !a.SdkString && !asString && !parsedCollection && (nestedAttr || len(a.NestedFields()) > 0) && !detailsStruct {
			panic(fmt.Sprintf("object %q: nested attribute %q is not a %s column", obj.Name, a.Name, kind))
		}
		seenKey[key] = struct{}{}
		seenName[a.Name] = struct{}{}
		validateAttribute(obj, *a)
	}
}

// validateDescribePlainOnlyFields rejects a plain-only DESCRIBE field that is not attached to SdkDescribe,
// that collides with a DESCRIBE column, or that is combined with a raw DESCRIBE row.
func validateDescribePlainOnlyFields(obj Object) {
	sdk := ObjectGenerators(obj.Generators...).Sdk
	fields := sdk.DescribePlainOnlyFields
	if len(fields) == 0 {
		return
	}
	if !sdk.Describe {
		panic(fmt.Sprintf("object %q: SdkDescribePlainOnlyField needs SdkDescribe", obj.Name))
	}
	if len(obj.DescribeRows.Columns) > 0 {
		panic(fmt.Sprintf("object %q: SdkDescribePlainOnlyField cannot be used with DescribeRows", obj.Name))
	}
	seen := make(map[string]struct{}, len(obj.Describe.Columns)+len(fields))
	for _, column := range obj.Describe.Columns {
		if column == nil {
			continue
		}
		seen[genhelpers.SnakeCaseToCamel(column.EffectiveShowName())] = struct{}{}
	}
	for _, field := range fields {
		if field.Name == "" || field.Kind == "" {
			panic(fmt.Sprintf("object %q: SdkDescribePlainOnlyField needs a name and a kind", obj.Name))
		}
		if _, ok := seen[field.Name]; ok {
			panic(fmt.Sprintf("object %q: SdkDescribePlainOnlyField %q duplicates a DESCRIBE field", obj.Name, field.Name))
		}
		seen[field.Name] = struct{}{}
	}
}

// validateShowPlainOnlyFields rejects a plain-only SHOW column that is not in the SHOW columns, has no kind,
// is repeated, or is not attached to SdkShow.
func validateShowPlainOnlyFields(obj Object) {
	sdk := ObjectGenerators(obj.Generators...).Sdk
	if len(sdk.ShowPlainOnlyFields) == 0 {
		return
	}
	if !sdk.Show {
		panic(fmt.Sprintf("object %q: SdkShowPlainOnly needs SdkShow", obj.Name))
	}
	seen := make(map[string]struct{}, len(sdk.ShowPlainOnlyFields))
	for _, field := range sdk.ShowPlainOnlyFields {
		if field.Column == nil || field.Kind == "" {
			panic(fmt.Sprintf("object %q: SdkShowPlainOnly needs a column and a kind", obj.Name))
		}
		if !slices.Contains(obj.PairedShowColumns(), field.Column) {
			panic(fmt.Sprintf("object %q: SdkShowPlainOnly column %q is not in the SHOW columns", obj.Name, field.Column.Name))
		}
		if _, dup := seen[field.Column.Name]; dup {
			panic(fmt.Sprintf("object %q: SdkShowPlainOnly column %q is repeated", obj.Name, field.Column.Name))
		}
		seen[field.Column.Name] = struct{}{}
	}
}

// validateDescribeDetailsFromIdentifier rejects a columnar DescribeDetails whose plain-only fields are not identifier
// parts, or that is combined with a property-list DESCRIBE. SchemaObjectIdentifier allows DatabaseName and SchemaName.
// DatabaseObjectIdentifier allows DatabaseName.
func validateDescribeDetailsFromIdentifier(obj Object) {
	sdk := ObjectGenerators(obj.Generators...).Sdk
	if !sdk.DescribeDetailsFromIdentifier {
		return
	}
	if !sdk.Describe {
		panic(fmt.Sprintf("object %q: SdkDescribeDetailsFromIdentifier needs SdkDescribe", obj.Name))
	}
	if sdk.DescribeDetails {
		panic(fmt.Sprintf("object %q: SdkDescribeDetailsFromIdentifier cannot be used with SdkDescribeDetails", obj.Name))
	}
	if len(obj.DescribeRows.Columns) > 0 {
		panic(fmt.Sprintf("object %q: SdkDescribeDetailsFromIdentifier cannot be used with DescribeRows", obj.Name))
	}
	for _, spec := range obj.CustomInterfaceMethods {
		if spec.Name == "DescribeDetails" {
			panic(fmt.Sprintf("object %q: SdkDescribeDetailsFromIdentifier conflicts with custom interface method DescribeDetails", obj.Name))
		}
	}
	obj.DescribeDetailsFromIdentifierAssignments()
}

// DescribeDetailsFromIdentifierAssignments are the plain-only fields DescribeDetails copies from the identifier,
// in assignment order. SchemaObjectIdentifier allows DatabaseName and SchemaName. DatabaseObjectIdentifier allows DatabaseName.
func (obj Object) DescribeDetailsFromIdentifierAssignments() []string {
	fields := ObjectGenerators(obj.Generators...).Sdk.DescribePlainOnlyFields
	copied := make([]identifierCopyField, len(fields))
	for i, field := range fields {
		copied[i] = identifierCopyField{Name: field.Name, Kind: field.Kind}
	}
	return identifierCopyAssignments(obj, "SdkDescribeDetailsFromIdentifier", copied)
}

// validateShowByIDFromIdentifier rejects a ShowByID that copies identifier fields when the generated ShowByID could
// stamp them onto the wrong row or never find one, or when the plain-only SHOW columns are not identifier parts.
// The SHOW must be scoped to the identifier's container by an IN filter, and the row must be matched by name only,
// because the copied fields are still empty when FindFirst runs. SchemaObjectIdentifier allows DatabaseName and
// SchemaName. DatabaseObjectIdentifier allows DatabaseName.
func validateShowByIDFromIdentifier(obj Object) {
	sdk := ObjectGenerators(obj.Generators...).Sdk
	if !sdk.ShowByIDFromIdentifier {
		return
	}
	if !sdk.Show {
		panic(fmt.Sprintf("object %q: SdkShowByIDFromIdentifier needs SdkShow", obj.Name))
	}
	for _, spec := range obj.CustomInterfaceMethods {
		if spec.Name == "ShowByID" || spec.Name == "ShowByIDSafely" {
			panic(fmt.Sprintf("object %q: SdkShowByIDFromIdentifier conflicts with custom interface method %s", obj.Name, spec.Name))
		}
	}
	// The assignments are recomputed by the SDK generator; this call only runs their validation.
	_ = obj.ShowByIDFromIdentifierAssignments()
	if sdk.ShowByIDPredicate != "" && sdk.ShowByIDPredicate != SdkShowByIDPredicateName {
		panic(fmt.Sprintf("object %q: SdkShowByIDFromIdentifier needs the name ShowByID predicate, got %q", obj.Name, sdk.ShowByIDPredicate))
	}
	if !slices.ContainsFunc(sdk.ShowByIDFiltering, isShowByIDInFiltering) {
		panic(fmt.Sprintf("object %q: SdkShowByIDFromIdentifier needs an IN ShowByID filter", obj.Name))
	}
}

func isShowByIDInFiltering(kind SdkShowByIDFilteringKind) bool {
	switch kind {
	case SdkShowByIDIn, SdkShowByIDExtendedIn, SdkShowByIDExtendedInWithoutSchema:
		return true
	default:
		return false
	}
}

// ShowByIDFromIdentifierAssignments are the plain-only SHOW fields ShowByID copies from the identifier, in assignment
// order. SchemaObjectIdentifier allows DatabaseName and SchemaName. DatabaseObjectIdentifier allows DatabaseName.
func (obj Object) ShowByIDFromIdentifierAssignments() []string {
	fields := ObjectGenerators(obj.Generators...).Sdk.ShowPlainOnlyFields
	copied := make([]identifierCopyField, len(fields))
	for i, field := range fields {
		copied[i] = identifierCopyField{Name: ColumnFieldName(*field.Column), Kind: field.Kind}
	}
	return identifierCopyAssignments(obj, "SdkShowByIDFromIdentifier", copied)
}

// identifierCopyField is a plain-only field that an option copies from the identifier.
type identifierCopyField struct {
	Name string
	Kind string
}

// identifierCopyAssignments validates the plain-only fields option copies from the identifier and returns their names
// in assignment order. Each field must be a string identifier part, and at least one must be present.
func identifierCopyAssignments(obj Object, option string, fields []identifierCopyField) []string {
	allowed := identifierCopyFields(obj.IdType)
	if allowed == nil {
		panic(fmt.Sprintf("object %q: %s needs IdType SchemaObjectIdentifier or DatabaseObjectIdentifier", obj.Name, option))
	}
	label := identifierFieldLabel(allowed)
	if len(fields) == 0 {
		panic(fmt.Sprintf("object %q: %s needs a plain-only %s", obj.Name, option, label))
	}
	present := make(map[string]struct{}, len(fields))
	for _, field := range fields {
		if !slices.Contains(allowed, field.Name) {
			panic(fmt.Sprintf("object %q: %s plain-only field %q must be %s", obj.Name, option, field.Name, label))
		}
		if field.Kind != "string" {
			panic(fmt.Sprintf("object %q: %s plain-only field %q must be a string", obj.Name, option, field.Name))
		}
		present[field.Name] = struct{}{}
	}
	assigned := make([]string, 0, len(allowed))
	for _, name := range allowed {
		if _, ok := present[name]; ok {
			assigned = append(assigned, name)
		}
	}
	return assigned
}

// identifierCopyFields are the plain-only fields an identifier-copy option can copy from idType.
// Nil means the options do not support that identifier.
func identifierCopyFields(idType string) []string {
	switch idType {
	case "SchemaObjectIdentifier":
		return []string{"DatabaseName", "SchemaName"}
	case "DatabaseObjectIdentifier":
		return []string{"DatabaseName"}
	default:
		return nil
	}
}

func identifierFieldLabel(fields []string) string {
	if len(fields) == 1 {
		return fields[0]
	}
	return fields[0] + " or " + fields[1]
}

// validateDescribeRows rejects a DescribeRows row that nothing reads or that cannot be a raw row.
func validateDescribeRows(obj Object) {
	if len(obj.DescribeRows.Columns) == 0 {
		return
	}
	if !ObjectGenerators(obj.Generators...).Sdk.Describe {
		panic(fmt.Sprintf("object %q: DescribeRows needs SdkDescribe", obj.Name))
	}
	for _, column := range obj.DescribeRows.Columns {
		if !column.Readonly {
			panic(fmt.Sprintf("object %q: DESCRIBE rows entry %q must be Readonly", obj.Name, column.Name))
		}
	}
}

func validateDescribeDetails(obj Object) {
	sdk := ObjectGenerators(obj.Generators...).Sdk
	if len(sdk.DescribeDetailsParse) > 0 {
		validateDescribeDetailsParse(obj, sdk)
	}
	if sdk.DescribeDetailsMethod && !sdk.DescribeDetails {
		panic(fmt.Sprintf("object %q: SdkDescribeDetailsMethod needs SdkDescribeDetails", obj.Name))
	}
	if !sdk.DescribeDetails {
		validateGeneratorSkips(obj, "sdk-describe-details nested", "DESCRIBE", false, obj.Describe.Columns, sdk.DescribeDetailsNestedFields)
		return
	}
	// The rows of a variant are the rows of its base.
	if !sdk.Describe || (len(obj.DescribeRows.Columns) == 0 && obj.VariantBase() == nil) {
		panic(fmt.Sprintf("object %q: SdkDescribeDetails needs SdkDescribe and DescribeRows", obj.Name))
	}
	validateGeneratorSkips(obj, "sdk-describe-details nested", "DESCRIBE", true, obj.Describe.Columns, sdk.DescribeDetailsNestedFields)
}

// validateDescribeDetailsParse checks that the mappings cover every Describe column except id exactly once.
func validateDescribeDetailsParse(obj Object, sdk SdkGenerator) {
	if !sdk.DescribeDetails {
		panic(fmt.Sprintf("object %q: SdkDescribeDetailsParse needs SdkDescribeDetails", obj.Name))
	}
	mapped := make(map[*Attribute]struct{}, len(sdk.DescribeDetailsParse))
	for _, m := range sdk.DescribeDetailsParse {
		if m.Attr == nil || m.Property == "" {
			panic(fmt.Sprintf("object %q: a DESCRIBE details mapping needs an attribute and a property", obj.Name))
		}
		if !slices.Contains(obj.Describe.Columns, m.Attr) {
			panic(fmt.Sprintf("object %q: DESCRIBE details mapping %q is not a DESCRIBE column", obj.Name, m.Attr.Name))
		}
		if _, dup := mapped[m.Attr]; dup {
			panic(fmt.Sprintf("object %q: DESCRIBE details mapping %q is set twice", obj.Name, m.Attr.Name))
		}
		mapped[m.Attr] = struct{}{}
		isNested := slices.Contains(sdk.DescribeDetailsNestedFields, m.Attr)
		switch {
		case m.Prefix && !isNested:
			panic(fmt.Sprintf("object %q: DESCRIBE details prefix mapping %q must be a nested field", obj.Name, m.Attr.Name))
		case m.Parsed && m.Prefix:
			panic(fmt.Sprintf("object %q: DESCRIBE details mapping %q cannot be a prefix and parsed", obj.Name, m.Attr.Name))
		case !m.Prefix && !m.Parsed && (isNested || m.Attr.ForDescribe().Type != AttrString || m.Attr.OptionalInShow):
			panic(fmt.Sprintf("object %q: DESCRIBE details property mapping %q must be a required string column", obj.Name, m.Attr.Name))
		}
	}
	for _, column := range obj.Describe.Columns {
		if _, ok := mapped[column]; !ok && column.EffectiveShowName() != "id" {
			panic(fmt.Sprintf("object %q: DESCRIBE column %q has no details mapping", obj.Name, column.Name))
		}
	}
}

func nestedAttributes(fields []ObjectAssertNestedField) []*Attribute {
	return collections.Map(fields, func(f ObjectAssertNestedField) *Attribute { return f.Attr })
}

func validateGeneratorSkips(obj Object, generator, kind string, enabled bool, columns []*Attribute, skipped []*Attribute) {
	if len(skipped) == 0 {
		return
	}
	if !enabled {
		panic(fmt.Sprintf("object %q: %s %s skip fields are set while that side is off", obj.Name, kind, generator))
	}
	inColumns := make(map[*Attribute]struct{}, len(columns))
	for _, col := range columns {
		if col != nil {
			inColumns[col] = struct{}{}
		}
	}
	seen := make(map[*Attribute]struct{}, len(skipped))
	for _, attr := range skipped {
		if attr == nil {
			panic(fmt.Sprintf("object %q: nil %s %s skip field", obj.Name, kind, generator))
		}
		if _, ok := inColumns[attr]; !ok {
			panic(fmt.Sprintf("object %q: %s %s skip %q is not a %s column", obj.Name, kind, generator, attr.Name, kind))
		}
		if _, dup := seen[attr]; dup {
			panic(fmt.Sprintf("object %q: duplicate %s %s skip %q", obj.Name, kind, generator, attr.Name))
		}
		seen[attr] = struct{}{}
	}
}

// validateSdkString allows SdkString on an object: the block is the Terraform side, and the string is what SQL, SHOW, and
// DESCRIBE hold. An optional one needs a nullable string column. A required one has a value, so it needs neither.
func validateSdkString(obj Object, attr Attribute) {
	if !attr.SdkString {
		return
	}
	switch {
	case attr.Type != AttrObject:
		panic(fmt.Sprintf("object %q: SdkString attribute %q must be an object", obj.Name, attr.Name))
	case !attr.Required && !attr.OptionalInShow && !attr.OptionalInDb:
		panic(fmt.Sprintf("object %q: SdkString attribute %q needs OptionalInShow or OptionalInDb for its string column", obj.Name, attr.Name))
	}
}

// validateShowReuse checks a variant that reuses its base's SHOW schema or SHOW object assertion.
// Reuse is a deliberate choice. The base must generate the artifact, and a variant that needs any show-side override
// drops the reuse setting and configures SHOW itself.
func validateShowReuse(obj Object, g Generators) {
	if obj.Variant != nil {
		if obj.Variant.SchemaShowFromBase && !g.Schema.Show {
			panic(fmt.Sprintf("object %q: Variant.SchemaShowFromBase needs SchemaShow", obj.Name))
		}
		if obj.Variant.ObjectAssertShowRowFromBase && !g.ObjectAssert.Show {
			panic(fmt.Sprintf("object %q: Variant.ObjectAssertShowRowFromBase needs ObjectAssertShow", obj.Name))
		}
		if obj.Variant.ObjectAssertShowFromBase != "" && !g.ObjectAssert.Show {
			panic(fmt.Sprintf("object %q: Variant.ObjectAssertShowFromBase needs ObjectAssertShow", obj.Name))
		}
	}
	if obj.ReusesBaseSchemaShow() {
		base := validateShowReuseBase(obj, "schema SHOW", func(b Generators) bool { return b.Schema.Show })
		if len(g.Schema.ShowManualFields) > 0 || len(g.Schema.ShowListFields) > 0 {
			panic(fmt.Sprintf("object %q: schema SHOW reuses %q and cannot set manual or list fields", obj.Name, base.Name))
		}
	}
	if obj.ReusesBaseObjectAssertShow() {
		base := validateShowReuseBase(obj, "object assertion SHOW", func(b Generators) bool { return b.ObjectAssert.Show })
		if len(g.ObjectAssert.ShowSkipFields) > 0 || len(g.ObjectAssert.ShowNestedFields) > 0 {
			panic(fmt.Sprintf("object %q: object assertion SHOW reuses %q and cannot set skip or nested fields", obj.Name, base.Name))
		}
		if obj.Variant != nil && obj.Variant.ObjectAssertShowFromBase != "" {
			panic(fmt.Sprintf("object %q: object assertion SHOW reuses %q and cannot set a show projection", obj.Name, base.Name))
		}
		if g.ObjectAssert.NoShowById || g.ObjectAssert.ShowNoIdentifiableObject || g.ObjectAssert.ShowByParentId != nil || g.ObjectAssert.ShowFromObjectIDExpr != "" || g.ObjectAssert.ShowObjectTypeName != "" {
			panic(fmt.Sprintf("object %q: object assertion SHOW reuses %q and cannot set show constructor options", obj.Name, base.Name))
		}
	}
}

func validateShowOutputAssertReuse(obj Object, g Generators) {
	if obj.Variant != nil && obj.Variant.ShowOutputShowRowFromBase && !g.ShowOutputAssert.Show {
		panic(fmt.Sprintf("object %q: Variant.ShowOutputShowRowFromBase needs ShowOutputShow", obj.Name))
	}
	if !obj.ReusesBaseShowOutputAssertShow() {
		return
	}
	base := validateShowReuseBase(obj, "show output assertion SHOW", func(b Generators) bool { return b.ShowOutputAssert.Show })
	if len(g.ShowOutputAssert.ShowSkipFields) > 0 {
		panic(fmt.Sprintf("object %q: show output assertion SHOW reuses %q and cannot set skip fields", obj.Name, base.Name))
	}
}

func validateShowReuseBase(obj Object, label string, baseGenerates func(Generators) bool) *Object {
	base := showReuseBase(obj, label)
	if !baseGenerates(ObjectGenerators(base.Generators...)) {
		panic(fmt.Sprintf("object %q: %s reuses %q, which does not generate it", obj.Name, label, base.Name))
	}
	return base
}
