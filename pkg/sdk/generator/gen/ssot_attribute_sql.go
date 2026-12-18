package gen

import (
	"fmt"
	"strings"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/genhelpers"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/ssot"
)

// attributeSqlStatement selects CreateSql, SetSql, or UnsetSql.
type attributeSqlStatement int

const (
	attributeSqlCreate attributeSqlStatement = iota
	attributeSqlSet
	attributeSqlUnset
)

// appendSqlSequence adds list in slice order.
// Tags emits optional TAG on CREATE. SET and UNSET reject tags.
// Parameters spreads params: WithParameters on CREATE and SET, WithParametersUnset on UNSET.
func (v *QueryStruct) appendSqlSequence(list []*ssot.Attribute, statement attributeSqlStatement) *QueryStruct {
	return v.appendSqlSequenceParams(list, statement, nil)
}

func (v *QueryStruct) appendSqlSequenceParams(list []*ssot.Attribute, statement attributeSqlStatement, params []ssot.ParameterDef) *QueryStruct {
	sawParameters := false
	for _, field := range list {
		if field == nil {
			panic(fmt.Sprintf("%s field is empty", statementName(statement)))
		}
		if field.IsTags() {
			if statement != attributeSqlCreate {
				panic(fmt.Sprintf("%s list contains tags", statementName(statement)))
			}
			v = v.OptionalTags()
			continue
		}
		if field.IsParameters() {
			if sawParameters {
				panic(fmt.Sprintf("%s list contains parameters twice", statementName(statement)))
			}
			sawParameters = true
			switch statement {
			case attributeSqlCreate, attributeSqlSet:
				v = v.WithParameters(params...)
			case attributeSqlUnset:
				v = v.WithParametersUnset(params...)
			default:
				panic(fmt.Sprintf("%s list contains parameters", statementName(statement)))
			}
			continue
		}
		clause := attributeClause(*field, statement)
		if !clause.Present {
			panic(fmt.Sprintf("attribute %q has no %s clause", field.Name, statementName(statement)))
		}
		v = v.appendAttributeClause(*field, clause, statement)
	}
	return v
}

func statementName(statement attributeSqlStatement) string {
	switch statement {
	case attributeSqlCreate:
		return "CREATE"
	case attributeSqlSet:
		return "SET"
	case attributeSqlUnset:
		return "UNSET"
	default:
		return "sql"
	}
}

func attributeClause(attr ssot.Attribute, statement attributeSqlStatement) ssot.SqlClause {
	switch statement {
	case attributeSqlCreate:
		return attr.EffectiveSqlClause(ssot.ClauseCreate)
	case attributeSqlSet:
		return attr.EffectiveSqlClause(ssot.ClauseSet)
	case attributeSqlUnset:
		return attr.EffectiveSqlClause(ssot.ClauseUnset)
	default:
		panic(fmt.Sprintf("attribute %q: unknown sql statement", attr.Name))
	}
}

func (v *QueryStruct) appendAttributeClause(attr ssot.Attribute, clause ssot.SqlClause, statement attributeSqlStatement) *QueryStruct {
	if attr.IsFixed() && statement == attributeSqlCreate && clause.Kind == ssot.SqlKindParameter {
		return v.appendFixedValueClause(attr, clause)
	}
	switch clause.Kind {
	case ssot.SqlKindParameter:
		return v.appendParameterClause(attr, clause, clauseRequired(attr, clause, statement))
	case ssot.SqlKindKeyword:
		return v.appendKeywordClause(attr, clause, clauseRequired(attr, clause, statement))
	case ssot.SqlKindIdentifier:
		return v.appendIdentifierClause(attr, clause, clauseRequired(attr, clause, statement))
	case ssot.SqlKindStatic:
		return v.appendStaticClause(attr, clause)
	case ssot.SqlKindPreexistingStruct:
		return v.appendPreexistingStructClause(attr, clause, clauseRequired(attr, clause, statement))
	case ssot.SqlKindPredefined:
		return v.appendPredefinedClause(attr, clause, clauseRequired(attr, clause, statement))
	case ssot.SqlKindObject:
		return v.appendObjectClause(attr, clause, clauseRequired(attr, clause, statement))
	case ssot.SqlKindWrapString:
		return v.appendWrapStringClause(attr, clause, clauseRequired(attr, clause, statement))
	default:
		panic(fmt.Sprintf("attribute %q: sql kind %q", attr.Name, clause.Kind))
	}
}

