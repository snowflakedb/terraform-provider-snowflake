package gen

import (
	"fmt"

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
	case "SchemaObjectIdentifier":
		return []string{`d.Set("name", id.Name())`, `d.Set("database", id.DatabaseName())`, `d.Set("schema", id.SchemaName())`}
	default:
		panic(fmt.Sprintf("object %q: SetFieldsNotSetByRead is generated only for an account, database, or schema object identifier, not %q", m.Name, m.IdType))
	}
}

// ImportAttributeSets are the calls of a generated SetFieldsNotSetByRead that write the attributes with a Snowflake default
// from the SHOW row. Read does not write them: it copies them from the configuration. Only simple attributes are supported.
func (m ResourceModel) ImportAttributeSets() []string {
	if !m.Hooks.SetFieldsNotSetByRead.Generate {
		return nil
	}
	identity := m.identityNames()
	var sets []string
	for _, attr := range m.Attributes {
		if !attr.HasSnowflakeDefault || attr.Required || attr.Computed || attr.CreateOnly {
			continue
		}
		if _, skip := identity[attr.Name]; skip {
			continue
		}
		col, ok := findColumn(m.ShowColumns, attr.Name)
		if !ok {
			continue
		}
		sets = append(sets, m.importCall(attr, col))
	}
	return sets
}

// ImportShowRowIgnored is true when the generated SetFieldsNotSetByRead uses only the id, so the SHOW row is not kept.
func (m ResourceModel) ImportShowRowIgnored() bool {
	return m.Hooks.SetFieldsNotSetByRead.Generate && len(m.ImportAttributeSets()) == 0
}

// ImportNeedsPermissiveMode is true when the import reads the experiment: the ext call, or an attribute written from SHOW.
func (m ResourceModel) ImportNeedsPermissiveMode() bool {
	return (m.Hooks.SetFieldsNotSetByRead.Present && !m.Hooks.SetFieldsNotSetByRead.Generate) || len(m.ImportAttributeSets()) > 0
}

func (m ResourceModel) importCall(attr ResourceAttribute, col ssot.Column) string {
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
	return fmt.Sprintf("%s(d, %q, importPermissiveMode, %s.%s)", helper, attr.Name, m.Prefix(), col.GoName())
}

// DescribeStateSets are the d.Set calls of a generated SetDescribeOutput: the required attributes that SHOW does not
// return and DESCRIBE does, copied into state on every read. A required attribute is not drift-tracked by the generated
// external changes, so this is how Read keeps it in sync with Snowflake. Only plain string columns are supported.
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
		if col.Type != ssot.AttrString || col.OptionalInShow || len(col.Children) > 0 {
			panic(fmt.Sprintf("object %q: SetDescribeOutput is not generated for column %q: only a plain string is supported", m.Name, col.Name))
		}
		sets = append(sets, fmt.Sprintf("d.Set(%q, %sDetails.%s)", col.Name, m.Prefix(), column.GoName()))
	}
	return sets
}
