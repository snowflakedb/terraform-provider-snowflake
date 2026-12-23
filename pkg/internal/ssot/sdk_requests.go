package ssot

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/genhelpers"
)

// TODO [SNOW-4791449]: Take these names from every generator. The SDK, resource, and data source generators and their
// templates still build some request, struct, and method names inline, such as NewShow{{ .Name }}Request.

// SdkRequestName is the SDK request of a top-level operation, such as CreateComputePoolRequest for Create. It is the
// query struct name the SDK generator uses for the operation, with Request in place of the struct: SdkConfig for an
// object, the variant query struct name for a variant, such as CreateAdaptiveWarehouseRequest. The request of ALTER is
// the one of AlterOwner. SdkCreateRequestObjectName names a nested request, not this one.
func (obj Object) SdkRequestName(operation string) string {
	return obj.sdkQueryStructName(operation) + "Request"
}

// sdkQueryStructName is the name of the query struct of an operation: the one SdkConfig fills, and for a variant the one
// VariantCreateConfig and VariantAlterConfig fill. Drop, Show, and Describe requests are named after the operation and the
// object, whatever the query struct name is.
func (obj Object) sdkQueryStructName(operation string) string {
	if operation == "Alter" {
		obj = obj.AlterOwner()
	}
	if obj.VariantBase() != nil {
		return obj.variantQueryStructName(operation)
	}
	cfg := obj.SdkConfig()
	switch {
	case operation == "Create" && cfg.CreateQueryStructName != "":
		return cfg.CreateQueryStructName
	case operation == "Alter" && cfg.AlterQueryStructName != "":
		return cfg.AlterQueryStructName
	default:
		return operation + obj.Name
	}
}

// variantQueryStructName is the CREATE or ALTER query struct name of a variant: the operation and its request stem.
func (obj Object) variantQueryStructName(operation string) string {
	return operation + obj.requestStem()
}

// VariantSuffix is the name of a variant without its base, such as Adaptive for WarehouseAdaptive. It names the SDK
// methods of the variant, such as CreateAdaptive. It is empty for an object that is not a variant.
func (obj Object) VariantSuffix() string {
	if base := obj.VariantBase(); base != nil {
		return obj.VariantStem(base.Name)
	}
	return ""
}

// SdkAlterStem is the name the SET and UNSET structs of the object are built from: the name of AlterOwner.
func (obj Object) SdkAlterStem() string {
	return obj.AlterOwner().Name
}

// SdkSetStructName is the query struct of the main SET block, such as ComputePoolSet.
func (obj Object) SdkSetStructName() string {
	return obj.SdkAlterStem() + "Set"
}

// SdkUnsetStructName is the query struct of the main UNSET block, such as ComputePoolUnset.
func (obj Object) SdkUnsetStructName() string {
	return obj.SdkAlterStem() + "Unset"
}

// SdkSetRequestName is the SDK request of the main SET block, such as ComputePoolSetRequest.
func (obj Object) SdkSetRequestName() string {
	return obj.SdkSetStructName() + "Request"
}

// SdkUnsetRequestName is the SDK request of the main UNSET block, such as ComputePoolUnsetRequest.
func (obj Object) SdkUnsetRequestName() string {
	return obj.SdkUnsetStructName() + "Request"
}

// SdkFieldName is the Go field of a clause in the SDK structs: the clause Field, or the attribute name in camel case.
func SdkFieldName(attr Attribute, clause SqlClause) string {
	if clause.Field != "" {
		return clause.Field
	}
	return genhelpers.SnakeCaseToCamel(attr.Name)
}

// SdkClauseRequired reports whether the SDK field of a clause is required. An explicit Required or Optional on the
// clause wins. Otherwise CREATE uses Attribute.Required, and SET and UNSET are optional.
func SdkClauseRequired(attr Attribute, clause SqlClause, use ClauseUse) bool {
	if clause.Required != nil {
		return *clause.Required
	}
	return use == ClauseCreate && attr.Required
}

