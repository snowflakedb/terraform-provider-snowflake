package sdk

import (
	"fmt"
	"reflect"
	"testing"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk/datatypes"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type unexportedTestHelper struct {
	static bool `ddl:"static" sql:"EXAMPLE_STATIC"`
}

func mustClauseString(t *testing.T, c sqlClause) string {
	t.Helper()
	s, err := c.String()
	require.NoError(t, err)
	return s
}

func TestBuilder_parseField(t *testing.T) {
	t.Run("test boolean keyword", func(t *testing.T) {
		s := struct {
			BooleanKeyword *bool `ddl:"keyword" sql:"EXAMPLE_KEYWORD"`
		}{
			BooleanKeyword: Bool(true),
		}
		val := reflect.ValueOf(s)
		typ := val.Type()
		value := val.FieldByName("BooleanKeyword")
		field, ok := typ.FieldByName("BooleanKeyword")
		require.True(t, ok)
		clause, err := builder.parseField(field, value)
		require.NoError(t, err)
		assert.Equal(t, "EXAMPLE_KEYWORD", mustClauseString(t, clause))
	})

	t.Run("test boolean keyword with false value", func(t *testing.T) {
		s := struct {
			BooleanKeyword *bool `ddl:"keyword" sql:"EXAMPLE_KEYWORD"`
		}{
			BooleanKeyword: Bool(false),
		}
		val := reflect.ValueOf(s)
		typ := val.Type()
		value := val.FieldByName("BooleanKeyword")
		field, ok := typ.FieldByName("BooleanKeyword")
		require.True(t, ok)
		clause, err := builder.parseField(field, value)
		require.NoError(t, err)
		assert.Nil(t, clause)
	})

	t.Run("test boolean keyword with nil value", func(t *testing.T) {
		s := struct {
			BooleanKeyword *bool `ddl:"keyword" sql:"EXAMPLE_KEYWORD"`
		}{}
		val := reflect.ValueOf(s)
		typ := val.Type()
		value := val.FieldByName("BooleanKeyword")
		field, ok := typ.FieldByName("BooleanKeyword")
		require.True(t, ok)
		clause, err := builder.parseField(field, value)
		require.NoError(t, err)
		assert.Nil(t, clause)
	})

	t.Run("test string keyword with value", func(t *testing.T) {
		s := struct {
			StringKeyword *string `ddl:"keyword"`
		}{
			StringKeyword: String("example"),
		}
		val := reflect.ValueOf(s)
		typ := val.Type()
		value := val.FieldByName("StringKeyword")
		field, ok := typ.FieldByName("StringKeyword")
		require.True(t, ok)
		clause, err := builder.parseField(field, value)
		require.NoError(t, err)
		assert.Equal(t, "example", mustClauseString(t, clause))
	})

	t.Run("test string keyword with nil value", func(t *testing.T) {
		s := struct {
			StringKeyword *string `ddl:"keyword" `
		}{}
		val := reflect.ValueOf(s)
		typ := val.Type()
		value := val.FieldByName("StringKeyword")
		field, ok := typ.FieldByName("StringKeyword")
		require.True(t, ok)
		clause, err := builder.parseField(field, value)
		require.NoError(t, err)
		assert.Nil(t, clause)
	})

	t.Run("test string keyword with double quotes", func(t *testing.T) {
		s := struct {
			StringKeyword *string `ddl:"keyword,double_quotes"`
		}{
			StringKeyword: String("example"),
		}
		val := reflect.ValueOf(s)
		typ := val.Type()
		value := val.FieldByName("StringKeyword")
		field, ok := typ.FieldByName("StringKeyword")
		require.True(t, ok)
		clause, err := builder.parseField(field, value)
		require.NoError(t, err)
		assert.Equal(t, `"example"`, mustClauseString(t, clause))
	})

	t.Run("test string keyword with single quotes", func(t *testing.T) {
		s := struct {
			StringKeyword *string `ddl:"keyword,single_quotes"`
		}{
			StringKeyword: String("example"),
		}
		val := reflect.ValueOf(s)
		typ := val.Type()
		value := val.FieldByName("StringKeyword")
		field, ok := typ.FieldByName("StringKeyword")
		require.True(t, ok)
		clause, err := builder.parseField(field, value)
		require.NoError(t, err)
		assert.Equal(t, `'example'`, mustClauseString(t, clause))
	})

	t.Run("test string keyword with double dollar quotes", func(t *testing.T) {
		s := struct {
			StringKeyword *string `ddl:"keyword,double_dollar_quotes"`
		}{
			StringKeyword: String("example"),
		}
		val := reflect.ValueOf(s)
		typ := val.Type()
		value := val.FieldByName("StringKeyword")
		field, ok := typ.FieldByName("StringKeyword")
		require.True(t, ok)
		clause, err := builder.parseField(field, value)
		require.NoError(t, err)
		assert.Equal(t, `$$example$$`, mustClauseString(t, clause))
	})

	t.Run("test static with value", func(t *testing.T) {
		s := struct {
			Static *bool `ddl:"static" sql:"EXAMPLE_STATIC"`
		}{
			Static: Bool(true),
		}
		val := reflect.ValueOf(s)
		typ := val.Type()
		value := val.FieldByName("Static")
		field, ok := typ.FieldByName("Static")
		require.True(t, ok)
		clause, err := builder.parseField(field, value)
		require.NoError(t, err)
		assert.Equal(t, "EXAMPLE_STATIC", mustClauseString(t, clause))
	})

	t.Run("test static with nil value", func(t *testing.T) {
		s := struct {
			Static *bool `ddl:"static" sql:"EXAMPLE_STATIC"`
		}{}
		val := reflect.ValueOf(s)
		typ := val.Type()
		value := val.FieldByName("Static")
		field, ok := typ.FieldByName("Static")
		require.True(t, ok)
		clause, err := builder.parseField(field, value)
		require.NoError(t, err)
		assert.Equal(t, "EXAMPLE_STATIC", mustClauseString(t, clause))
	})

	t.Run("test parameter with value", func(t *testing.T) {
		s := struct {
			Parameter *string `ddl:"parameter" sql:"EXAMPLE_PARAMETER"`
		}{
			Parameter: String("example"),
		}
		val := reflect.ValueOf(s)
		typ := val.Type()
		value := val.FieldByName("Parameter")
		field, ok := typ.FieldByName("Parameter")
		require.True(t, ok)
		clause, err := builder.parseField(field, value)
		require.NoError(t, err)
		assert.Equal(t, "EXAMPLE_PARAMETER = example", mustClauseString(t, clause))
	})

	t.Run("test parameter with nil value", func(t *testing.T) {
		s := struct {
			Parameter *string `ddl:"parameter" sql:"EXAMPLE_PARAMETER"`
		}{}
		val := reflect.ValueOf(s)
		typ := val.Type()
		value := val.FieldByName("Parameter")
		field, ok := typ.FieldByName("Parameter")
		require.True(t, ok)
		clause, err := builder.parseField(field, value)
		require.NoError(t, err)
		assert.Nil(t, clause)
	})

	t.Run("test parameter with double quotes", func(t *testing.T) {
		s := struct {
			Parameter *string `ddl:"parameter,double_quotes" sql:"EXAMPLE_PARAMETER"`
		}{
			Parameter: String("example"),
		}
		val := reflect.ValueOf(s)
		typ := val.Type()
		value := val.FieldByName("Parameter")
		field, ok := typ.FieldByName("Parameter")
		require.True(t, ok)
		clause, err := builder.parseField(field, value)
		require.NoError(t, err)
		assert.Equal(t, `EXAMPLE_PARAMETER = "example"`, mustClauseString(t, clause))
	})

	t.Run("test parameter with double dollar quotes", func(t *testing.T) {
		s := struct {
			Parameter *string `ddl:"parameter,double_dollar_quotes" sql:"EXAMPLE_PARAMETER"`
		}{
			Parameter: String("example"),
		}
		val := reflect.ValueOf(s)
		typ := val.Type()
		value := val.FieldByName("Parameter")
		field, ok := typ.FieldByName("Parameter")
		require.True(t, ok)
		clause, err := builder.parseField(field, value)
		require.NoError(t, err)
		assert.Equal(t, `EXAMPLE_PARAMETER = $$example$$`, mustClauseString(t, clause))
	})

	t.Run("test parameter with single quotes", func(t *testing.T) {
		s := struct {
			Parameter *string `ddl:"parameter,single_quotes" sql:"EXAMPLE_PARAMETER"`
		}{
			Parameter: String("example"),
		}
		val := reflect.ValueOf(s)
		typ := val.Type()
		value := val.FieldByName("Parameter")
		field, ok := typ.FieldByName("Parameter")
		require.True(t, ok)
		clause, err := builder.parseField(field, value)
		require.NoError(t, err)
		assert.Equal(t, `EXAMPLE_PARAMETER = 'example'`, mustClauseString(t, clause))
	})

	t.Run("test parameter with integer value", func(t *testing.T) {
		s := struct {
			Parameter *int `ddl:"parameter" sql:"EXAMPLE_PARAMETER"`
		}{
			Parameter: Int(1),
		}
		val := reflect.ValueOf(s)
		typ := val.Type()
		value := val.FieldByName("Parameter")
		field, ok := typ.FieldByName("Parameter")
		require.True(t, ok)
		clause, err := builder.parseField(field, value)
		require.NoError(t, err)
		assert.Equal(t, "EXAMPLE_PARAMETER = 1", mustClauseString(t, clause))
	})

	t.Run("test parameter with no db", func(t *testing.T) {
		s := struct {
			Parameter *string `ddl:"parameter"`
		}{
			Parameter: String("example"),
		}
		val := reflect.ValueOf(s)
		typ := val.Type()
		value := val.FieldByName("Parameter")
		field, ok := typ.FieldByName("Parameter")
		require.True(t, ok)
		clause, err := builder.parseField(field, value)
		require.NoError(t, err)
		assert.Equal(t, "= example", mustClauseString(t, clause))
	})

	t.Run("test unexported static value set", func(t *testing.T) {
		s := &unexportedTestHelper{
			static: true,
		}
		val := reflect.ValueOf(s).Elem()
		typ := val.Type()
		value := val.FieldByName("static")
		field, ok := typ.FieldByName("static")
		require.True(t, ok)
		clause, err := builder.parseField(field, value)
		require.NoError(t, err)
		assert.Equal(t, "EXAMPLE_STATIC", mustClauseString(t, clause))
	})

	t.Run("test unexported static value not set", func(t *testing.T) {
		s := &unexportedTestHelper{
			static: false,
		}
		val := reflect.ValueOf(s).Elem()
		typ := val.Type()
		value := val.FieldByName("static")
		field, ok := typ.FieldByName("static")
		require.True(t, ok)
		clause, err := builder.parseField(field, value)
		require.NoError(t, err)
		assert.Equal(t, "EXAMPLE_STATIC", mustClauseString(t, clause))
	})
}