// appendFixedValueClause emits the constant, such as WAREHOUSE_TYPE = 'ADAPTIVE', with no config field.
func (v *QueryStruct) appendFixedValueClause(attr ssot.Attribute, clause ssot.SqlClause) *QueryStruct {
	name := clauseGoFieldName(attr, clause)
	if clause.Field == "" {
		name = strings.ToLower(name[:1]) + name[1:]
	}
	return v.SQLWithCustomFieldName(name, attr.FixedSQL(clause))
}

func (v *QueryStruct) appendStaticClause(attr ssot.Attribute, clause ssot.SqlClause) *QueryStruct {
	if clause.Field == "" || clause.SQL == "" {
		panic(fmt.Sprintf("attribute %q: static clause needs a field name and SQL", attr.Name))
	}
	return v.SQLWithCustomFieldName(clause.Field, clause.SQL)
}

// appendPreexistingStructClause embeds the struct of the clause, built from the attribute that StructAttr names.
func (v *QueryStruct) appendPreexistingStructClause(attr ssot.Attribute, clause ssot.SqlClause, required bool) *QueryStruct {
	nested := v.preexistingStruct(attr, clause)
	transformer := structFieldTransformer(clause, required)
	name := clauseGoFieldName(attr, clause)
	switch {
	case attr.Type == ssot.AttrList:
		v = v.ListQueryStructField(name, nested, transformer)
	case required:
		v = v.QueryStructField(name, nested, transformer)
	default:
		v = v.OptionalQueryStructField(name, nested, transformer)
	}
	return v
}

// preexistingStruct is the query struct of a preexisting clause: built from StructAttr in the statement of StructUse.
// A helper whose name is that generated struct name is reused. A shared struct is built too: its fields keep the DTO
// complete, and the statement only calls its toOpts.
func (v *QueryStruct) preexistingStruct(attr ssot.Attribute, clause ssot.SqlClause) *QueryStruct {
	if clause.StructAttr == nil {
		panic(fmt.Sprintf("attribute %q: preexisting struct clause has no attribute", attr.Name))
	}
	if supplied, ok := v.suppliedStructs[clause.StructAttr.SqlStructNameFor(v.owner, clause.StructUse)]; ok {
		return supplied
	}
	return queryStructFromObjectSupplied(v.owner, *clause.StructAttr, clause.StructUse, v.suppliedStructs)
}

// appendPredefinedClause adds a field of a Go type the SDK already has.
func (v *QueryStruct) appendPredefinedClause(attr ssot.Attribute, clause ssot.SqlClause, required bool) *QueryStruct {
	if clause.GoType == "" {
		panic(fmt.Sprintf("attribute %q: predefined type clause has no Go type", attr.Name))
	}
	name := clauseGoFieldName(attr, clause)
	if clause.KeywordShape {
		return v.PredefinedQueryStructField(name, clause.GoType, keywordShapeOptions(clause, required))
	}
	if clause.NoComma {
		return v.PredefinedQueryStructField(name, clause.GoType, listOptionsFromClause(clause, required))
	}
	opts := parameterOptionsFromClause(clause, required)
	if clause.SQL != "" {
		opts = opts.SQL(clause.SQL)
	}
	return v.PredefinedQueryStructField(name, clause.GoType, opts)
}

// clauseGoFieldName is the Go field name of a clause: Field, or the attribute name in camel case.
func clauseGoFieldName(attr ssot.Attribute, clause ssot.SqlClause) string {
	if clause.Field != "" {
		return clause.Field
	}
	return genhelpers.SnakeCaseToCamel(attr.Name)
}

