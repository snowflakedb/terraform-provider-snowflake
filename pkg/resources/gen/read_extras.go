package gen

import (
	"fmt"
	"slices"
	"strconv"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/genhelpers"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/ssot"
)

// IdentityStateSets are the d.Set calls of a generated SetFieldsNotSetByRead: the identifier fields, taken from the
// parsed id, in the order name, database, schema. Import runs it because Read does not write them.
// The other fields are written by the Read that follows the import.
func (m ResourceModel) IdentityStateSets() []string {
	if !m.Hooks.SetFieldsNotSetByRead.Generate {
		return nil
	}
	switch m.IdType {
	case "AccountObjectIdentifier":
		return []string{`d.Set("name", id.Name())`}
	case "DatabaseObjectIdentifier":
		return []string{`d.Set("name", id.Name())`, `d.Set("database", id.DatabaseName())`}
	case "SchemaObjectIdentifier", "SchemaObjectIdentifierWithArguments":
		return []string{`d.Set("name", id.Name())`, `d.Set("database", id.DatabaseName())`, `d.Set("schema", id.SchemaName())`}
	default:
		panic(fmt.Sprintf("object %q: SetFieldsNotSetByRead is generated only for an account, database, or schema object identifier, not %q", m.Name, m.IdType))
	}
}

// ImportAttributeSets are the calls of a generated SetFieldsNotSetByRead that write the attributes with a Snowflake default
// from the SHOW row, or from the DESCRIBE details when SHOW has no such column. Read does not write them: it copies them
// from the configuration. Only simple attributes are supported.
func (m ResourceModel) ImportAttributeSets() []string {
	if !m.Hooks.SetFieldsNotSetByRead.Generate {
		return nil
	}
	var sets []string
	for _, attr := range m.importedAttributes() {
		if derived, ok := m.derivedAttribute(attr.Name); ok {
			sets = append(sets, derived.importCall(m.Prefix()))
		} else if col, ok := findColumn(m.ShowColumns, attr.Name); ok {
			sets = append(sets, m.importCall(attr, col, m.Prefix()))
		} else if col, ok := findColumn(m.DescribeColumns, attr.Name); ok {
			sets = append(sets, m.importCall(attr, col, m.Prefix()+"Details"))
		}
	}
	return sets
}

// importedAttributes are the attributes with a Snowflake default that have a SHOW or a DESCRIBE column.
func (m ResourceModel) importedAttributes() []ResourceAttribute {
	identity := m.identityNames()
	var attributes []ResourceAttribute
	for _, attr := range m.Attributes {
		if !attr.HasSnowflakeDefault || attr.Required || attr.Computed || attr.CreateOnly {
			continue
		}
		if _, skip := identity[attr.Name]; skip {
			continue
		}
		_, inShow := findColumn(m.ShowColumns, attr.Name)
		_, inDescribe := findColumn(m.DescribeColumns, attr.Name)
		_, derived := m.derivedAttribute(attr.Name)
		if inShow || inDescribe || derived {
			attributes = append(attributes, attr)
		}
	}
	return attributes
}

func (m ResourceModel) importsFrom(inShow bool) bool {
	if !m.Hooks.SetFieldsNotSetByRead.Generate {
		return false
	}
	for _, attr := range m.importedAttributes() {
		_, ok := findColumn(m.ShowColumns, attr.Name)
		if _, derived := m.derivedAttribute(attr.Name); derived {
			ok = true
		}
		if ok == inShow {
			return true
		}
	}
	return false
}

// ImportShowRowIgnored is true when the generated SetFieldsNotSetByRead and the checks write and read nothing from the SHOW row. The ext after the writes gets the row.
func (m ResourceModel) ImportShowRowIgnored() bool {
	return m.Hooks.SetFieldsNotSetByRead.Generate && !m.importsFrom(true) && len(m.ImportShowGuards()) == 0 && !m.importPassesShowRowToExt()
}

// importPassesShowRowToExt is true when the ext after the generated writes gets the SHOW row. An import that describes
// passes the DESCRIBE details instead, so it can skip SHOW.
func (m ResourceModel) importPassesShowRowToExt() bool {
	return m.Hooks.AfterSetFieldsNotSetByRead.Present && !m.ImportNeedsDescribe()
}

// ImportAfterArgument is the object that the ext after the generated writes gets: the DESCRIBE details when the import
// describes, otherwise the SHOW row.
func (m ResourceModel) ImportAfterArgument() string {
	if m.ImportNeedsDescribe() {
		return m.Prefix() + "Details"
	}
	return m.Prefix()
}

// ImportNeedsDescribe is true when the generated import reads the DESCRIBE details: it writes an attribute from them or guards the variant with them.
func (m ResourceModel) ImportNeedsDescribe() bool {
	return m.importsFrom(false) || len(m.ImportDescribeGuards()) > 0
}

