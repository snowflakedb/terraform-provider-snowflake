package ssot

import (
	"fmt"
	"strings"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/collections"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/genhelpers"
)

// SqlKind is the SQL clause shape: parameter, keyword, identifier, static, or object.
type SqlKind string

const (
	SqlKindParameter  SqlKind = "parameter"
	SqlKindKeyword    SqlKind = "keyword"
	SqlKindIdentifier SqlKind = "identifier"
	SqlKindStatic     SqlKind = "static"
	// SqlKindObject is a nested struct: the fields are the Children of the attribute, or the Children of the Elem object
	// of a list. See ObjectParameter.
	SqlKindObject SqlKind = "object"
	// SqlKindPreexistingStruct is a nested query struct built from another SSOT attribute. See PreexistingStructOf.
	SqlKindPreexistingStruct SqlKind = "preexisting_struct"
	// SqlKindPredefined is a Go type the SDK already has, such as datatypes.DataType. See PredefinedType.
	SqlKindPredefined SqlKind = "predefined"
	// SqlKindWrapString is a helper struct around a string: static SQL, the string, then static SQL. See WrapString.
	SqlKindWrapString SqlKind = "wrap_string"
	// SqlKindTags is the TAG clause of a statement: TAG on CREATE, SET TAG on SET, UNSET TAG on UNSET. See TagsClause.
	SqlKindTags SqlKind = "tags"
	// SqlKindParameters is the parameter catalog spread into a statement. See ParametersClause.
	SqlKindParameters SqlKind = "parameters"
)

// SqlQuotes is the quote ddl tag. Zero means no quote tag.
type SqlQuotes string

const (
	SqlQuotesSingle SqlQuotes = "single_quotes"
	SqlQuotesDouble SqlQuotes = "double_quotes"
	SqlQuotesNo     SqlQuotes = "no_quotes"
	// SqlQuotesDoubleDollar wraps a string in $$ with no space. It is valid on a string parameter.
	SqlQuotesDoubleDollar SqlQuotes = "double_dollar_quotes"
)

// SqlParens is the parentheses ddl tag. Zero means no parentheses tag.
type SqlParens string

const (
	SqlParensYes  SqlParens = "parentheses"
	SqlParensNo   SqlParens = "no_parentheses"
	SqlParensMust SqlParens = "must_parentheses"
)

// SqlEquals is the equals ddl tag. Zero leaves the identifier default, which has no equals tag.
type SqlEquals string

const (
	SqlEqualsYes   SqlEquals = "equals"
	SqlEqualsNo    SqlEquals = "no_equals"
	SqlEqualsArrow SqlEquals = "arrow_equals"
)

// ClauseUse selects CreateSql, SetSql, or UnsetSql.
type ClauseUse int

const (
	ClauseCreate ClauseUse = iota
	ClauseSet
	ClauseUnset
)