// clauseRequired is Attribute.Required on create when the clause leaves Required nil.
// Set and unset treat that nil as optional. An explicit Required or Optional wins.
func clauseRequired(attr ssot.Attribute, clause ssot.SqlClause, statement attributeSqlStatement) bool {
	if clause.Required != nil {
		return *clause.Required
	}
	if statement == attributeSqlCreate {
		return attr.Required
	}
	return false
}

func (v *QueryStruct) appendParameterClause(attr ssot.Attribute, clause ssot.SqlClause, required bool) *QueryStruct {
	sql := clause.SQLText(attr)
	opts := parameterOptionsFromClause(clause, required)
	// scalar adds a scalar parameter. FieldName replaces the name derived from the SQL text.
	scalar := func(kind string) *QueryStruct {
		if clause.Field != "" {
			return v.AssignmentWithFieldName(sql, kind, opts, clause.Field)
		}
		return v.Assignment(sql, kind, opts)
	}
	pointer := func(kind string) string {
		if required {
			return kind
		}
		return "*" + kind
	}
	attrType := attr.SdkType()
	enum := attr.ColumnEnum()
	if clause.Enum != nil {
		// The clause makes the attribute an enum parameter, such as a string that is a provider-specific enum.
		attrType, enum = ssot.AttrEnum, clause.Enum
	}
	if attrType == ssot.AttrIdentifier {
		// An identifier with a parameter clause is quoted text.
		attrType = ssot.AttrString
	}
	switch attrType {
	case ssot.AttrInt:
		return scalar(pointer("int"))
	case ssot.AttrBool:
		return scalar(pointer("bool"))
	case ssot.AttrString:
		if clause.AllowEmpty {
			return scalar(pointer("StringAllowEmpty"))
		}
		return scalar(pointer("string"))
	case ssot.AttrEnum:
		if enum == nil || enum.Name == "" {
			panic(fmt.Sprintf("attribute %q: enum parameter has no Enum", attr.Name))
		}
		if required {
			return scalar(enum.Kind())
		}
		return scalar(enum.KindPtr())
	case ssot.AttrList, ssot.AttrSet:
		if attr.IsObjectList() {
			return v.appendObjectList(attr, clause, required)
		}
		item := clause.ItemStruct
		if item == "" && attr.Elem != nil && attr.Elem.Type == ssot.AttrIdentifier {
			item = attr.Elem.IdentifierType
		}
		if item == "" && attr.IsStringCollection() {
			// A list of strings is a []string, with each item in single quotes unless the clause says otherwise.
			item = "string"
			if clause.Quotes == "" {
				opts = opts.SingleQuotes()
			}
		}
		if item == "" {
			panic(fmt.Sprintf("attribute %q: list parameter has no item struct", attr.Name))
		}
		// FieldName separates the Go name from the SQL text. Empty SQL then stays empty, as on a nested struct.
		name := sqlToFieldName(sql, true)
		prefix := sql
		if clause.Field != "" {
			name = clause.Field
			prefix = clause.SQL
			v = v.ListAssignmentWithFieldName(prefix, item, opts, clause.Field)
		} else {
			v = v.ListAssignment(prefix, item, opts)
		}
		if required && attr.Elem != nil && attr.Elem.Type == ssot.AttrIdentifier {
			v = v.WithValidation(AtLeastOneValueSet, name)
		} else if required {
			v = v.WithValidation(ValidateValueSet, name)
		}
		// ValidIdentifier works only on a list of identifiers, not on a list of strings or on item structs.
		if attr.Elem != nil && attr.Elem.Type == ssot.AttrIdentifier && item == attr.Elem.IdentifierType {
			v = v.WithValidation(ValidIdentifier, name)
		}
		return v
	default:
		panic(fmt.Sprintf("attribute %q: parameter clause has type %q", attr.Name, attr.Type))
	}
}