func TestReverseModifier(t *testing.T) {
	t.Run("test reverse modifier", func(t *testing.T) {
		result := Reverse.Modify([]string{"example", "DESC"})
		assert.Equal(t, `DESC example`, result)
	})

	t.Run("test no reverse modifier", func(t *testing.T) {
		result := NoReverse.Modify([]string{"example", "DESC"})
		assert.Equal(t, `example DESC`, result)
	})

	t.Run("test unknown reverse modifier", func(t *testing.T) {
		result := reverseModifier("unknown").Modify([]string{"example", "DESC"})
		assert.Equal(t, `example DESC`, result)
	})
}

func TestEqualsModifier(t *testing.T) {
	t.Run("test equals modifier", func(t *testing.T) {
		result := Equals.Modify("example")
		assert.Equal(t, `example = `, result)
	})

	t.Run("test no equals modifier", func(t *testing.T) {
		result := NoEquals.Modify("example")
		assert.Equal(t, `example `, result)
	})

	t.Run("test unknown equals modifier", func(t *testing.T) {
		result := equalsModifier("unknown").Modify("example")
		assert.Equal(t, `example `, result)
	})
}

func TestParenModifier(t *testing.T) {
	t.Run("test paren modifier", func(t *testing.T) {
		result := Parentheses.Modify("example")
		assert.Equal(t, `(example)`, result)
	})

	t.Run("test no paren modifier", func(t *testing.T) {
		result := NoParentheses.Modify("example")
		assert.Equal(t, `example`, result)
	})

	t.Run("test unknown paren modifier", func(t *testing.T) {
		result := parenModifier("unknown").Modify("example")
		assert.Equal(t, `example`, result)
	})
}