// SqlClause is one attribute's SQL in CREATE, SET, or UNSET.
// A zero SqlClause in that statement's list uses the type default.
// Create and set default from the attribute type. Unset defaults to a bool keyword.
// An explicit constructor replaces that default. Clause applies functional options on top of it.
// A zero SqlClause outside the list is absent. Leave an attribute out of Unset to omit unset.
// Set UnsetSql to a parameter clause to unset by setting a value.
type SqlClause struct {
	Present  bool
	fromType bool
	Kind     SqlKind
	// SQL is the clause text. Empty means the uppercase attribute Name.
	SQL         string
	Quotes      SqlQuotes
	Parentheses SqlParens
	Equals      SqlEquals
	// Reverse puts a list parameter before its SQL text, as in ADD id TO ALLOWED_DATABASES.
	Reverse bool
	// Required overrides optional-ness. Nil follows Attribute.Required on create and is optional on set.
	Required *bool
	// ItemStruct is the list-item query struct name. ListParameter sets it.
	ItemStruct string
	// IdType is the identifier type, without a pointer. IdentifierKeyword sets it.
	IdType string
	// Field is the Go field name. A static clause needs an unexported one (StaticSQL sets it). Any other clause uses it
	// instead of the name derived from the SQL text or the attribute name. FieldName sets it.
	Field string
	// Enum makes the field an enum parameter of this enum, whatever the attribute type is. EnumOf sets it.
	Enum *Enum
	// AllowEmpty makes a string parameter take an empty string (StringAllowEmpty), so SET can clear the value. AllowEmpty sets it.
	AllowEmpty bool
	// AsParameter writes an object clause as a parameter field (ddl "parameter", the SQL text is the parameter name) instead
	// of a list. AsParameter sets it.
	AsParameter bool
	// TextValue writes a string as a keyword field, such as a double-quoted column name. TextKeyword sets it.
	TextValue bool
	// GoType is the Go type of a predefined field, such as DataType or []Column. PredefinedType sets it.
	GoType string
	// KeywordShape writes a predefined type as a keyword field instead of a parameter, for a Go type that prints itself,
	// such as []Column or *ForeignKeyOnAction. On a preexisting struct or a nested object it writes a keyword field
	// instead of a list. KeywordShape sets it.
	KeywordShape bool
	// SharedToOpts makes the struct this clause builds generate a standalone toOpts method, so another SDK interface can
	// call it. SharedToOpts sets it on the attribute whose struct it is.
	SharedToOpts bool
	// ValueKeyword makes a keyword clause carry the value of the attribute instead of marking presence: the enum is written
	// as a bare keyword. EnumKeyword sets it.
	ValueKeyword bool
	// Variants are the provider-like variants of an object: each is a struct of the attributes it refers to, and the
	// object has one optional field per variant, exactly one of which is set. WithVariants sets it.
	Variants []SqlVariant
	// StructName is the name of the nested struct or list-of-objects struct generated for this clause. StructName sets it.
	StructName string
	// StructAttr is the attribute whose struct the clause embeds. The generator builds that struct from the attribute.
	// PreexistingStructOf sets it.
	StructAttr *Attribute
	// StructUse selects the statement of StructAttr: CREATE, SET, or UNSET. PreexistingStructOfUse sets it.
	StructUse ClauseUse
	// NoComma separates the elements of a nested struct without commas. NoComma sets it. ObjectParameter defaults to true;
	// Commas() sets it false so EQUALITY (c1, c2, ANALYZER => '...') keeps commas.
	NoComma bool
	// Before and After are the static SQL around a wrapped string. SQLBefore and SQLAfter set them.
	Before WrapSQL
	After  WrapSQL
}

// WrapSQL is one static field of a wrapped string. Field is the unexported Go name. SQL is the ddl text.
type WrapSQL struct {
	Field string
	SQL   string
}

// SqlVariant is one variant of an object, such as a storage provider. Fields are references to attributes, in SQL order.
// An attribute is a field with the CREATE clause it already has.
type SqlVariant struct {
	Key    string
	Fields []*Attribute
}

// SqlClauseOption changes one default on a SqlClause.
// A zero option field keeps the constructor default.
type SqlClauseOption func(*SqlClause)

// FixedSQL is the CREATE text of a fixed value. Single quotes wrap it, unless the clause says otherwise.
// WAREHOUSE_TYPE with FixedValue ADAPTIVE and single quotes is WAREHOUSE_TYPE = 'ADAPTIVE'.
func (a Attribute) FixedSQL(clause SqlClause) string {
	text := clause.SQLText(a)
	value := a.FixedValue
	switch clause.Quotes {
	case SqlQuotesSingle:
		value = "'" + strings.ReplaceAll(value, "'", "''") + "'"
	case SqlQuotesDouble:
		value = `"` + value + `"`
	}
	if clause.Equals == SqlEqualsNo {
		return text + " " + value
	}
	return text + " = " + value
}

// SQLText is the clause text. Empty SQL is the uppercase attribute Name.
func (c SqlClause) SQLText(attr Attribute) string {
	if c.SQL != "" {
		return c.SQL
	}
	return strings.ToUpper(attr.Name)
}