func (v *QueryStruct) appendKeywordClause(attr ssot.Attribute, clause ssot.SqlClause, required bool) *QueryStruct {
	if clause.TextValue {
		return v.appendTextKeywordClause(attr, clause, required)
	}
	if clause.ValueKeyword {
		return v.appendValueKeywordClause(attr, clause, required)
	}
	if required {
		panic(fmt.Sprintf("attribute %q: keyword clause is required", attr.Name))
	}
	if clause.Quotes != "" || clause.Parentheses != "" || clause.Equals != "" {
		panic(fmt.Sprintf("attribute %q: keyword clause has parameter tags", attr.Name))
	}
	sql := clause.SQLText(attr)
	name := sqlToFieldName(sql, true)
	if clause.Field != "" {
		name = clause.Field
	}
	return v.OptionalSQLWithCustomFieldName(name, sql)
}

// appendTextKeywordClause adds a string written as a keyword, such as a double-quoted column name.
func (v *QueryStruct) appendTextKeywordClause(attr ssot.Attribute, clause ssot.SqlClause, required bool) *QueryStruct {
	name := clauseGoFieldName(attr, clause)
	opts := KeywordOptions()
	if clause.SQL != "" {
		opts = opts.SQL(clause.SQL)
	}
	switch clause.Quotes {
	case "":
	case ssot.SqlQuotesSingle:
		opts = opts.SingleQuotes()
	case ssot.SqlQuotesDouble:
		opts = opts.DoubleQuotes()
	case ssot.SqlQuotesNo:
		opts = opts.NoQuotes()
	default:
		panic(fmt.Sprintf("sql clause quotes %q", clause.Quotes))
	}
	if clause.Parentheses == ssot.SqlParensYes {
		opts = opts.Parentheses()
	}
	if required {
		return v.Text(name, opts.Required())
	}
	return v.OptionalText(name, opts)
}

// appendValueKeywordClause adds the value of the attribute written as a bare keyword: an enum, or a list of identifiers.
// The field name is the clause Field, or the attribute name.
func (v *QueryStruct) appendValueKeywordClause(attr ssot.Attribute, clause ssot.SqlClause, required bool) *QueryStruct {
	if (attr.Type == ssot.AttrList || attr.Type == ssot.AttrSet) && attr.Elem != nil && attr.Elem.Type == ssot.AttrIdentifier {
		return v.appendIdentifierListKeywordClause(attr, clause)
	}
	if (attr.Type == ssot.AttrList || attr.Type == ssot.AttrSet) && attr.Elem != nil && attr.Elem.Type == ssot.AttrString {
		return v.appendStringListKeywordClause(attr, clause, required)
	}
	if attr.IsObjectList() {
		return v.appendObjectListKeywordClause(attr, clause, required)
	}
	if attr.Type == ssot.AttrString && clause.Quotes == "" && clause.Parentheses == "" && clause.Equals == "" && clause.Enum == nil {
		return v.appendStringKeywordClause(attr, clause, required)
	}
	enum := clause.Enum
	if enum == nil {
		enum = attr.ColumnEnum()
	}
	if enum == nil || enum.Name == "" {
		panic(fmt.Sprintf("attribute %q: enum keyword has no Enum", attr.Name))
	}
	if clause.Parentheses != "" || clause.Equals != "" {
		panic(fmt.Sprintf("attribute %q: enum keyword has parentheses or equals", attr.Name))
	}
	name := clauseGoFieldName(attr, clause)
	opts := KeywordOptions()
	switch clause.Quotes {
	case "":
	case ssot.SqlQuotesSingle:
		opts = opts.SingleQuotes()
	case ssot.SqlQuotesNo:
		opts = opts.NoQuotes()
	default:
		panic(fmt.Sprintf("sql clause quotes %q", clause.Quotes))
	}
	if required {
		return v.Enum(name, enum, opts.Required())
	}
	return v.OptionalEnum(name, enum, opts)
}