// ImportSkipsShow is true when the generated import needs only the DESCRIBE details, so SHOW would only repeat the existence check.
func (m ResourceModel) ImportSkipsShow() bool {
	return m.Hooks.ShowByIdInSdk.Generate && m.ImportShowRowIgnored() && m.ImportNeedsDescribe()
}

// ImportGuard rejects an import of an object of another variant.
type ImportGuard struct {
	Attribute string
	Value     string
	// Actual is the Go expression of the value that SHOW or DESCRIBE reports.
	Actual string
	// Expected is the Go expression of the fixed value: the SDK constant of an enum column, otherwise the quoted string.
	Expected string
	// FromShow is true when the value comes from the SHOW row, false when it comes from the DESCRIBE details.
	FromShow bool
}

// ImportShowGuards are the guards that read the SHOW row. They run before the DESCRIBE step, which may fail on another kind of object.
func (m ResourceModel) ImportShowGuards() []ImportGuard {
	return m.guardsOf(true)
}

// ImportDescribeGuards are the guards that read the DESCRIBE details.
func (m ResourceModel) ImportDescribeGuards() []ImportGuard {
	return m.guardsOf(false)
}

func (m ResourceModel) guardsOf(fromShow bool) []ImportGuard {
	var guards []ImportGuard
	for _, guard := range m.ImportGuards() {
		if guard.FromShow == fromShow {
			guards = append(guards, guard)
		}
	}
	return guards
}

// guardColumn is the column that a guard reads, found by the SHOW and DESCRIBE key of the attribute. SHOW wins over DESCRIBE.
func (m ResourceModel) guardColumn(showKey string) (ssot.Column, bool, bool) {
	if col, ok := findColumnByShowKey(m.ShowColumns, showKey); ok {
		return col, true, true
	}
	col, ok := findColumnByShowKey(m.DescribeColumns, showKey)
	return col, false, ok
}

func findColumnByShowKey(columns []ssot.Column, showKey string) (ssot.Column, bool) {
	for _, column := range columns {
		if column.Attr.EffectiveShowName() == showKey {
			return column, true
		}
	}
	return ssot.Column{}, false
}

// ImportGuards are the checks of the generated import that a fixed attribute has the value that the resource always
// creates, read from the SHOW row or, when SHOW has no such column, from the DESCRIBE details. The SHOW row can come from
// a ShowByIdInSdk ext. A fixed attribute with an update mapping has no guard: an object of another type is converted
// with ALTER, so the import accepts it.
func (m ResourceModel) ImportGuards() []ImportGuard {
	if !m.Hooks.ShowByIdInSdk.Present {
		return nil
	}
	var guards []ImportGuard
	for _, attr := range m.Attributes {
		if attr.FixedValue == "" || attr.ConvertsInPlace {
			continue
		}
		col, fromShow, ok := m.guardColumn(attr.ShowKey)
		if !ok {
			continue
		}
		if col.Attr.Type != ssot.AttrString && col.Attr.Type != ssot.AttrEnum {
			panic(fmt.Sprintf("object %q: the import guard of %q supports only a string or an enum column, not %s", m.Name, attr.Name, col.Attr.Type))
		}
		if col.Attr.OptionalInShow {
			panic(fmt.Sprintf("object %q: the import guard of %q does not support an optional column", m.Name, attr.Name))
		}
		row := m.Prefix()
		if !fromShow {
			row += "Details"
		}
		actual := fmt.Sprintf("%s.%s", row, col.GoName())
		expected := strconv.Quote(attr.FixedValue)
		if col.Attr.Type == ssot.AttrEnum {
			// An enum column compares with the SDK constant of the value, so the enum has to declare it.
			enum := guardEnum(col, fromShow)
			if enum == nil {
				panic(fmt.Sprintf("object %q: the import guard of %q reads the enum column %q, which has no enum", m.Name, attr.Name, col.Attr.Name))
			}
			constant, ok := enum.ConstantName(attr.FixedValue)
			if !ok {
				panic(fmt.Sprintf("object %q: the fixed value %q of %q is not a value of the %s enum of the column %q", m.Name, attr.FixedValue, attr.Name, enum.Name, col.Attr.Name))
			}
			expected = "sdk." + constant
		}
		guards = append(guards, ImportGuard{Attribute: attr.Name, Value: attr.FixedValue, Actual: actual, Expected: expected, FromShow: fromShow})
	}
	return guards
}