func TestBracketModifier(t *testing.T) {
	t.Run("test bracket modifier", func(t *testing.T) {
		result := Brackets.Modify("example")
		assert.Equal(t, `[example]`, result)
	})

	t.Run("test must bracket modifier", func(t *testing.T) {
		result := MustBrackets.Modify("")
		assert.Equal(t, `[]`, result)
	})

	t.Run("test no bracket modifier", func(t *testing.T) {
		result := NoBrackets.Modify("example")
		assert.Equal(t, `example`, result)
	})

	t.Run("test unknown bracket modifier", func(t *testing.T) {
		result := bracketModifier("unknown").Modify("example")
		assert.Equal(t, `example`, result)
	})
}

func TestQuoteModifier(t *testing.T) {
	t.Run("test double quotes modifier", func(t *testing.T) {
		result := DoubleQuotes.Modify("example")
		assert.Equal(t, `"example"`, result)
	})

	t.Run("test double quotes modifier with escaped characters", func(t *testing.T) {
		result := DoubleQuotes.Modify(`a"b`)
		assert.Equal(t, `"a""b"`, result)
	})

	t.Run("test double dollar quotes modifier", func(t *testing.T) {
		result := DoubleDollarQuotes.Modify("example")
		assert.Equal(t, `$$example$$`, result)
	})

	t.Run("test double dollar quotes modifier with escaped characters", func(t *testing.T) {
		result := DoubleDollarQuotes.Modify(`a$$b`)
		assert.Equal(t, `$$a\$\$b$$`, result)
	})

	t.Run("test no quotes modifier", func(t *testing.T) {
		result := NoQuotes.Modify("example")
		assert.Equal(t, `example`, result)
	})

	t.Run("whole-number floats keep one fractional digit", func(t *testing.T) {
		assert.Equal(t, "3.0", NoQuotes.Modify(3.0))
		assert.Equal(t, "0.0", NoQuotes.Modify(0.0))
		assert.Equal(t, "9.9", NoQuotes.Modify(9.9))
		assert.Equal(t, "33.333", NoQuotes.Modify(33.333))
	})

	t.Run("test single quotes modifier", func(t *testing.T) {
		result := SingleQuotes.Modify("example")
		assert.Equal(t, `'example'`, result)
	})

	t.Run("test single quotes modifier with escaped characters", func(t *testing.T) {
		result := SingleQuotes.Modify(`a'b"c\d`)
		assert.Equal(t, `'a\'b\"c\\d'`, result)
	})

	t.Run("test unknown modifier", func(t *testing.T) {
		result := quoteModifier("unknown").Modify("example")
		assert.Equal(t, `example`, result)
	})
}

type structTestHelper struct {
	static bool                    `ddl:"static" sql:"EXAMPLE_STATIC"`
	name   AccountObjectIdentifier `ddl:"identifier"`
	Param  *string                 `ddl:"parameter" sql:"EXAMPLE_PARAMETER"`
}

func TestBuilder_parseStruct(t *testing.T) {
	t.Run("test struct with no fields", func(t *testing.T) {
		s := struct{}{}
		clauses, err := builder.parseStruct(s)
		require.NoError(t, err)
		assert.Empty(t, clauses)
	})

	t.Run("test struct with all fields", func(t *testing.T) {
		s := &structTestHelper{
			static: true,
			name:   randomAccountObjectIdentifier(),
			Param:  String("example"),
		}
		clauses, err := builder.parseStruct(s)
		require.NoError(t, err)
		assert.Len(t, clauses, 3)
		assert.Equal(t, "EXAMPLE_STATIC", mustClauseString(t, clauses[0]))
		assert.Equal(t, s.name.FullyQualifiedName(), mustClauseString(t, clauses[1]))
		assert.Equal(t, "EXAMPLE_PARAMETER = example", mustClauseString(t, clauses[2]))
	})

	t.Run("struct with a slice field using ddl: keyword", func(t *testing.T) {
		type testListElement struct {
			K  *string `ddl:"parameter,single_quotes" sql:"KEY"`
			K2 *string `ddl:"parameter,single_quotes" sql:"KEY2"`
		}
		s := &struct {
			List []testListElement `ddl:"keyword,parentheses" sql:"TAG"`
		}{
			List: []testListElement{{K: String("abc"), K2: String("def")}, {K: String("123"), K2: String("456")}},
		}
		clauses, err := builder.parseStruct(s)
		require.NoError(t, err)
		assert.Len(t, clauses, 1)
		assert.Equal(t, "TAG (KEY = 'abc' KEY2 = 'def', KEY = '123' KEY2 = '456')", mustClauseString(t, clauses[0]))
	})

	t.Run("struct with a slice field using ddl: - (no elements)", func(t *testing.T) {
		type testListElement struct {
			K *string `ddl:"parameter,single_quotes" sql:"KEY"`
		}
		s := &struct {
			List []testListElement `ddl:"-"`
		}{}
		clauses, err := builder.parseStruct(s)
		require.NoError(t, err)
		assert.Empty(t, clauses)
	})

	t.Run("struct with a slice field using ddl: - (no_parentheses)", func(t *testing.T) {
		type testListElement struct {
			K *string `ddl:"parameter,single_quotes" sql:"KEY"`
		}
		s := &struct {
			List []testListElement `ddl:"-,no_parentheses"`
		}{
			List: []testListElement{{K: String("abc")}, {K: String("123")}},
		}
		clauses, err := builder.parseStruct(s)
		require.NoError(t, err)
		assert.Len(t, clauses, 1)
		assert.Equal(t, "KEY = 'abc', KEY = '123'", mustClauseString(t, clauses[0]))
	})

	t.Run("struct with a struct list using ddl: list", func(t *testing.T) {
		type testListElement struct {
			A bool `ddl:"static" sql:"A"`
			B bool `ddl:"static" sql:"B"`
			C bool `ddl:"static" sql:"C"`
		}
		s := &struct {
			List *testListElement `ddl:"list"`
		}{
			List: &testListElement{A: true, B: true, C: true},
		}
		clauses, err := builder.parseStruct(s)
		require.NoError(t, err)
		assert.Len(t, clauses, 1)
		assert.Equal(t, "A, B, C", mustClauseString(t, clauses[0]))
	})

	t.Run("struct with a struct list using ddl: list,no_comma", func(t *testing.T) {
		type testListElement struct {
			A bool `ddl:"static" sql:"A"`
			B bool `ddl:"static" sql:"B"`
			C bool `ddl:"static" sql:"C"`
		}
		s := &struct {
			List *testListElement `ddl:"list,no_comma"`
		}{
			List: &testListElement{A: true, B: true, C: true},
		}
		clauses, err := builder.parseStruct(s)
		require.NoError(t, err)
		assert.Len(t, clauses, 1)
		assert.Equal(t, "A B C", mustClauseString(t, clauses[0]))
	})
}