// SdkRequestField is one field that an attribute sends in an SDK request.
type SdkRequestField struct {
	Attr *Attribute
	// Use is the statement the request is for.
	Use      ClauseUse
	Name     string
	Required bool
	// Slice is set for a list or set. An optional scalar is a pointer; a required one is a value.
	Slice bool
	// ValueType is the scalar type without the sdk prefix: int, bool, string, an enum, or an identifier type.
	// An UNSET field is a bool. Empty for a slice.
	ValueType string
	// ItemType is the element type of a slice without the sdk prefix, such as ComputePoolInstanceFamily.
	// Empty when the element is not an enum.
	ItemType string
}

// ValueIsSdkType reports whether the scalar type of the field belongs to the sdk package, as an identifier or an enum
// does, and is not a Go builtin.
func (f SdkRequestField) ValueIsSdkType() bool {
	return f.ValueType != sdkTypeInt && f.ValueType != sdkTypeBool && f.ValueType != sdkTypeString
}

// SdkLiteral is the Go expression that sets the field to the values: one item for a scalar, and one item per element
// for a list or set of enums. An item is a value of the type of the attribute: an int, a bool, a string, or the SQL
// value of an enum. It is for the generated tests, which write the values the SDK request takes.
func (f SdkRequestField) SdkLiteral(items ...any) string {
	if !f.Slice {
		if len(items) != 1 {
			panic(fmt.Sprintf("attribute %q: a scalar has one value, not %d", f.Attr.Name, len(items)))
		}
		return f.Attr.SdkLiteral(items[0])
	}
	if f.ItemType == "" || f.Attr.Elem == nil {
		panic(fmt.Sprintf("attribute %q: only a collection of enums has a Go literal", f.Attr.Name))
	}
	elements := make([]string, 0, len(items))
	for _, item := range items {
		elements = append(elements, f.Attr.Elem.SdkLiteral(item))
	}
	return fmt.Sprintf("[]sdk.%s{%s}", f.ItemType, strings.Join(elements, ", "))
}

// SdkLiteral is the Go expression of a scalar value of the attribute: an int, a bool, a string, or the SQL value of an
// enum, which is the constant of the SDK type, such as sdk.WarehouseTypeStandard. It panics for a value that is not a
// valid value of the attribute, with the same check as the test values.
func (a Attribute) SdkLiteral(item any) string {
	if err := testValueItemMatches(a, item); err != nil {
		panic(fmt.Sprintf("attribute %q: %v", a.Name, err))
	}
	switch a.Type {
	case AttrInt:
		return strconv.Itoa(item.(int))
	case AttrBool:
		return strconv.FormatBool(item.(bool))
	case AttrString:
		return strconv.Quote(item.(string))
	default:
		name, _ := a.ColumnEnum().ConstantName(item.(string))
		return "sdk." + name
	}
}

// Pointer reports whether the field is a pointer in the SDK request.
func (f SdkRequestField) Pointer() bool {
	return !f.Required && !f.Slice
}

// SdkRequestFields are the request fields of the attributes of one statement, in list order. Markers, such as tags
// and parameters, and SQL-only clauses have no request field of their own and are left out.
func SdkRequestFields(attrs []*Attribute, use ClauseUse) []SdkRequestField {
	var fields []SdkRequestField
	for _, attr := range attrs {
		if attr == nil || attr.ClauseMarkerName() != "" || attr.SqlOnly || attr.IsFixed() && use == ClauseCreate {
			continue
		}
		clause := attr.EffectiveSqlClause(use)
		field := SdkRequestField{
			Attr:     attr,
			Use:      use,
			Name:     SdkFieldName(*attr, clause),
			Required: SdkClauseRequired(*attr, clause, use),
		}
		switch {
		case use == ClauseUnset:
			field.ValueType = sdkTypeBool
		case attr.Type == AttrList || attr.Type == AttrSet:
			field.Slice = true
			if attr.Elem != nil && attr.Elem.Type == AttrEnum && attr.Elem.Enum != nil {
				field.ItemType = attr.Elem.Enum.SdkTypeName()
			}
		default:
			field.ValueType = SdkScalarKind(*attr, clause)
		}
		fields = append(fields, field)
	}
	return fields
}