// Ddl is the ddl tag body: kind, then quote, parentheses, and equals tags when set.
func (c SqlClause) Ddl() string {
	parts := []string{string(c.Kind)}
	if c.Quotes != "" {
		parts = append(parts, string(c.Quotes))
	}
	if c.Parentheses != "" {
		parts = append(parts, string(c.Parentheses))
	}
	if c.Equals != "" {
		parts = append(parts, string(c.Equals))
	}
	if c.Reverse {
		parts = append(parts, "reverse")
	}
	return strings.Join(parts, ",")
}

func IntParameter(opts ...SqlClauseOption) SqlClause {
	return newClause(SqlKindParameter, nil, opts)
}

func BoolParameter(opts ...SqlClauseOption) SqlClause {
	return newClause(SqlKindParameter, nil, opts)
}

// PlainParameter is a parameter clause with no quote tag, whatever the type of the attribute is.
// The type defaults add one to a string (single quotes) and to an enum (no quotes).
func PlainParameter(opts ...SqlClauseOption) SqlClause {
	return newClause(SqlKindParameter, nil, opts)
}

func StringParameter(opts ...SqlClauseOption) SqlClause {
	return newClause(SqlKindParameter, func(c *SqlClause) {
		c.Quotes = SqlQuotesSingle
	}, opts)
}

func EnumParameter(opts ...SqlClauseOption) SqlClause {
	return newClause(SqlKindParameter, func(c *SqlClause) {
		c.Quotes = SqlQuotesNo
	}, opts)
}

// ListParameter is a parameter clause for a list.
// itemStruct is the item query struct, which stays outside this clause.
func ListParameter(itemStruct string, opts ...SqlClauseOption) SqlClause {
	return newClause(SqlKindParameter, func(c *SqlClause) {
		c.Parentheses = SqlParensYes
		c.ItemStruct = itemStruct
	}, opts)
}

// TagsClause is the tags clause: optional TAG in CREATE, SET TAG in SET, and UNSET TAG in UNSET.
// The statement that holds it picks the form.
func TagsClause() SqlClause {
	return newClause(SqlKindTags, nil, nil)
}

// ParametersClause is the parameter catalog spread. The statement that holds it picks the SET or UNSET form.
func ParametersClause() SqlClause {
	return newClause(SqlKindParameters, nil, nil)
}

// StaticSQL is a private static field of a SQL struct.
// field is the unexported Go name. sql is the ddl text, such as WAREHOUSE_TYPE = 'ADAPTIVE' or SET.
// The attribute is SqlOnly so schema, resource, model, and assertion generation skip it.
func StaticSQL(field, sql string) SqlClause {
	return newClause(SqlKindStatic, func(c *SqlClause) {
		c.Field = field
		c.SQL = sql
	}, nil)
}

// BoolKeyword is a bare keyword.
func BoolKeyword(opts ...SqlClauseOption) SqlClause {
	return newClause(SqlKindKeyword, nil, opts)
}

// ValueKeyword writes the attribute value as a keyword. The attribute type chooses the field: an enum, a string,
// a list of strings, a list of identifiers, or a list of objects. EnumKeyword and StringListKeyword call this.
func ValueKeyword(opts ...SqlClauseOption) SqlClause {
	return newClause(SqlKindKeyword, func(c *SqlClause) {
		c.ValueKeyword = true
	}, opts)
}

// EnumKeyword is an enum value written as a bare keyword, such as a driver name before its settings.
// The enum is the one of the attribute, or the EnumOf option. Pass NoQuotes or SingleQuotes, and Required when it is mandatory.
func EnumKeyword(opts ...SqlClauseOption) SqlClause {
	return ValueKeyword(opts...)
}

// IdentifierListKeyword is a list of identifiers written with no name, in parentheses: ('a', 'b').
// The attribute is a list or set of identifiers.
func IdentifierListKeyword(opts ...SqlClauseOption) SqlClause {
	return ValueKeyword(append([]SqlClauseOption{Parentheses()}, opts...)...)
}