func TestBuilder_sql(t *testing.T) {
	t.Run("test sql with no clauses", func(t *testing.T) {
		s, err := builder.sql([]sqlClause{}...)
		require.NoError(t, err)
		assert.Equal(t, "", s)
	})

	t.Run("test sql with clauses", func(t *testing.T) {
		clauses := []sqlClause{
			sqlStaticClause("EXAMPLE_STATIC"),
			sqlParameterClause{
				key:   "EXAMPLE_KEYWORD",
				value: "example",
				em:    Equals,
			},
		}
		s, err := builder.sql(clauses...)
		require.NoError(t, err)
		assert.Equal(t, "EXAMPLE_STATIC EXAMPLE_KEYWORD = example", s)
	})
}

func TestBuilder_instanceMethodInvocation(t *testing.T) {
	t.Run("instance method with no arguments", func(t *testing.T) {
		id := randomAccountObjectIdentifier()
		type noArg struct{}
		s := &struct {
			name AccountObjectIdentifier `ddl:"identifier,instance_method" sql:"MY_METHOD"`
			args *noArg                  `ddl:"list,must_parentheses"`
		}{name: id, args: &noArg{}}
		sql, err := structToSQL(s)
		require.NoError(t, err)
		assert.Equal(t, id.FullyQualifiedName()+"!MY_METHOD ()", sql)
	})

	t.Run("instance method with one argument", func(t *testing.T) {
		id := randomAccountObjectIdentifier()
		type oneArg struct {
			V *string `ddl:"keyword,single_quotes"`
		}
		s := &struct {
			name AccountObjectIdentifier `ddl:"identifier,instance_method" sql:"ADD_NOTIFICATION_INTEGRATION"`
			args *oneArg                 `ddl:"list,parentheses"`
		}{name: id, args: &oneArg{V: String("integration_name")}}
		sql, err := structToSQL(s)
		require.NoError(t, err)
		assert.Equal(t, id.FullyQualifiedName()+"!ADD_NOTIFICATION_INTEGRATION ('integration_name')", sql)
	})

	t.Run("instance method with multiple arguments", func(t *testing.T) {
		id := randomAccountObjectIdentifier()
		type twoArgs struct {
			A *string `ddl:"keyword,single_quotes"`
			B *string `ddl:"keyword,single_quotes"`
		}
		s := &struct {
			name AccountObjectIdentifier `ddl:"identifier,instance_method" sql:"MY_METHOD"`
			args *twoArgs                `ddl:"list,parentheses,comma"`
		}{name: id, args: &twoArgs{A: String("first"), B: String("second")}}
		sql, err := structToSQL(s)
		require.NoError(t, err)
		assert.Equal(t, id.FullyQualifiedName()+"!MY_METHOD ('first', 'second')", sql)
	})

	t.Run("instance method of an object with double quotes in its name", func(t *testing.T) {
		type noArg struct{}
		s := &struct {
			name SchemaObjectIdentifier `ddl:"identifier,instance_method" sql:"MY_METHOD"`
			args *noArg                 `ddl:"list,must_parentheses"`
		}{name: NewSchemaObjectIdentifier("db", "sch", `my"object`), args: &noArg{}}
		sql, err := structToSQL(s)
		require.NoError(t, err)
		assert.Equal(t, `"db"."sch"."my""object"!MY_METHOD ()`, sql)
	})
}