// appendStringListKeywordClause adds a keyword field of []string, such as CLUSTER BY (a, b) or EXISTS ( <condition> ).
func (v *QueryStruct) appendStringListKeywordClause(attr ssot.Attribute, clause ssot.SqlClause, required bool) *QueryStruct {
	if clause.Quotes != "" || clause.Equals != "" {
		panic(fmt.Sprintf("attribute %q: string list keyword has quotes or equals", attr.Name))
	}
	opts := keywordOptionsFromValueClause(attr, clause, required)
	if clause.Parentheses == ssot.SqlParensYes {
		opts = opts.Parentheses()
	}
	if clause.NoComma {
		opts = opts.NoComma()
	}
	v.fields = append(v.fields, NewField(clauseGoFieldName(attr, clause), KindOfSlice("string"), Tags().Keyword(), opts))
	return v
}

func (v *QueryStruct) appendObjectListKeywordClause(attr ssot.Attribute, clause ssot.SqlClause, required bool) *QueryStruct {
	if clause.Quotes != "" || clause.Equals != "" {
		panic(fmt.Sprintf("attribute %q: object list keyword has quotes or equals", attr.Name))
	}
	return v.ListQueryStructField(clauseGoFieldName(attr, clause), queryStructFromObjectList(v.owner, attr), keywordOptionsFromValueClause(attr, clause, required))
}

func keywordOptionsFromValueClause(attr ssot.Attribute, clause ssot.SqlClause, required bool) *KeywordTransformer {
	opts := KeywordOptions()
	if clause.SQL != "" {
		opts = opts.SQL(clause.SQL)
	} else if clause.Field == "" {
		opts = opts.SQL(clause.SQLText(attr))
	}
	if required {
		opts = opts.Required()
	}
	return opts
}

func (v *QueryStruct) appendStringKeywordClause(attr ssot.Attribute, clause ssot.SqlClause, required bool) *QueryStruct {
	if clause.Quotes != "" || clause.Parentheses != "" || clause.Equals != "" {
		panic(fmt.Sprintf("attribute %q: string keyword has parameter tags", attr.Name))
	}
	opts := KeywordOptions()
	if clause.SQL != "" {
		opts = opts.SQL(clause.SQL)
	}
	name := clauseGoFieldName(attr, clause)
	if required {
		return v.Text(name, opts.Required())
	}
	return v.OptionalText(name, opts)
}

func (v *QueryStruct) appendIdentifierListKeywordClause(attr ssot.Attribute, clause ssot.SqlClause) *QueryStruct {
	name := clauseGoFieldName(attr, clause)
	opts := KeywordOptions()
	if clause.Parentheses == ssot.SqlParensYes {
		opts = opts.Parentheses()
	}
	return v.UnnamedList(name, attr.Elem.IdentifierType, opts).WithValidation(ValidIdentifier, name)
}

func (v *QueryStruct) appendIdentifierClause(attr ssot.Attribute, clause ssot.SqlClause, required bool) *QueryStruct {
	if clause.IdType == "" {
		panic(fmt.Sprintf("attribute %q: identifier clause has no IdType", attr.Name))
	}
	if clause.Parentheses != "" {
		panic(fmt.Sprintf("attribute %q: identifier clause has parentheses", attr.Name))
	}
	sql := clause.SQLText(attr)
	opts := identifierOptionsFromClause(clause, required).SQL(sql)
	name := sqlToFieldName(sql, true)
	if clause.Field != "" {
		name = clause.Field
	}
	if required {
		v = v.Identifier(name, clause.IdType, opts)
		return v.WithValidation(ValidIdentifier, name)
	}
	return v.OptionalIdentifier(name, clause.IdType, opts).WithValidation(ValidIdentifierIfSet, name)
}

// keywordShapeOptions writes a field as a keyword: Sql is the text before it and Parentheses() wraps it.
func keywordShapeOptions(clause ssot.SqlClause, required bool) *KeywordTransformer {
	opts := KeywordOptions()
	if clause.SQL != "" {
		opts = opts.SQL(clause.SQL)
	}
	if clause.Parentheses == ssot.SqlParensYes {
		opts = opts.Parentheses()
	}
	if required {
		opts = opts.Required()
	}
	return opts
}