// StringListKeyword is a list of strings written as a keyword, such as CLUSTER BY (a, b) or EXISTS ( <condition> ).
// Sql is the text before the list. Parentheses() wraps the list, and NoComma() joins the items with a space
// instead of a comma. The attribute is a list or set of strings, which are not checked as identifiers.
// The Go field name is FieldName, or the attribute name in camel case. FieldName with empty Sql omits the SQL prefix,
// as in a list of targets with no name.
func StringListKeyword(opts ...SqlClauseOption) SqlClause {
	return ValueKeyword(opts...)
}

// IdentifierKeyword is an identifier keyword.
// idType is the identifier type, without a pointer. Pass Sql to set the clause text.
// FieldName sets the Go field name when it should not be derived from the SQL text.
func IdentifierKeyword(idType string, opts ...SqlClauseOption) SqlClause {
	return newClause(SqlKindIdentifier, func(c *SqlClause) {
		c.IdType = idType
	}, opts)
}

// TextKeyword writes the string as a keyword field. DoubleQuotes quotes it, Sql is the text before it, and Required makes
// it mandatory. The Go field name is FieldName, or the attribute name in camel case.
func TextKeyword(opts ...SqlClauseOption) SqlClause {
	return newClause(SqlKindKeyword, func(c *SqlClause) {
		c.TextValue = true
	}, opts)
}

// PredefinedType is a field of Go type goType, which the SDK already has, such as datatypes.DataType or []Column.
// It is a parameter. NoEquals with no Sql prints the value. Sql is the text before it, and Required makes it
// mandatory. The Go field name is FieldName, or the attribute name in camel case.
func PredefinedType(goType string, opts ...SqlClauseOption) SqlClause {
	return newClause(SqlKindPredefined, func(c *SqlClause) {
		c.GoType = goType
	}, opts)
}

// PreexistingStructOf embeds the query struct the generator builds from attr's CREATE statement.
// Parentheses() wraps the struct, NoComma() leaves the commas out, Sql is the text before it,
// Required makes the field a value rather than a pointer. On an AttrList attribute the field is a list of that struct.
// The Go field name is FieldName, or the attribute name in camel case.
// Use PreexistingStructOfUse for the SET or UNSET struct.
func PreexistingStructOf(attr *Attribute, opts ...SqlClauseOption) SqlClause {
	return PreexistingStructOfUse(attr, ClauseCreate, opts...)
}

// PreexistingStructOfUse is PreexistingStructOf for the SET or UNSET struct of attr, such as the masking policy of a column.
func PreexistingStructOfUse(attr *Attribute, use ClauseUse, opts ...SqlClauseOption) SqlClause {
	return newClause(SqlKindPreexistingStruct, func(c *SqlClause) {
		c.StructAttr = attr
		c.StructUse = use
	}, opts)
}

// Clause is the type default plus options.
// On unset the default is a bool keyword, not the create and set parameter.
func Clause(opts ...SqlClauseOption) SqlClause {
	c := SqlClause{Present: true, fromType: true}
	for _, opt := range opts {
		opt(&c)
	}
	return c
}

// EffectiveSqlClause is the clause used for one statement list entry.
// An explicit constructor wins. Clause overlays its options on the type default.
// A zero clause uses that default. Call it for attributes that are in the list.
func (a *Attribute) EffectiveSqlClause(use ClauseUse) SqlClause {
	explicit := a.rawSqlClause(use)
	if explicit.Present && !explicit.fromType {
		return explicit
	}
	base := a.defaultSqlClause(use)
	if !explicit.fromType {
		return base
	}
	return overlaySqlClause(base, explicit)
}

func (a *Attribute) rawSqlClause(use ClauseUse) SqlClause {
	switch use {
	case ClauseCreate:
		return a.CreateSql
	case ClauseSet:
		return a.SetSql
	case ClauseUnset:
		return a.UnsetSql
	default:
		panic(fmt.Sprintf("attribute %q: unknown sql clause", a.Name))
	}
}