func TestBuilder_systemReferenceInvocation(t *testing.T) {
	t.Run("system reference: schema object identifier with no arguments", func(t *testing.T) {
		id := randomSchemaObjectIdentifierWithArguments()
		s := &struct {
			name SchemaObjectIdentifierWithArguments `ddl:"identifier,system_reference" sql:"PROCEDURE"`
		}{name: id}
		sql, err := structToSQL(s)
		require.NoError(t, err)
		assert.Equal(t, "SYSTEM$REFERENCE('PROCEDURE', '"+singleQuotedIdentifier(id)+"')", sql)
	})

	t.Run("system reference: schema object identifier with one argument", func(t *testing.T) {
		id := randomSchemaObjectIdentifierWithArguments(dataTypeVarchar)
		s := &struct {
			name SchemaObjectIdentifierWithArguments `ddl:"identifier,system_reference" sql:"PROCEDURE"`
		}{name: id}
		sql, err := structToSQL(s)
		require.NoError(t, err)
		assert.Equal(t, "SYSTEM$REFERENCE('PROCEDURE', '"+singleQuotedIdentifier(id)+"')", sql)
	})

	t.Run("system reference: schema object identifier with more arguments", func(t *testing.T) {
		id := randomSchemaObjectIdentifierWithArguments(dataTypeVarchar, dataTypeNumber)
		s := &struct {
			name SchemaObjectIdentifierWithArguments `ddl:"identifier,system_reference" sql:"PROCEDURE"`
		}{name: id}
		sql, err := structToSQL(s)
		require.NoError(t, err)
		assert.Equal(t, "SYSTEM$REFERENCE('PROCEDURE', '"+singleQuotedIdentifier(id)+"')", sql)
	})

	t.Run("system reference: account object identifier", func(t *testing.T) {
		id := randomAccountObjectIdentifier()
		s := &struct {
			name AccountObjectIdentifier `ddl:"identifier,system_reference" sql:"TABLE"`
		}{name: id}
		sql, err := structToSQL(s)
		require.NoError(t, err)
		assert.Equal(t, "SYSTEM$REFERENCE('TABLE', '"+singleQuotedIdentifier(id)+"')", sql)
	})

	t.Run("system reference: object type with a space", func(t *testing.T) {
		id := randomSchemaObjectIdentifier()
		s := &struct {
			name SchemaObjectIdentifier `ddl:"identifier,system_reference" sql:"CORTEX AGENT"`
		}{name: id}
		sql, err := structToSQL(s)
		require.NoError(t, err)
		assert.Equal(t, "SYSTEM$REFERENCE('CORTEX AGENT', '"+singleQuotedIdentifier(id)+"')", sql)
	})

	t.Run("system reference: quotes and backslashes in the name are escaped", func(t *testing.T) {
		id := NewAccountObjectIdentifier(`it's\here`)
		s := &struct {
			name AccountObjectIdentifier `ddl:"identifier,system_reference" sql:"WAREHOUSE"`
		}{name: id}
		sql, err := structToSQL(s)
		require.NoError(t, err)
		assert.Equal(t, `SYSTEM$REFERENCE('WAREHOUSE', '\"it\'s\\here\"')`, sql)
	})

	t.Run("system reference: double quotes in the name are escaped", func(t *testing.T) {
		s := &struct {
			name SchemaObjectIdentifier `ddl:"identifier,system_reference" sql:"CORTEX AGENT"`
		}{name: NewSchemaObjectIdentifier("db", "sch", `my"agent`)}
		sql, err := structToSQL(s)
		require.NoError(t, err)
		assert.Equal(t, `SYSTEM$REFERENCE('CORTEX AGENT', '\"db\".\"sch\".\"my\"\"agent\"')`, sql)
	})

	t.Run("system reference: extra arguments", func(t *testing.T) {
		id := randomSchemaObjectIdentifier()
		s := &struct {
			name SchemaObjectIdentifier `ddl:"identifier,system_reference" sql:"TAG,SESSION,APPLYBUDGET"`
		}{name: id}
		sql, err := structToSQL(s)
		require.NoError(t, err)
		assert.Equal(t, "SYSTEM$REFERENCE('TAG', '"+singleQuotedIdentifier(id)+"', 'SESSION', 'APPLYBUDGET')", sql)
	})

	t.Run("system reference: empty identifier is omitted", func(t *testing.T) {
		s := &struct {
			name *AccountObjectIdentifier `ddl:"identifier,system_reference" sql:"WAREHOUSE"`
		}{}
		sql, err := structToSQL(s)
		require.NoError(t, err)
		assert.Equal(t, "", sql)
	})
}