// SdkRequestField is the request field of a catalog parameter, which the Parameters clause of a statement spreads. It
// has the attribute of its kind, so the values of the fields are guessed the same way. A bool has the default of the
// parameter as its Default, so its value is the opposite. An int has none: its range can depend on the variant, such as
// STATEMENT_TIMEOUT_IN_SECONDS of an interactive warehouse. The kind is an int, a bool, a string, or an object
// identifier; it panics for another kind.
func (p ParameterDef) SdkRequestField(use ClauseUse) SdkRequestField {
	attr := &Attribute{Name: p.FieldName()}
	field := SdkRequestField{Attr: attr, Use: use, Name: p.StructFieldName(), ValueType: p.Kind}
	switch AttributeType(p.Kind) {
	case AttrInt:
		attr.Type = AttrInt
	case AttrBool:
		value, err := strconv.ParseBool(p.DefaultValue)
		if err != nil {
			panic(fmt.Sprintf("parameter %q: default %q is not a bool", p.SqlName, p.DefaultValue))
		}
		attr.Type, attr.Default = AttrBool, DefaultValue(value)
	case AttrString:
		attr.Type = AttrString
	default:
		switch p.Kind {
		case "AccountObjectIdentifier", "DatabaseObjectIdentifier", "SchemaObjectIdentifier":
			attr.Type, attr.IdentifierType = AttrIdentifier, p.Kind
		default:
			panic(fmt.Sprintf("parameter %q: kind %q has no request field for the generated tests", p.SqlName, p.Kind))
		}
	}
	if use == ClauseUnset {
		field.ValueType = sdkTypeBool
	}
	return field
}

// SdkParameterType is the type of the SDK field of an attribute written as a parameter clause: the semantic type, and the
// enum when the type is an enum. An enum is the one of the column (ShowEnum, then Enum), or the one the clause sets, which
// also makes a string an enum. An identifier written as a parameter is quoted text, so it is a string.
func SdkParameterType(attr Attribute, clause SqlClause) (AttributeType, *Enum) {
	attrType, enum := attr.SdkType(), attr.ColumnEnum()
	if clause.Enum != nil {
		attrType, enum = AttrEnum, clause.Enum
	}
	if attrType == AttrIdentifier {
		attrType = AttrString
	}
	return attrType, enum
}

// The scalar types of a request field: the Go builtins, and StringAllowEmpty of the sdk package, a string SET can clear.
const (
	sdkTypeInt              = "int"
	sdkTypeBool             = "bool"
	sdkTypeString           = "string"
	sdkTypeStringAllowEmpty = "StringAllowEmpty"
)

// SdkScalarKind is the Go type of the SDK field of a scalar clause, without the pointer and the sdk prefix: int, bool,
// string, StringAllowEmpty, an enum, or an identifier type. The SDK generator builds the field with it, and the
// request fields of the generated tests read it, so both agree. It is empty for a type that is not a scalar.
func SdkScalarKind(attr Attribute, clause SqlClause) string {
	if attr.Type == AttrIdentifier && clause.Kind != SqlKindParameter {
		if clause.IdType != "" {
			return clause.IdType
		}
		return attr.IdentifierType
	}
	attrType, enum := SdkParameterType(attr, clause)
	switch attrType {
	case AttrInt:
		return sdkTypeInt
	case AttrBool:
		return sdkTypeBool
	case AttrString:
		if clause.AllowEmpty {
			return sdkTypeStringAllowEmpty
		}
		return sdkTypeString
	case AttrEnum:
		if enum == nil || enum.Name == "" {
			panic(fmt.Sprintf("attribute %q: enum without Enum", attr.Name))
		}
		return enum.Kind()
	default:
		return ""
	}
}