func (a *Attribute) defaultSqlClause(use ClauseUse) SqlClause {
	if use == ClauseUnset {
		return BoolKeyword()
	}
	switch a.SdkType() {
	case AttrInt:
		return IntParameter()
	case AttrBool:
		return BoolParameter()
	case AttrString:
		return StringParameter()
	case AttrEnum:
		return EnumParameter()
	case AttrList, AttrSet:
		if item := a.enumListItemName(); item != "" {
			return ListParameter(item)
		}
		return ListParameter("")
	case AttrIdentifier:
		return IdentifierKeyword("")
	default:
		panic(fmt.Sprintf("attribute %q: no default SQL clause for type %q", a.Name, a.Type))
	}
}

// EnumListItemName is the query struct for a list whose element is an enum.
// The struct has one field, Value, a required single-quoted keyword of that enum.
func EnumListItemName(enum *Enum) string {
	if enum == nil || enum.Name == "" {
		panic("enum list item needs an enum name")
	}
	return enum.Name + "ListItem"
}

func (a *Attribute) enumListItemName() string {
	if a.Elem == nil || a.Elem.Type != AttrEnum || a.Elem.Enum == nil || a.Elem.Enum.Name == "" {
		return ""
	}
	return EnumListItemName(a.Elem.Enum)
}

func overlaySqlClause(base, over SqlClause) SqlClause {
	if over.SQL != "" {
		base.SQL = over.SQL
	}
	if over.Quotes != "" {
		base.Quotes = over.Quotes
	}
	if over.Parentheses != "" {
		base.Parentheses = over.Parentheses
	}
	if over.Equals != "" {
		base.Equals = over.Equals
	}
	if over.Required != nil {
		base.Required = over.Required
	}
	if over.ItemStruct != "" {
		base.ItemStruct = over.ItemStruct
	}
	if over.IdType != "" {
		base.IdType = over.IdType
	}
	if over.Field != "" {
		base.Field = over.Field
	}
	if over.StructName != "" {
		base.StructName = over.StructName
	}
	if over.StructAttr != nil {
		base.StructAttr = over.StructAttr
		base.StructUse = over.StructUse
	}
	if over.Enum != nil {
		base.Enum = over.Enum
	}
	if over.AllowEmpty {
		base.AllowEmpty = true
	}
	if over.AsParameter {
		base.AsParameter = true
	}
	if over.TextValue {
		base.TextValue = true
	}
	if over.GoType != "" {
		base.GoType = over.GoType
	}
	if over.KeywordShape {
		base.KeywordShape = true
	}
	if over.SharedToOpts {
		base.SharedToOpts = true
	}
	if over.ValueKeyword {
		base.ValueKeyword = true
	}
	if over.Reverse {
		base.Reverse = true
	}
	if over.NoComma {
		base.NoComma = true
	}
	if len(over.Variants) > 0 {
		base.Variants = over.Variants
	}
	if over.Before.Field != "" {
		base.Before = over.Before
	}
	if over.After.Field != "" {
		base.After = over.After
	}
	return base
}

// WrapString is a helper struct for a string attribute. SQLBefore, then the string, then SQLAfter.
// The CREATE field name is the attribute name. SHOW and DESCRIBE stay the plain string.
func WrapString(opts ...SqlClauseOption) SqlClause {
	return newClause(SqlKindWrapString, nil, opts)
}

// SQLBefore sets the static SQL before the wrapped string. field is the unexported Go name. sql is the ddl text.
func SQLBefore(field, sql string) SqlClauseOption {
	return func(c *SqlClause) { c.Before = WrapSQL{Field: field, SQL: sql} }
}

// SQLAfter sets the static SQL after the wrapped string. field is the unexported Go name. sql is the ddl text.
func SQLAfter(field, sql string) SqlClauseOption {
	return func(c *SqlClause) { c.After = WrapSQL{Field: field, SQL: sql} }
}