func TestBuilder_arrayLiterals(t *testing.T) {
	t.Run("list of strings with brackets and single quotes", func(t *testing.T) {
		s := &struct {
			values []string `ddl:"list,brackets,single_quotes"`
		}{values: []string{"a", "b"}}
		sql, err := structToSQL(s)
		require.NoError(t, err)
		assert.Equal(t, "['a', 'b']", sql)
	})

	t.Run("list elements are escaped", func(t *testing.T) {
		s := &struct {
			values []string `ddl:"list,brackets,single_quotes"`
		}{values: []string{"it's"}}
		sql, err := structToSQL(s)
		require.NoError(t, err)
		assert.Equal(t, `['it\'s']`, sql)
	})

	t.Run("empty list with brackets is omitted", func(t *testing.T) {
		s := &struct {
			values []string `ddl:"list,brackets,single_quotes"`
		}{values: []string{}}
		sql, err := structToSQL(s)
		require.NoError(t, err)
		assert.Equal(t, "", sql)
	})

	t.Run("empty list with must brackets renders an empty array", func(t *testing.T) {
		s := &struct {
			values []string `ddl:"list,must_brackets,single_quotes"`
		}{values: []string{}}
		sql, err := structToSQL(s)
		require.NoError(t, err)
		assert.Equal(t, "[]", sql)
	})

	t.Run("nil list with must brackets renders an empty array", func(t *testing.T) {
		s := &struct {
			values []string `ddl:"list,must_brackets"`
		}{}
		sql, err := structToSQL(s)
		require.NoError(t, err)
		assert.Equal(t, "[]", sql)
	})

	t.Run("plain list is unchanged", func(t *testing.T) {
		s := &struct {
			values []string `ddl:"list"`
		}{values: []string{"a", "b"}}
		sql, err := structToSQL(s)
		require.NoError(t, err)
		assert.Equal(t, "a, b", sql)
	})

	t.Run("quotes on a parameter list apply to each element", func(t *testing.T) {
		s := &struct {
			values []string `ddl:"parameter,parentheses,single_quotes" sql:"KEY"`
		}{values: []string{"a", "b"}}
		sql, err := structToSQL(s)
		require.NoError(t, err)
		assert.Equal(t, "KEY = ('a', 'b')", sql)
	})

	t.Run("quotes on a parameter list of a named string type apply to each element", func(t *testing.T) {
		type namedString string
		s := &struct {
			values []namedString `ddl:"parameter,single_quotes,parentheses" sql:"KEY"`
		}{values: []namedString{"A", "B"}}
		sql, err := structToSQL(s)
		require.NoError(t, err)
		assert.Equal(t, "KEY = ('A', 'B')", sql)
	})

	t.Run("parameter list elements are escaped", func(t *testing.T) {
		s := &struct {
			values []string `ddl:"parameter,parentheses,single_quotes" sql:"KEY"`
		}{values: []string{"it's"}}
		sql, err := structToSQL(s)
		require.NoError(t, err)
		assert.Equal(t, `KEY = ('it\'s')`, sql)
	})

	t.Run("empty parameter list with parentheses is omitted", func(t *testing.T) {
		s := &struct {
			values []string `ddl:"parameter,parentheses,single_quotes" sql:"KEY"`
		}{}
		sql, err := structToSQL(s)
		require.NoError(t, err)
		assert.Equal(t, "", sql)
	})

	t.Run("empty parameter list with must parentheses renders empty parentheses", func(t *testing.T) {
		s := &struct {
			values []string `ddl:"parameter,must_parentheses,single_quotes" sql:"KEY"`
		}{}
		sql, err := structToSQL(s)
		require.NoError(t, err)
		assert.Equal(t, "KEY = ()", sql)
	})

	t.Run("quotes on a keyword list apply to each element", func(t *testing.T) {
		s := &struct {
			values []string `ddl:"keyword,parentheses,single_quotes" sql:"KEY"`
		}{values: []string{"a", "b"}}
		sql, err := structToSQL(s)
		require.NoError(t, err)
		assert.Equal(t, "KEY ('a', 'b')", sql)
	})

	t.Run("quote_whole_value quotes the whole parameter list", func(t *testing.T) {
		s := &struct {
			values []string `ddl:"parameter,single_quotes,quote_whole_value" sql:"KEY"`
		}{values: []string{"a", "b"}}
		sql, err := structToSQL(s)
		require.NoError(t, err)
		assert.Equal(t, "KEY = 'a, b'", sql)
	})

	t.Run("quote_whole_value quotes a list of structs with parentheses", func(t *testing.T) {
		type column struct {
			Name string `ddl:"keyword,double_quotes"`
		}
		s := &struct {
			columns []column `ddl:"parameter,single_quotes,parentheses,no_equals,quote_whole_value"`
		}{columns: []column{{Name: "a"}, {Name: "b"}}}
		sql, err := structToSQL(s)
		require.NoError(t, err)
		assert.Equal(t, `'(\"a\", \"b\")'`, sql)
	})

	t.Run("quotes on a list of structs without quote_whole_value are rejected", func(t *testing.T) {
		type column struct {
			Name string `ddl:"keyword,double_quotes"`
		}
		s := &struct {
			columns []column `ddl:"parameter,single_quotes,parentheses,no_equals"`
		}{columns: []column{{Name: "a"}}}
		_, err := structToSQL(s)
		require.ErrorContains(t, err, "field columns: quote modifier single_quotes cannot apply to struct elements")
	})

	t.Run("list of structs rendered as nested arrays", func(t *testing.T) {
		type pair struct {
			Key   string `ddl:"keyword,single_quotes"`
			Value int    `ddl:"parameter,no_equals"`
		}
		s := &struct {
			pairs []pair `ddl:"list,must_brackets,array_elements"`
		}{pairs: []pair{{Key: "a", Value: 1}, {Key: "b", Value: 2}}}
		sql, err := structToSQL(s)
		require.NoError(t, err)
		assert.Equal(t, "[['a', 1], ['b', 2]]", sql)
	})

	t.Run("empty list of nested arrays renders an empty array", func(t *testing.T) {
		type pair struct {
			Key string `ddl:"keyword,single_quotes"`
		}
		s := &struct {
			pairs []pair `ddl:"list,must_brackets,array_elements"`
		}{}
		sql, err := structToSQL(s)
		require.NoError(t, err)
		assert.Equal(t, "[]", sql)
	})

	t.Run("empty list of nested arrays with brackets is omitted", func(t *testing.T) {
		type pair struct {
			Key string `ddl:"keyword,single_quotes"`
		}
		s := &struct {
			pairs []pair `ddl:"list,brackets,array_elements"`
		}{}
		sql, err := structToSQL(s)
		require.NoError(t, err)
		assert.Equal(t, "", sql)
	})

	t.Run("nested array elements rendering empty are skipped", func(t *testing.T) {
		type pair struct {
			Key *string `ddl:"keyword,single_quotes"`
		}
		s := &struct {
			pairs []pair `ddl:"list,must_brackets,array_elements"`
		}{pairs: []pair{{}, {Key: String("a")}, {}}}
		sql, err := structToSQL(s)
		require.NoError(t, err)
		assert.Equal(t, "[['a']]", sql)
	})

	t.Run("must brackets and must parentheses on the same field", func(t *testing.T) {
		s := &struct {
			values []string `ddl:"list,must_brackets,must_parentheses,single_quotes"`
		}{}
		sql, err := structToSQL(s)
		require.NoError(t, err)
		assert.Equal(t, "([])", sql)
	})

	t.Run("nested arrays with a function call", func(t *testing.T) {
		id := randomSchemaObjectIdentifier()
		type referenceArguments struct {
			objectType bool                   `ddl:"static" sql:"'TAG'"`
			Tag        SchemaObjectIdentifier `ddl:"identifier,single_quotes"`
			scope      bool                   `ddl:"static" sql:"'SESSION'"`
			privilege  bool                   `ddl:"static" sql:"'APPLYBUDGET'"`
		}
		type reference struct {
			function  bool               `ddl:"static" sql:"SYSTEM$REFERENCE"`
			Arguments referenceArguments `ddl:"list,must_parentheses"`
		}
		type tagValue struct {
			Reference reference `ddl:"list,no_comma"`
			Value     string    `ddl:"keyword,single_quotes"`
		}
		s := &struct {
			tags []tagValue `ddl:"list,must_brackets,array_elements"`
		}{tags: []tagValue{{Reference: reference{Arguments: referenceArguments{Tag: id}}, Value: "finance"}}}
		sql, err := structToSQL(s)
		require.NoError(t, err)
		assert.Equal(t, "[[SYSTEM$REFERENCE ('TAG', '"+singleQuotedIdentifier(id)+"', 'SESSION', 'APPLYBUDGET'), 'finance']]", sql)
	})

	t.Run("nested arrays with a system reference", func(t *testing.T) {
		id := randomSchemaObjectIdentifier()
		type tagValue struct {
			Tag   SchemaObjectIdentifier `ddl:"identifier,system_reference" sql:"TAG,SESSION,APPLYBUDGET"`
			Value string                 `ddl:"keyword,single_quotes"`
		}
		s := &struct {
			tags []tagValue `ddl:"list,must_brackets,array_elements"`
		}{tags: []tagValue{{Tag: id, Value: "finance"}}}
		sql, err := structToSQL(s)
		require.NoError(t, err)
		assert.Equal(t, "[[SYSTEM$REFERENCE('TAG', '"+singleQuotedIdentifier(id)+"', 'SESSION', 'APPLYBUDGET'), 'finance']]", sql)
	})

	t.Run("instance method with array and boolean arguments", func(t *testing.T) {
		id := randomSchemaObjectIdentifier()
		type args struct {
			Kind    string   `ddl:"static" sql:"'USER'"`
			Users   []string `ddl:"list,must_brackets,single_quotes"`
			Enabled bool     `ddl:"parameter,no_equals"`
			Notify  *bool    `ddl:"parameter,no_equals"`
		}
		s := &struct {
			call bool                   `ddl:"static" sql:"CALL"`
			name SchemaObjectIdentifier `ddl:"identifier,instance_method" sql:"EXCLUDE_USERS"`
			args *args                  `ddl:"list,must_parentheses"`
		}{name: id, args: &args{Users: []string{"ALICE", "BOB"}, Enabled: false}}
		sql, err := structToSQL(s)
		require.NoError(t, err)
		assert.Equal(t, "CALL "+id.FullyQualifiedName()+"!EXCLUDE_USERS ('USER', ['ALICE', 'BOB'], false)", sql)
	})
}