// guardEnum is the enum that the SDK field of the guarded column has: DescribeEnum or Enum for a DESCRIBE column, ColumnEnum for a SHOW one.
func guardEnum(col ssot.Column, fromShow bool) *ssot.Enum {
	if fromShow {
		return col.Attr.ColumnEnum()
	}
	if col.Attr.DescribeEnum != nil {
		return col.Attr.DescribeEnum
	}
	return col.Attr.Enum
}

// SupportsImportPermissiveMode is true when the resource has a mode-dependent import: the generated import writes an
// attribute with a Snowflake default, or the import ext does (ImportPermissiveModeInExt).
func (m ResourceModel) SupportsImportPermissiveMode() bool {
	return len(m.ImportAttributeSets()) > 0 || m.ImportPermissiveModeInExt
}

// ImportPermissiveModeResources are the names of the resources of the definitions that support IMPORT_PERMISSIVE_MODE,
// sorted. They are the ones that list it in the experiment documentation.
func ImportPermissiveModeResources() []string {
	var names []string
	for _, object := range GetAllObjects() {
		model := ModelFromInputObject(object, nil, nil)
		if model.SupportsImportPermissiveMode() {
			names = append(names, "snowflake_"+genhelpers.ToSnakeCase(model.Name))
		}
	}
	slices.Sort(names)
	return names
}

// ImportNeedsPermissiveMode is true when the import reads the experiment: the ext call, or an attribute written from SHOW or DESCRIBE.
func (m ResourceModel) ImportNeedsPermissiveMode() bool {
	return (m.Hooks.SetFieldsNotSetByRead.Present && !m.Hooks.SetFieldsNotSetByRead.Generate) || len(m.ImportAttributeSets()) > 0 || m.Hooks.AfterSetFieldsNotSetByRead.Present
}

func (m ResourceModel) importCall(attr ResourceAttribute, col ssot.Column, row string) string {
	optional := col.Attr.OptionalInShow
	var helper string
	switch {
	case col.Attr.Type == ssot.AttrString || col.Attr.Type == ssot.AttrEnum:
		helper = "importStringAttribute"
		if optional {
			helper = "importOptionalStringAttribute"
		}
	case col.Attr.Type == ssot.AttrBool && attr.Classified.IsBoolString():
		helper = "importBooleanStringAttribute"
		if optional {
			helper = "importOptionalBooleanStringAttribute"
		}
	case col.Attr.Type == ssot.AttrBool && !optional:
		helper = "importBooleanAttribute"
	case col.Attr.Type == ssot.AttrInt && attr.Classified.IntDefault:
		helper = "importIntWithIntDefaultAttribute"
		if optional {
			helper = "importOptionalIntWithIntDefaultAttribute"
		}
	case col.Attr.Type == ssot.AttrInt:
		helper = "importIntAttribute"
		if optional {
			helper = "importOptionalIntAttribute"
		}
	default:
		panic(fmt.Sprintf("object %q: a generated SetFieldsNotSetByRead supports only simple attributes, not %q (%s)", m.Name, attr.Name, col.Attr.Type))
	}
	return fmt.Sprintf("%s(d, %q, importPermissiveMode, %s.%s)", helper, attr.Name, row, col.GoName())
}

// DescribeStateSets are the d.Set calls of a generated SetDescribeOutput: the required attributes that SHOW does not
// return and DESCRIBE does, copied into state on every read. A required attribute is not drift-tracked by the generated
// external changes, so this is how Read keeps it in sync with Snowflake. Only plain string and enum columns are supported.
func (m ResourceModel) DescribeStateSets() []string {
	if !m.Hooks.SetDescribeOutput.Generate {
		return nil
	}
	if !m.Hooks.DescribeInSdk.Present || !m.DescribeFailRead {
		panic(fmt.Sprintf("object %q: a generated SetDescribeOutput needs DescribeInSdk and DescribeFailRead, because it reads the details", m.Name))
	}
	required := make(map[string]struct{}, len(m.Attributes))
	for _, attr := range m.Attributes {
		if attr.Required {
			required[attr.Name] = struct{}{}
		}
	}
	identity := m.identityNames()
	var sets []string
	for _, column := range m.DescribeColumns {
		col := column.Attr
		if _, ok := required[col.Name]; !ok {
			continue
		}
		if _, inShow := findColumn(m.ShowColumns, col.Name); inShow {
			continue
		}
		if _, skip := identity[col.Name]; skip || col.CreateOnly {
			continue
		}
		if (col.Type != ssot.AttrString && col.Type != ssot.AttrEnum) || col.OptionalInShow || len(col.Children) > 0 {
			panic(fmt.Sprintf("object %q: SetDescribeOutput is not generated for column %q: only a plain string or enum is supported", m.Name, col.Name))
		}
		sets = append(sets, fmt.Sprintf("d.Set(%q, %sDetails.%s)", col.Name, m.Prefix(), column.GoName()))
	}
	return sets
}