// ObjectParameter is a nested struct clause. On the Elem object of a list it is the shape of each element: Parentheses()
// puts each element in parentheses. On a SqlOnly object attribute it is a nested struct: Sql is the text before it and
// Parentheses() wraps its fields. The fields are the Children. Fields are joined without commas; Commas() keeps them,
// as in EQUALITY (c1, c2, ANALYZER => 'DEFAULT_ANALYZER').
func ObjectParameter(opts ...SqlClauseOption) SqlClause {
	return newClause(SqlKindObject, func(c *SqlClause) {
		c.NoComma = true
	}, opts)
}

// KeywordShape writes a predefined type as a keyword field, not a parameter. Sql is the text before it and Parentheses()
// wraps it. Use it for a Go type that prints itself, such as []Column or *ForeignKeyOnAction. On PreexistingStructOf and
// ObjectParameter it writes the struct as a keyword field instead of a list, as a column embeds its constraint.
func KeywordShape() SqlClauseOption {
	return func(c *SqlClause) { c.KeywordShape = true }
}

// SharedToOpts marks the struct that the clause's attribute builds as shared. The struct gets a standalone toOpts
// method, and another SDK interface that references the struct calls it. Put it on the attribute's own CREATE, SET, or
// UNSET clause, so every object that embeds the struct gets the same method.
func SharedToOpts() SqlClauseOption {
	return func(c *SqlClause) { c.SharedToOpts = true }
}

// ListOfObjects is a parameter clause for a list or set whose Elem is an object. Sql is the text before the list and
// Parentheses() wraps the whole list. A single block such as IF (EXISTS (...)) is an object clause, not this list.
func ListOfObjects(opts ...SqlClauseOption) SqlClause {
	return newClause(SqlKindParameter, nil, opts)
}

// WithVariants declares the variants of an object. The object holds the Children that no variant refers to, and one
// optional struct per variant. Exactly one variant is set.
func WithVariants(variants ...SqlVariant) SqlClauseOption {
	return func(c *SqlClause) { c.Variants = variants }
}

// Variant is one variant of an object: the attributes it consists of, in SQL order. The struct is named after the key, the
// list attribute, and Params (GCS and storage_location give GCSStorageLocationParams).
func Variant(key string, fields ...*Attribute) SqlVariant {
	return SqlVariant{Key: key, Fields: fields}
}

// EnumOf makes the field an enum parameter of enum, whatever the attribute type is.
func EnumOf(enum *Enum) SqlClauseOption {
	return func(c *SqlClause) { c.Enum = enum }
}

// FieldName sets the Go field name when it should not be derived from the SQL text or the attribute name.
func FieldName(name string) SqlClauseOption {
	return func(c *SqlClause) { c.Field = name }
}

// StructName sets the Go struct name of a nested struct or of the element of a list of objects. Use it when the struct
// already exists and other definitions refer to it, such as ColumnDefaultValue, or when the owner plus the attribute
// name is taken by another struct. Without it the name is the owner plus the attribute name.
func StructName(name string) SqlClauseOption {
	return func(c *SqlClause) { c.StructName = name }
}

// WithCreateSql is a copy of the attribute with another CREATE clause, for the place that needs the same attribute with a
// different shape, such as an enum of another provider. Name, type, and description are not restated.
func WithCreateSql(attr *Attribute, clause SqlClause) Attribute {
	view := *attr
	view.CreateSql = clause
	return view
}

// SqlStructName is the Go struct name of a list of objects or of a nested struct: the object and the attribute,
// ExternalVolume and storage_location give ExternalVolumeStorageLocation. The StructName option of the CREATE clause keeps
// a name that already exists.
func (a Attribute) SqlStructName(owner string) string {
	if a.CreateSql.Kind != SqlKindPreexistingStruct && a.CreateSql.StructName != "" {
		return a.CreateSql.StructName
	}
	return owner + genhelpers.SnakeCaseToCamel(a.Name)
}