func TestBuilder_singleQuotedIdentifier(t *testing.T) {
	t.Run("standalone account object identifier without quotes renders as-is", func(t *testing.T) {
		id := randomAccountObjectIdentifier()
		s := &struct {
			name AccountObjectIdentifier `ddl:"identifier"`
		}{name: id}
		sql, err := structToSQL(s)
		require.NoError(t, err)
		assert.Equal(t, id.FullyQualifiedName(), sql)
	})

	t.Run("standalone schema object identifier without quotes renders as-is", func(t *testing.T) {
		id := randomSchemaObjectIdentifier()
		s := &struct {
			name SchemaObjectIdentifier `ddl:"identifier"`
		}{name: id}
		sql, err := structToSQL(s)
		require.NoError(t, err)
		assert.Equal(t, id.FullyQualifiedName(), sql)
	})

	t.Run("account object identifier with single_quotes and equals emits parameter assignment", func(t *testing.T) {
		id := randomAccountObjectIdentifier()
		s := &struct {
			name AccountObjectIdentifier `ddl:"identifier,single_quotes,equals" sql:"NETWORK_POLICY"`
		}{name: id}
		sql, err := structToSQL(s)
		require.NoError(t, err)
		assert.Equal(t, "NETWORK_POLICY = '\\\""+id.Name()+"\\\"'", sql)
	})

	t.Run("standalone account object identifier with single_quotes is wrapped", func(t *testing.T) {
		id := randomAccountObjectIdentifier()
		s := &struct {
			name AccountObjectIdentifier `ddl:"identifier,single_quotes"`
		}{name: id}
		sql, err := structToSQL(s)
		require.NoError(t, err)
		assert.Equal(t, "'\\\""+id.Name()+"\\\"'", sql)
	})

	t.Run("standalone schema object identifier with single_quotes is wrapped", func(t *testing.T) {
		id := randomSchemaObjectIdentifier()
		s := &struct {
			name SchemaObjectIdentifier `ddl:"identifier,single_quotes"`
		}{name: id}
		sql, err := structToSQL(s)
		require.NoError(t, err)
		assert.Equal(t, "'\\\""+id.DatabaseName()+"\\\".\\\""+id.SchemaName()+"\\\".\\\""+id.Name()+"\\\"'", sql)
	})

	t.Run("identifier in list with single_quotes wraps each element", func(t *testing.T) {
		id1 := randomAccountObjectIdentifier()
		id2 := randomAccountObjectIdentifier()
		s := &struct {
			names []AccountObjectIdentifier `ddl:"list,single_quotes"`
		}{names: []AccountObjectIdentifier{id1, id2}}
		sql, err := structToSQL(s)
		require.NoError(t, err)
		assert.Equal(t, "'\\\""+id1.Name()+"\\\"', '\\\""+id2.Name()+"\\\"'", sql)
	})

	t.Run("identifier in parameter list with single_quotes wraps each element", func(t *testing.T) {
		id1 := randomAccountObjectIdentifier()
		id2 := randomAccountObjectIdentifier()
		s := &struct {
			names []AccountObjectIdentifier `ddl:"parameter,must_parentheses,single_quotes" sql:"NAMES"`
		}{names: []AccountObjectIdentifier{id1, id2}}
		sql, err := structToSQL(s)
		require.NoError(t, err)
		assert.Equal(t, "NAMES = ('\\\""+id1.Name()+"\\\"', '\\\""+id2.Name()+"\\\"')", sql)
	})
}