// structFieldTransformer is the shape of a nested struct field: a keyword with KeywordShape, or a list.
func structFieldTransformer(clause ssot.SqlClause, required bool) FieldTransformer {
	if clause.KeywordShape {
		return keywordShapeOptions(clause, required)
	}
	return listOptionsFromClause(clause, required)
}

func listOptionsFromClause(clause ssot.SqlClause, required bool) *ListTransformer {
	opts := ListOptions()
	switch clause.Parentheses {
	case ssot.SqlParensYes:
		opts = opts.Parentheses()
	case ssot.SqlParensMust:
		opts = opts.MustParentheses()
	}
	if clause.NoComma {
		opts = opts.NoComma()
	}
	if clause.SQL != "" {
		opts = opts.SQL(clause.SQL)
	}
	if required {
		opts = opts.Required()
	}
	return opts
}

func parameterOptionsFromClause(clause ssot.SqlClause, required bool) *ParameterTransformer {
	opts := ParameterOptions()
	switch clause.Quotes {
	case "":
	case ssot.SqlQuotesSingle:
		opts = opts.SingleQuotes()
	case ssot.SqlQuotesDouble:
		opts = opts.DoubleQuotes()
	case ssot.SqlQuotesNo:
		opts = opts.NoQuotes()
	case ssot.SqlQuotesDoubleDollar:
		opts = opts.DoubleDollarQuotes()
	default:
		panic(fmt.Sprintf("sql clause quotes %q", clause.Quotes))
	}
	switch clause.Parentheses {
	case "":
	case ssot.SqlParensYes:
		opts = opts.Parentheses()
	case ssot.SqlParensNo:
		opts = opts.NoParentheses()
	case ssot.SqlParensMust:
		opts = opts.MustParentheses()
	default:
		panic(fmt.Sprintf("sql clause parentheses %q", clause.Parentheses))
	}
	switch clause.Equals {
	case "":
	case ssot.SqlEqualsNo:
		opts = opts.NoEquals()
	case ssot.SqlEqualsArrow:
		opts = opts.ArrowEquals()
	default:
		panic(fmt.Sprintf("sql clause equals %q", clause.Equals))
	}
	if clause.Reverse {
		opts = opts.Reverse()
	}
	if required {
		opts = opts.Required()
	}
	return opts
}

func identifierOptionsFromClause(clause ssot.SqlClause, required bool) *IdentifierTransformer {
	opts := IdentifierOptions()
	switch clause.Quotes {
	case "":
	case ssot.SqlQuotesSingle:
		opts = opts.SingleQuotes()
	default:
		panic(fmt.Sprintf("identifier clause quotes %q", clause.Quotes))
	}
	switch clause.Equals {
	case "":
	case ssot.SqlEqualsYes:
		opts = opts.Equals()
	case ssot.SqlEqualsNo:
		opts = opts.NoEquals()
	default:
		panic(fmt.Sprintf("identifier clause equals %q", clause.Equals))
	}
	if required {
		opts = opts.Required()
	}
	return opts
}

// clauseFieldName is the Go field name that the attribute's clause gets in the statement struct.
func clauseFieldName(attr ssot.Attribute, statement attributeSqlStatement) string {
	clause := attributeClause(attr, statement)
	if !clause.Present {
		panic(fmt.Sprintf("attribute %q has no %s clause", attr.Name, statementName(statement)))
	}
	if clause.Kind == ssot.SqlKindPreexistingStruct || clause.Kind == ssot.SqlKindObject || clause.Kind == ssot.SqlKindWrapString {
		// The struct itself is not needed for the name. A preexisting struct is not known here, and a nested one is not built.
		return clauseGoFieldName(attr, clause)
	}
	fields := NewQueryStruct("scratch").appendAttributeClause(attr, clause, statement).fields
	if len(fields) == 0 {
		panic(fmt.Sprintf("attribute %q adds no field", attr.Name))
	}
	return fields[0].Name
}