// SqlStructNameFor is the nested struct name for one statement projection.
// CREATE is SqlStructName. SET and UNSET use FieldName on that clause, so Table aggregation_policy SET is TableSetAggregationPolicy.
func (a Attribute) SqlStructNameFor(owner string, use ClauseUse) string {
	if use == ClauseCreate {
		return a.SqlStructName(owner)
	}
	clause := a.rawSqlClause(use)
	if clause.Field == "" {
		panic(fmt.Sprintf("attribute %q: %s nested struct needs FieldName", a.Name, clauseUseName(use)))
	}
	return owner + clause.Field
}

func clauseUseName(use ClauseUse) string {
	switch use {
	case ClauseCreate:
		return "CREATE"
	case ClauseSet:
		return "SET"
	case ClauseUnset:
		return "UNSET"
	default:
		return "sql"
	}
}

// SqlVariantStructName is the Go struct name of a variant of a list of objects: GCS and storage_location give
// GCSStorageLocationParams.
func (a Attribute) SqlVariantStructName(key string) string {
	return key + genhelpers.SnakeCaseToCamel(a.Name) + "Params"
}

// NestedFields are the Terraform fields of a block: the Children of the Elem object of a list or set, or the Children of
// an object, without the SqlOnly ones. A SqlOnly child is fixed text of the SQL struct, see NestedSqlFields.
func (a Attribute) NestedFields() []Attribute {
	return collections.Filter(a.NestedSqlFields(), func(child Attribute) bool { return !child.SqlOnly })
}

// NestedSqlFields are all the fields of the SQL struct of a block, in SQL order: NestedFields and the SqlOnly children, which
// are the fixed text of the struct (a static TYPE = OAUTH). Only SDK SQL generation reads them.
func (a Attribute) NestedSqlFields() []Attribute {
	switch {
	case a.IsObjectList():
		return a.Elem.Children
	case a.Type == AttrObject:
		return a.Children
	default:
		return nil
	}
}

// NestedSqlFieldsFor are the NestedSqlFields that belong to one statement projection.
// CREATE includes a child with CreateSql, or with no Create, Set, or Unset clause (the type default).
// SET includes only SetSql. UNSET includes only UnsetSql. There is no inherit from CREATE into SET.
func (a Attribute) NestedSqlFieldsFor(use ClauseUse) []Attribute {
	return collections.Filter(a.NestedSqlFields(), func(child Attribute) bool {
		return child.inSqlProjection(use)
	})
}

func (a Attribute) inSqlProjection(use ClauseUse) bool {
	create, set, unset := a.CreateSql.Present, a.SetSql.Present, a.UnsetSql.Present
	none := !create && !set && !unset
	switch use {
	case ClauseCreate:
		return create || none
	case ClauseSet:
		return set
	case ClauseUnset:
		return unset
	default:
		panic(fmt.Sprintf("attribute %q: unknown sql clause", a.Name))
	}
}

// ValidationCandidatesFor are the Children that a Validation of the object can name in one statement projection: the
// fields of the SQL struct that are not a fixed text, not tags, and not Required, in Children order. A CREATE child with
// no explicit clause uses the type default.
func (a Attribute) ValidationCandidatesFor(use ClauseUse) []Attribute {
	return collections.Filter(a.NestedSqlFieldsFor(use), func(child Attribute) bool {
		if child.Required {
			return false
		}
		clause := child.rawSqlClause(use)
		if use == ClauseCreate && !clause.Present {
			return true
		}
		return clause.Kind != SqlKindStatic && !child.IsTags()
	})
}

// ValidationFieldsFor are the Children of one Validation of the object in one statement projection, in Children order.
// A Validation with no Fields covers every candidate.
func (a Attribute) ValidationFieldsFor(v Validation, use ClauseUse) []Attribute {
	candidates := a.ValidationCandidatesFor(use)
	if len(v.Fields) == 0 {
		return candidates
	}
	return collections.Filter(candidates, func(child Attribute) bool { return v.Names(child.Name) })
}