func TestBuilder_DataType(t *testing.T) {
	type dataTypeTestHelper struct {
		DataType datatypes.DataType `ddl:"parameter,no_quotes,no_equals"`
	}

	dataTypes := []struct {
		dataType    string
		expectedSql string
	}{
		{dataType: "ARRAY", expectedSql: "ARRAY"},
		{dataType: "array", expectedSql: "ARRAY"},
		{dataType: "BINARY", expectedSql: "BINARY(8388608)"},
		{dataType: "binary(120)", expectedSql: "BINARY(120)"},
		{dataType: "BOOLEAN", expectedSql: "BOOLEAN"},
		{dataType: "boolean", expectedSql: "BOOLEAN"},
		{dataType: "DATE", expectedSql: "DATE"},
		{dataType: "date", expectedSql: "DATE"},
		{dataType: "FLOAT", expectedSql: "FLOAT"},
		{dataType: "float4", expectedSql: "FLOAT4"},
		{dataType: "real", expectedSql: "REAL"},
		{dataType: "GEOGRAPHY", expectedSql: "GEOGRAPHY"},
		{dataType: "geography", expectedSql: "GEOGRAPHY"},
		{dataType: "GEOMETRY", expectedSql: "GEOMETRY"},
		{dataType: "geometry", expectedSql: "GEOMETRY"},
		{dataType: "NUMBER", expectedSql: "NUMBER(38, 0)"},
		{dataType: "NUMBER(36)", expectedSql: "NUMBER(36, 0)"},
		{dataType: "NUMBER(36, 2)", expectedSql: "NUMBER(36, 2)"},
		{dataType: "number(36, 2)", expectedSql: "NUMBER(36, 2)"},
		{dataType: "INT", expectedSql: "INT"},
		{dataType: "integer", expectedSql: "INTEGER"},
		{dataType: "OBJECT", expectedSql: "OBJECT"},
		{dataType: "object", expectedSql: "OBJECT"},
		{dataType: "VARCHAR(20)", expectedSql: "VARCHAR(20)"},
		{dataType: "VARCHAR", expectedSql: "VARCHAR(16777216)"},
		{dataType: "varchar", expectedSql: "VARCHAR(16777216)"},
		{dataType: "CHAR", expectedSql: "CHAR(1)"},
		{dataType: "char(34)", expectedSql: "CHAR(34)"},
		{dataType: "TIME", expectedSql: "TIME(9)"},
		{dataType: "time", expectedSql: "TIME(9)"},
		{dataType: "time(5)", expectedSql: "TIME(5)"},
		{dataType: "TIMESTAMP_LTZ", expectedSql: "TIMESTAMP_LTZ(9)"},
		{dataType: "timestamp_ltz", expectedSql: "TIMESTAMP_LTZ(9)"},
		{dataType: "timestampltz", expectedSql: "TIMESTAMPLTZ(9)"},
		{dataType: "timestampltz(5)", expectedSql: "TIMESTAMPLTZ(5)"},
		{dataType: "TIMESTAMP_NTZ", expectedSql: "TIMESTAMP_NTZ(9)"},
		{dataType: "timestamp_ntz", expectedSql: "TIMESTAMP_NTZ(9)"},
		{dataType: "timestamp_ntz(5)", expectedSql: "TIMESTAMP_NTZ(5)"},
		{dataType: "timestampntz", expectedSql: "TIMESTAMPNTZ(9)"},
		{dataType: "timestampntz(5)", expectedSql: "TIMESTAMPNTZ(5)"},
		{dataType: "TIMESTAMP_TZ", expectedSql: "TIMESTAMP_TZ(9)"},
		{dataType: "timestamp_tz", expectedSql: "TIMESTAMP_TZ(9)"},
		{dataType: "timestamp_tz(5)", expectedSql: "TIMESTAMP_TZ(5)"},
		{dataType: "timestamptz", expectedSql: "TIMESTAMPTZ(9)"},
		{dataType: "timestamptz(5)", expectedSql: "TIMESTAMPTZ(5)"},
		{dataType: "VARIANT", expectedSql: "VARIANT"},
		{dataType: "variant", expectedSql: "VARIANT"},
		{dataType: "VECTOR(INT, 20)", expectedSql: "VECTOR(INT, 20)"},
		{dataType: "VECTOR(FLOAT, 20)", expectedSql: "VECTOR(FLOAT, 20)"},
		{dataType: "VECTOR(int, 20)", expectedSql: "VECTOR(INT, 20)"},
		{dataType: "VECTOR(float, 20)", expectedSql: "VECTOR(FLOAT, 20)"},
	}

	nilTestCases := func() []datatypes.DataType {
		var a *datatypes.ArrayDataType
		var b *datatypes.BinaryDataType
		var c *datatypes.BooleanDataType
		var d *datatypes.DateDataType
		var e *datatypes.FloatDataType
		var f *datatypes.GeographyDataType
		var g *datatypes.GeometryDataType
		var h *datatypes.NumberDataType
		var i *datatypes.ObjectDataType
		var j *datatypes.TextDataType
		var k *datatypes.TimeDataType
		var l *datatypes.TimestampLtzDataType
		var m *datatypes.TimestampNtzDataType
		var n *datatypes.TimestampTzDataType
		var o *datatypes.VariantDataType
		var p *datatypes.VectorDataType

		return []datatypes.DataType{a, b, c, d, e, f, g, h, i, j, k, l, m, n, o, p}
	}()
	t.Run("test data type empty", func(t *testing.T) {
		opts := dataTypeTestHelper{}

		s, err := structToSQL(opts)

		require.NoError(t, err)
		assert.Equal(t, "", s)
	})

	for _, tc := range nilTestCases {
		t.Run(fmt.Sprintf(`test for nil data type "%s"`, reflect.TypeOf(tc)), func(t *testing.T) {
			opts := dataTypeTestHelper{
				DataType: tc,
			}

			s, err := structToSQL(opts)

			require.NoError(t, err)
			assert.Equal(t, "", s)
		})
	}

	for _, tc := range dataTypes {
		t.Run(fmt.Sprintf(`cheking building SQL for data type "%s, expecting "%s"`, tc.dataType, tc.expectedSql), func(t *testing.T) {
			dataType, err := datatypes.ParseDataType(tc.dataType)
			require.NoError(t, err)

			opts := dataTypeTestHelper{
				DataType: dataType,
			}

			s, err := structToSQL(opts)

			require.NoError(t, err)
			assert.Equal(t, tc.expectedSql, s)
		})
	}
}