// IsObjectList reports whether the attribute is a list or set whose elements are objects.
func (a Attribute) IsObjectList() bool {
	return (a.Type == AttrList || a.Type == AttrSet) && a.Elem != nil && a.Elem.Type == AttrObject
}

// IsSingleBlock reports whether the attribute is one nested object.
func (a Attribute) IsSingleBlock() bool {
	return a.Type == AttrObject
}

// AllowEmpty makes a string parameter take an empty string: the SDK field is StringAllowEmpty, not string.
// That type quotes its value itself, so the clause has no quote tag.
func AllowEmpty() SqlClauseOption {
	return func(c *SqlClause) {
		c.AllowEmpty = true
		c.Quotes = ""
	}
}

// AsParameter writes an object clause as a parameter: `NAME = (fields)` with the field tagged parameter, and Sql is the name
// without the equals sign.
func AsParameter() SqlClauseOption {
	return func(c *SqlClause) { c.AsParameter = true }
}

func Sql(text string) SqlClauseOption {
	return func(c *SqlClause) { c.SQL = text }
}

func NoQuotes() SqlClauseOption {
	return func(c *SqlClause) { c.Quotes = SqlQuotesNo }
}

func DoubleQuotes() SqlClauseOption {
	return func(c *SqlClause) { c.Quotes = SqlQuotesDouble }
}

// DoubleDollarQuotes writes a string parameter between $$ with no space, so the first line of a multi-line value starts
// right after the opening $$ (AS $$value$$).
func DoubleDollarQuotes() SqlClauseOption {
	return func(c *SqlClause) { c.Quotes = SqlQuotesDoubleDollar }
}

func SingleQuotes() SqlClauseOption {
	return func(c *SqlClause) { c.Quotes = SqlQuotesSingle }
}

func Parentheses() SqlClauseOption {
	return func(c *SqlClause) { c.Parentheses = SqlParensYes }
}

func NoParentheses() SqlClauseOption {
	return func(c *SqlClause) { c.Parentheses = SqlParensNo }
}

// MustParentheses keeps an empty list in the statement as NAME = ().
// Parentheses() omits an empty list.
func MustParentheses() SqlClauseOption {
	return func(c *SqlClause) { c.Parentheses = SqlParensMust }
}

// NoComma leaves the commas out between the elements of a nested struct.
func NoComma() SqlClauseOption {
	return func(c *SqlClause) { c.NoComma = true }
}

func Equals() SqlClauseOption {
	return func(c *SqlClause) { c.Equals = SqlEqualsYes }
}

func NoEquals() SqlClauseOption {
	return func(c *SqlClause) { c.Equals = SqlEqualsNo }
}

// ArrowEquals writes => between the name and the value, as in ANALYZER => 'DEFAULT_ANALYZER'.
func ArrowEquals() SqlClauseOption {
	return func(c *SqlClause) { c.Equals = SqlEqualsArrow }
}

// Commas keeps commas between the fields of a nested object. ObjectParameter sets NoComma; this clears it.
func Commas() SqlClauseOption {
	return func(c *SqlClause) { c.NoComma = false }
}

// Reverse prints a list parameter's values before its SQL text.
// ADD "db1" TO ALLOWED_DATABASES is Reverse() with SQL text TO ALLOWED_DATABASES.
// The Go field name still comes from that text unless FieldName is set.
func Reverse() SqlClauseOption {
	return func(c *SqlClause) { c.Reverse = true }
}

func Required() SqlClauseOption {
	return func(c *SqlClause) { c.Required = new(true) }
}

func Optional() SqlClauseOption {
	return func(c *SqlClause) { c.Required = new(false) }
}

func newClause(kind SqlKind, defaults func(*SqlClause), opts []SqlClauseOption) SqlClause {
	c := SqlClause{Present: true, Kind: kind}
	if defaults != nil {
		defaults(&c)
	}
	for _, opt := range opts {
		opt(&c)
	}
	return c
}
