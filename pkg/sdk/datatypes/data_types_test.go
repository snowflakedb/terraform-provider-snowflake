package datatypes

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/collections"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func Test_ParseDataType_Number(t *testing.T) {
	type test struct {
		input                  string
		expectedPrecision      int
		expectedScale          int
		expectedUnderlyingType string
	}
	defaults := func(input string) test {
		return test{
			input:                  input,
			expectedPrecision:      DefaultNumberPrecision,
			expectedScale:          DefaultNumberScale,
			expectedUnderlyingType: strings.TrimSpace(strings.ToUpper(input)),
		}
	}
	negative := func(input string) test {
		return test{input: input}
	}

	positiveTestCases := []test{
		{input: "NUMBER(30)", expectedPrecision: 30, expectedScale: DefaultNumberScale, expectedUnderlyingType: "NUMBER"},
		{input: "NUMBER(30, 2)", expectedPrecision: 30, expectedScale: 2, expectedUnderlyingType: "NUMBER"},
		{input: "dec(30)", expectedPrecision: 30, expectedScale: DefaultNumberScale, expectedUnderlyingType: "DEC"},
		{input: "dec(30, 2)", expectedPrecision: 30, expectedScale: 2, expectedUnderlyingType: "DEC"},
		{input: "decimal(30)", expectedPrecision: 30, expectedScale: DefaultNumberScale, expectedUnderlyingType: "DECIMAL"},
		{input: "decimal(30, 2)", expectedPrecision: 30, expectedScale: 2, expectedUnderlyingType: "DECIMAL"},
		{input: "NuMeRiC(30)", expectedPrecision: 30, expectedScale: DefaultNumberScale, expectedUnderlyingType: "NUMERIC"},
		{input: "NuMeRiC(30, 2)", expectedPrecision: 30, expectedScale: 2, expectedUnderlyingType: "NUMERIC"},
		{input: "NUMBER(   30   ,  2   )", expectedPrecision: 30, expectedScale: 2, expectedUnderlyingType: "NUMBER"},
		{input: "    NUMBER   (   30   ,  2   )    ", expectedPrecision: 30, expectedScale: 2, expectedUnderlyingType: "NUMBER"},
		{input: fmt.Sprintf("NUMBER(%d)", DefaultNumberPrecision), expectedPrecision: DefaultNumberPrecision, expectedScale: DefaultNumberScale, expectedUnderlyingType: "NUMBER"},
		{input: fmt.Sprintf("NUMBER(%d, %d)", DefaultNumberPrecision, DefaultNumberScale), expectedPrecision: DefaultNumberPrecision, expectedScale: DefaultNumberScale, expectedUnderlyingType: "NUMBER"},

		defaults("NUMBER"),
		defaults("DEC"),
		defaults("DECIMAL"),
		defaults("NUMERIC"),
		defaults("   NUMBER   "),

		defaults("INT"),
		defaults("INTEGER"),
		defaults("BIGINT"),
		defaults("SMALLINT"),
		defaults("TINYINT"),
		defaults("BYTEINT"),
		defaults("int"),
		defaults("integer"),
		defaults("bigint"),
		defaults("smallint"),
		defaults("tinyint"),
		defaults("byteint"),
	}

	negativeTestCases := []test{
		negative("other(1, 2)"),
		negative("other(1)"),
		negative("other"),
		negative("NUMBER()"),
		negative("NUMBER(x)"),
		negative(fmt.Sprintf("NUMBER(%d, x)", DefaultNumberPrecision)),
		negative(fmt.Sprintf("NUMBER(x, %d)", DefaultNumberScale)),
		negative("NUMBER(1, 2, 3)"),
		negative("NUMBER("),
		negative("NUMBER)"),
		negative("NUM BER"),
		negative("INT(30)"),
		negative("INT(30, 2)"),
		negative("INTERVAL"),
		negative("NUMBER 38"),
	}

	for _, tc := range positiveTestCases {
		t.Run(tc.input, func(t *testing.T) {
			parsed, err := ParseDataType(tc.input)

			require.NoError(t, err)
			require.IsType(t, &NumberDataType{}, parsed)

			assert.Equal(t, tc.expectedPrecision, parsed.(*NumberDataType).precision)
			assert.Equal(t, tc.expectedScale, parsed.(*NumberDataType).scale)
			assert.Equal(t, tc.expectedUnderlyingType, parsed.(*NumberDataType).underlyingType)

			assert.Equal(t, NumberLegacyDataType, parsed.ToLegacyDataTypeSql())
			if slices.Contains(NumberDataTypeSubTypes, parsed.(*NumberDataType).underlyingType) {
				assert.Equal(t, parsed.(*NumberDataType).underlyingType, parsed.ToSql())
			} else {
				assert.Equal(t, fmt.Sprintf("%s(%d, %d)", parsed.(*NumberDataType).underlyingType, parsed.(*NumberDataType).precision, parsed.(*NumberDataType).scale), parsed.ToSql())
			}
			assert.Equal(t, fmt.Sprintf("%s(%d,%d)", NumberLegacyDataType, parsed.(*NumberDataType).precision, parsed.(*NumberDataType).scale), parsed.Canonical())
		})
	}

	for _, tc := range negativeTestCases {
		t.Run(tc.input, func(t *testing.T) {
			parsed, err := ParseDataType(tc.input)

			require.Error(t, err)
			require.Nil(t, parsed)
		})
	}
}

func Test_ParseDataType_Decfloat(t *testing.T) {
	type test struct {
		input                  string
		expectedPrecision      int
		expectedUnderlyingType string
	}
	defaults := func(input string) test {
		return test{
			input:                  input,
			expectedPrecision:      DefaultDecfloatPrecision,
			expectedUnderlyingType: strings.TrimSpace(strings.ToUpper(input)),
		}
	}
	negative := func(input string) test {
		return test{input: input}
	}

	positiveTestCases := []test{
		{input: "DECFLOAT(4)", expectedPrecision: 4, expectedUnderlyingType: "DECFLOAT"},
		{input: "decfloat(5)", expectedPrecision: 5, expectedUnderlyingType: "DECFLOAT"},
		{input: "DECFLOAT(   2   )", expectedPrecision: 2, expectedUnderlyingType: "DECFLOAT"},
		{input: "    DECFLOAT   (   7   )    ", expectedPrecision: 7, expectedUnderlyingType: "DECFLOAT"},
		{input: fmt.Sprintf("DECFLOAT(%d)", DefaultDecfloatPrecision), expectedPrecision: DefaultDecfloatPrecision, expectedUnderlyingType: "DECFLOAT"},

		defaults("   DECFLOAT   "),
		defaults("DECFLOAT"),
		defaults("decfloat"),
		defaults("  decfloat \t "),
	}

	negativeTestCases := []test{
		negative("DECFLOAT(38, 0)"),
		negative("DECFLOAT(38, 2)"),
		negative("DECFLOAT()"),
		negative("D E C F L O A T"),
		negative("DECFLOATX"),
		negative("other"),
		negative("other(3)"),
	}

	for _, tc := range positiveTestCases {
		t.Run(tc.input, func(t *testing.T) {
			parsed, err := ParseDataType(tc.input)

			require.NoError(t, err)
			require.IsType(t, &DecfloatDataType{}, parsed)

			assert.Equal(t, tc.expectedPrecision, parsed.(*DecfloatDataType).size)
			assert.Equal(t, tc.expectedUnderlyingType, parsed.(*DecfloatDataType).underlyingType)

			assert.Equal(t, DecfloatLegacyDataType, parsed.ToLegacyDataTypeSql())
			assert.Equal(t, fmt.Sprintf("%s(%d)", parsed.(*DecfloatDataType).underlyingType, parsed.(*DecfloatDataType).size), parsed.ToSql())
			assert.Equal(t, fmt.Sprintf("%s(%d)", DecfloatLegacyDataType, parsed.(*DecfloatDataType).size), parsed.Canonical())
		})
	}

	for _, tc := range negativeTestCases {
		t.Run(tc.input, func(t *testing.T) {
			parsed, err := ParseDataType(tc.input)

			require.Error(t, err)
			require.Nil(t, parsed)
		})
	}
}

func Test_ParseDataType_Float(t *testing.T) {
	type test struct {
		input                  string
		expectedUnderlyingType string
	}
	defaults := func(input string) test {
		return test{
			input:                  input,
			expectedUnderlyingType: strings.TrimSpace(strings.ToUpper(input)),
		}
	}
	negative := func(input string) test {
		return test{input: input}
	}

	positiveTestCases := []test{
		defaults("   FLOAT   "),
		defaults("FLOAT"),
		defaults("FLOAT4"),
		defaults("FLOAT8"),
		defaults("DOUBLE PRECISION"),
		defaults("DOUBLE"),
		defaults("REAL"),
		defaults("float"),
		defaults("float4"),
		defaults("float8"),
		defaults("double precision"),
		defaults("double"),
		defaults("real"),
	}

	negativeTestCases := []test{
		negative("FLOAT(38, 0)"),
		negative("FLOAT(38, 2)"),
		negative("FLOAT(38)"),
		negative("FLOAT()"),
		negative("F L O A T"),
		negative("other"),
	}

	for _, tc := range positiveTestCases {
		t.Run(tc.input, func(t *testing.T) {
			parsed, err := ParseDataType(tc.input)

			require.NoError(t, err)
			require.IsType(t, &FloatDataType{}, parsed)

			assert.Equal(t, tc.expectedUnderlyingType, parsed.(*FloatDataType).underlyingType)

			assert.Equal(t, FloatLegacyDataType, parsed.ToLegacyDataTypeSql())
			assert.Equal(t, tc.expectedUnderlyingType, parsed.ToSql())
			assert.Equal(t, FloatLegacyDataType, parsed.Canonical())
		})
	}

	for _, tc := range negativeTestCases {
		t.Run(tc.input, func(t *testing.T) {
			parsed, err := ParseDataType(tc.input)

			require.Error(t, err)
			require.Nil(t, parsed)
		})
	}
}

func Test_ParseDataType_Text(t *testing.T) {
	type test struct {
		input                  string
		expectedLength         int
		expectedUnderlyingType string
	}
	defaultsVarchar := func(input string) test {
		return test{
			input:                  input,
			expectedLength:         DefaultVarcharLength,
			expectedUnderlyingType: strings.TrimSpace(strings.ToUpper(input)),
		}
	}
	defaultsChar := func(input string) test {
		return test{
			input:                  input,
			expectedLength:         DefaultCharLength,
			expectedUnderlyingType: strings.TrimSpace(strings.ToUpper(input)),
		}
	}
	negative := func(input string) test {
		return test{input: input}
	}

	positiveTestCases := []test{
		{input: "VARCHAR(30)", expectedLength: 30, expectedUnderlyingType: "VARCHAR"},
		{input: "string(30)", expectedLength: 30, expectedUnderlyingType: "STRING"},
		{input: "VARCHAR(   30   )", expectedLength: 30, expectedUnderlyingType: "VARCHAR"},
		{input: "    VARCHAR   (   30   )    ", expectedLength: 30, expectedUnderlyingType: "VARCHAR"},
		{input: fmt.Sprintf("VARCHAR(%d)", DefaultVarcharLength), expectedLength: DefaultVarcharLength, expectedUnderlyingType: "VARCHAR"},

		{input: "CHAR(30)", expectedLength: 30, expectedUnderlyingType: "CHAR"},
		{input: "character(30)", expectedLength: 30, expectedUnderlyingType: "CHARACTER"},
		{input: "CHAR(   30   )", expectedLength: 30, expectedUnderlyingType: "CHAR"},
		{input: "    CHAR   (   30   )    ", expectedLength: 30, expectedUnderlyingType: "CHAR"},
		{input: fmt.Sprintf("CHAR(%d)", DefaultCharLength), expectedLength: DefaultCharLength, expectedUnderlyingType: "CHAR"},

		defaultsVarchar("   VARCHAR   "),
		defaultsVarchar("VARCHAR"),
		defaultsVarchar("STRING"),
		defaultsVarchar("TEXT"),
		defaultsVarchar("NVARCHAR"),
		defaultsVarchar("NVARCHAR2"),
		defaultsVarchar("CHAR VARYING"),
		defaultsVarchar("NCHAR VARYING"),
		defaultsVarchar("varchar"),
		defaultsVarchar("string"),
		defaultsVarchar("text"),
		defaultsVarchar("nvarchar"),
		defaultsVarchar("nvarchar2"),
		defaultsVarchar("char varying"),
		defaultsVarchar("nchar varying"),

		defaultsChar("   CHAR   "),
		defaultsChar("CHAR"),
		defaultsChar("CHARACTER"),
		defaultsChar("NCHAR"),
		defaultsChar("char"),
		defaultsChar("character"),
		defaultsChar("nchar"),
	}

	negativeTestCases := []test{
		negative("other(1, 2)"),
		negative("other(1)"),
		negative("other"),
		negative("VARCHAR()"),
		negative("VARCHAR(x)"),
		negative("VARCHAR(   )"),
		negative("CHAR()"),
		negative("CHAR(x)"),
		negative("CHAR(   )"),
		negative("VARCHAR(1, 2)"),
		negative("VARCHAR("),
		negative("VARCHAR)"),
		negative("VAR CHAR"),
		negative("CHAR(1, 2)"),
		negative("CHAR("),
		negative("CHAR)"),
		negative("CH AR"),
		negative("STRINGS"),
		negative("VARCHAR NOT NULL"),
		negative("CHARACTER VARYING"),
	}

	for _, tc := range positiveTestCases {
		t.Run(tc.input, func(t *testing.T) {
			parsed, err := ParseDataType(tc.input)

			require.NoError(t, err)
			require.IsType(t, &TextDataType{}, parsed)

			assert.Equal(t, tc.expectedLength, parsed.(*TextDataType).size)
			assert.Equal(t, tc.expectedUnderlyingType, parsed.(*TextDataType).underlyingType)

			assert.Equal(t, VarcharLegacyDataType, parsed.ToLegacyDataTypeSql())
			assert.Equal(t, fmt.Sprintf("%s(%d)", parsed.(*TextDataType).underlyingType, parsed.(*TextDataType).size), parsed.ToSql())
			assert.Equal(t, fmt.Sprintf("%s(%d)", VarcharLegacyDataType, parsed.(*TextDataType).size), parsed.Canonical())
		})
	}

	for _, tc := range negativeTestCases {
		t.Run(tc.input, func(t *testing.T) {
			parsed, err := ParseDataType(tc.input)

			require.Error(t, err)
			require.Nil(t, parsed)
		})
	}
}

func Test_ParseDataType_Binary(t *testing.T) {
	type test struct {
		input                  string
		expectedSize           int
		expectedUnderlyingType string
	}
	defaults := func(input string) test {
		return test{
			input:                  input,
			expectedSize:           DefaultBinarySize,
			expectedUnderlyingType: strings.TrimSpace(strings.ToUpper(input)),
		}
	}
	negative := func(input string) test {
		return test{input: input}
	}

	positiveTestCases := []test{
		{input: "BINARY(30)", expectedSize: 30, expectedUnderlyingType: "BINARY"},
		{input: "varbinary(30)", expectedSize: 30, expectedUnderlyingType: "VARBINARY"},
		{input: "BINARY(   30   )", expectedSize: 30, expectedUnderlyingType: "BINARY"},
		{input: "    BINARY   (   30   )    ", expectedSize: 30, expectedUnderlyingType: "BINARY"},
		{input: fmt.Sprintf("BINARY(%d)", DefaultBinarySize), expectedSize: DefaultBinarySize, expectedUnderlyingType: "BINARY"},

		defaults("   BINARY   "),
		defaults("BINARY"),
		defaults("VARBINARY"),
		defaults("binary"),
		defaults("varbinary"),
	}

	negativeTestCases := []test{
		negative("other(1, 2)"),
		negative("other(1)"),
		negative("other"),
		negative("BINARY()"),
		negative("BINARY(x)"),
		negative("BINARY(   )"),
		negative("BINARY(1, 2)"),
		negative("BINARY("),
		negative("BINARY)"),
		negative("BIN ARY"),
	}

	for _, tc := range positiveTestCases {
		t.Run(tc.input, func(t *testing.T) {
			parsed, err := ParseDataType(tc.input)

			require.NoError(t, err)
			require.IsType(t, &BinaryDataType{}, parsed)

			assert.Equal(t, tc.expectedSize, parsed.(*BinaryDataType).size)
			assert.Equal(t, tc.expectedUnderlyingType, parsed.(*BinaryDataType).underlyingType)

			assert.Equal(t, BinaryLegacyDataType, parsed.ToLegacyDataTypeSql())
			assert.Equal(t, fmt.Sprintf("%s(%d)", parsed.(*BinaryDataType).underlyingType, parsed.(*BinaryDataType).size), parsed.ToSql())
			assert.Equal(t, fmt.Sprintf("%s(%d)", BinaryLegacyDataType, parsed.(*BinaryDataType).size), parsed.Canonical())
		})
	}

	for _, tc := range negativeTestCases {
		t.Run(tc.input, func(t *testing.T) {
			parsed, err := ParseDataType(tc.input)

			require.Error(t, err)
			require.Nil(t, parsed)
		})
	}
}

func Test_ParseDataType_Boolean(t *testing.T) {
	type test struct {
		input                  string
		expectedUnderlyingType string
	}
	defaults := func(input string) test {
		return test{
			input:                  input,
			expectedUnderlyingType: strings.TrimSpace(strings.ToUpper(input)),
		}
	}
	negative := func(input string) test {
		return test{input: input}
	}

	positiveTestCases := []test{
		defaults("   BOOLEAN   "),
		defaults("BOOLEAN"),
		defaults("boolean"),
	}

	negativeTestCases := []test{
		negative("BOOLEAN(38, 0)"),
		negative("BOOLEAN(38, 2)"),
		negative("BOOLEAN(38)"),
		negative("BOOLEAN()"),
		negative("BOOL"),
		negative("bool"),
		negative("B O O L E A N"),
		negative("other"),
	}

	for _, tc := range positiveTestCases {
		t.Run(tc.input, func(t *testing.T) {
			parsed, err := ParseDataType(tc.input)

			require.NoError(t, err)
			require.IsType(t, &BooleanDataType{}, parsed)

			assert.Equal(t, tc.expectedUnderlyingType, parsed.(*BooleanDataType).underlyingType)

			assert.Equal(t, BooleanLegacyDataType, parsed.ToLegacyDataTypeSql())
			assert.Equal(t, tc.expectedUnderlyingType, parsed.ToSql())
			assert.Equal(t, BooleanLegacyDataType, parsed.Canonical())
		})
	}

	for _, tc := range negativeTestCases {
		t.Run(tc.input, func(t *testing.T) {
			parsed, err := ParseDataType(tc.input)

			require.Error(t, err)
			require.Nil(t, parsed)
		})
	}
}

func Test_ParseDataType_Date(t *testing.T) {
	type test struct {
		input                  string
		expectedUnderlyingType string
	}
	defaults := func(input string) test {
		return test{
			input:                  input,
			expectedUnderlyingType: strings.TrimSpace(strings.ToUpper(input)),
		}
	}
	negative := func(input string) test {
		return test{input: input}
	}

	positiveTestCases := []test{
		defaults("   DATE   "),
		defaults("DATE"),
		defaults("date"),
	}

	negativeTestCases := []test{
		negative("DATE(38, 0)"),
		negative("DATE(38, 2)"),
		negative("DATE(38)"),
		negative("DATE()"),
		negative("D A T E"),
		negative("other"),
	}

	for _, tc := range positiveTestCases {
		t.Run(tc.input, func(t *testing.T) {
			parsed, err := ParseDataType(tc.input)

			require.NoError(t, err)
			require.IsType(t, &DateDataType{}, parsed)

			assert.Equal(t, tc.expectedUnderlyingType, parsed.(*DateDataType).underlyingType)

			assert.Equal(t, DateLegacyDataType, parsed.ToLegacyDataTypeSql())
			assert.Equal(t, tc.expectedUnderlyingType, parsed.ToSql())
			assert.Equal(t, DateLegacyDataType, parsed.Canonical())
		})
	}

	for _, tc := range negativeTestCases {
		t.Run(tc.input, func(t *testing.T) {
			parsed, err := ParseDataType(tc.input)

			require.Error(t, err)
			require.Nil(t, parsed)
		})
	}
}

func Test_ParseDataType_Time(t *testing.T) {
	type test struct {
		input                  string
		expectedPrecision      int
		expectedUnderlyingType string
	}
	defaults := func(input string) test {
		return test{
			input:                  input,
			expectedPrecision:      DefaultTimePrecision,
			expectedUnderlyingType: strings.TrimSpace(strings.ToUpper(input)),
		}
	}
	negative := func(input string) test {
		return test{input: input}
	}

	positiveTestCases := []test{
		defaults("   TIME   "),
		defaults("TIME"),
		defaults("time"),
		{input: "TIME(5)", expectedPrecision: 5, expectedUnderlyingType: "TIME"},
		{input: "time(5)", expectedPrecision: 5, expectedUnderlyingType: "TIME"},
	}

	negativeTestCases := []test{
		negative("TIME(38, 0)"),
		negative("TIME(38, 2)"),
		negative("TIME()"),
		negative("T I M E"),
		negative("TIMESTAMP"),
		negative("TIMESTAMP(3)"),
		negative("other"),
	}

	for _, tc := range positiveTestCases {
		t.Run(tc.input, func(t *testing.T) {
			parsed, err := ParseDataType(tc.input)

			require.NoError(t, err)
			require.IsType(t, &TimeDataType{}, parsed)

			assert.Equal(t, tc.expectedUnderlyingType, parsed.(*TimeDataType).underlyingType)
			assert.Equal(t, tc.expectedPrecision, parsed.(*TimeDataType).size)

			assert.Equal(t, TimeLegacyDataType, parsed.ToLegacyDataTypeSql())
			assert.Equal(t, fmt.Sprintf("%s(%d)", tc.expectedUnderlyingType, tc.expectedPrecision), parsed.ToSql())
			assert.Equal(t, fmt.Sprintf("%s(%d)", TimeLegacyDataType, tc.expectedPrecision), parsed.Canonical())
		})
	}

	for _, tc := range negativeTestCases {
		t.Run(tc.input, func(t *testing.T) {
			parsed, err := ParseDataType(tc.input)

			require.Error(t, err)
			require.Nil(t, parsed)
		})
	}
}

func Test_ParseDataType_TimestampLtz(t *testing.T) {
	type test struct {
		input                  string
		expectedPrecision      int
		expectedUnderlyingType string
	}
	defaults := func(input string) test {
		return test{
			input:                  input,
			expectedPrecision:      DefaultTimestampPrecision,
			expectedUnderlyingType: strings.TrimSpace(strings.ToUpper(input)),
		}
	}
	negative := func(input string) test {
		return test{input: input}
	}

	positiveTestCases := []test{
		{input: "TIMESTAMP_LTZ(4)", expectedPrecision: 4, expectedUnderlyingType: "TIMESTAMP_LTZ"},
		{input: "timestamp with local time zone(5)", expectedPrecision: 5, expectedUnderlyingType: "TIMESTAMP WITH LOCAL TIME ZONE"},
		{input: "TIMESTAMP_LTZ(   2   )", expectedPrecision: 2, expectedUnderlyingType: "TIMESTAMP_LTZ"},
		{input: "    TIMESTAMP_LTZ   (   7   )    ", expectedPrecision: 7, expectedUnderlyingType: "TIMESTAMP_LTZ"},
		{input: fmt.Sprintf("TIMESTAMP_LTZ(%d)", DefaultTimestampPrecision), expectedPrecision: DefaultTimestampPrecision, expectedUnderlyingType: "TIMESTAMP_LTZ"},

		defaults("   TIMESTAMP_LTZ   "),
		defaults("TIMESTAMP_LTZ"),
		defaults("TIMESTAMPLTZ"),
		defaults("TIMESTAMP WITH LOCAL TIME ZONE"),
		defaults("timestamp_ltz"),
		defaults("timestampltz"),
		defaults("timestamp with local time zone"),
	}

	negativeTestCases := []test{
		negative("TIMESTAMP_LTZ(38, 0)"),
		negative("TIMESTAMP_LTZ(38, 2)"),
		negative("TIMESTAMP_LTZ()"),
		negative("T I M E S T A M P _ L T Z"),
		negative("other"),
		negative("other(3)"),
	}

	for _, tc := range positiveTestCases {
		t.Run(tc.input, func(t *testing.T) {
			parsed, err := ParseDataType(tc.input)

			require.NoError(t, err)
			require.IsType(t, &TimestampLtzDataType{}, parsed)

			assert.Equal(t, tc.expectedPrecision, parsed.(*TimestampLtzDataType).size)
			assert.Equal(t, tc.expectedUnderlyingType, parsed.(*TimestampLtzDataType).underlyingType)

			assert.Equal(t, TimestampLtzLegacyDataType, parsed.ToLegacyDataTypeSql())
			assert.Equal(t, fmt.Sprintf("%s(%d)", parsed.(*TimestampLtzDataType).underlyingType, parsed.(*TimestampLtzDataType).size), parsed.ToSql())
			assert.Equal(t, fmt.Sprintf("%s(%d)", TimestampLtzLegacyDataType, parsed.(*TimestampLtzDataType).size), parsed.Canonical())
		})
	}

	for _, tc := range negativeTestCases {
		t.Run(tc.input, func(t *testing.T) {
			parsed, err := ParseDataType(tc.input)

			require.Error(t, err)
			require.Nil(t, parsed)
		})
	}
}

func Test_ParseDataType_TimestampNtz(t *testing.T) {
	type test struct {
		input                  string
		expectedPrecision      int
		expectedUnderlyingType string
	}
	defaults := func(input string) test {
		return test{
			input:                  input,
			expectedPrecision:      DefaultTimestampPrecision,
			expectedUnderlyingType: strings.TrimSpace(strings.ToUpper(input)),
		}
	}
	negative := func(input string) test {
		return test{input: input}
	}

	positiveTestCases := []test{
		{input: "TIMESTAMP_NTZ(4)", expectedPrecision: 4, expectedUnderlyingType: "TIMESTAMP_NTZ"},
		{input: "timestamp without time zone(5)", expectedPrecision: 5, expectedUnderlyingType: "TIMESTAMP WITHOUT TIME ZONE"},
		{input: "TIMESTAMP_NTZ(   2   )", expectedPrecision: 2, expectedUnderlyingType: "TIMESTAMP_NTZ"},
		{input: "    TIMESTAMP_NTZ   (   7   )    ", expectedPrecision: 7, expectedUnderlyingType: "TIMESTAMP_NTZ"},
		{input: fmt.Sprintf("TIMESTAMP_NTZ(%d)", DefaultTimestampPrecision), expectedPrecision: DefaultTimestampPrecision, expectedUnderlyingType: "TIMESTAMP_NTZ"},

		defaults("   TIMESTAMP_NTZ   "),
		defaults("TIMESTAMP_NTZ"),
		defaults("TIMESTAMPNTZ"),
		defaults("TIMESTAMP WITHOUT TIME ZONE"),
		defaults("DATETIME"),
		defaults("timestamp_ntz"),
		defaults("timestampntz"),
		defaults("timestamp without time zone"),
		defaults("datetime"),
	}

	negativeTestCases := []test{
		negative("TIMESTAMP_NTZ(38, 0)"),
		negative("TIMESTAMP_NTZ(38, 2)"),
		negative("TIMESTAMP_NTZ()"),
		negative("T I M E S T A M P _ N T Z"),
		negative("other"),
		negative("other(3)"),
	}

	for _, tc := range positiveTestCases {
		t.Run(tc.input, func(t *testing.T) {
			parsed, err := ParseDataType(tc.input)

			require.NoError(t, err)
			require.IsType(t, &TimestampNtzDataType{}, parsed)

			assert.Equal(t, tc.expectedPrecision, parsed.(*TimestampNtzDataType).size)
			assert.Equal(t, tc.expectedUnderlyingType, parsed.(*TimestampNtzDataType).underlyingType)

			assert.Equal(t, TimestampNtzLegacyDataType, parsed.ToLegacyDataTypeSql())
			assert.Equal(t, fmt.Sprintf("%s(%d)", parsed.(*TimestampNtzDataType).underlyingType, parsed.(*TimestampNtzDataType).size), parsed.ToSql())
			assert.Equal(t, fmt.Sprintf("%s(%d)", TimestampNtzLegacyDataType, parsed.(*TimestampNtzDataType).size), parsed.Canonical())
		})
	}

	for _, tc := range negativeTestCases {
		t.Run(tc.input, func(t *testing.T) {
			parsed, err := ParseDataType(tc.input)

			require.Error(t, err)
			require.Nil(t, parsed)
		})
	}
}

func Test_ParseDataType_TimestampTz(t *testing.T) {
	type test struct {
		input                  string
		expectedPrecision      int
		expectedUnderlyingType string
	}
	defaults := func(input string) test {
		return test{
			input:                  input,
			expectedPrecision:      DefaultTimestampPrecision,
			expectedUnderlyingType: strings.TrimSpace(strings.ToUpper(input)),
		}
	}
	negative := func(input string) test {
		return test{input: input}
	}

	positiveTestCases := []test{
		{input: "TIMESTAMP_TZ(4)", expectedPrecision: 4, expectedUnderlyingType: "TIMESTAMP_TZ"},
		{input: "timestamp with time zone(5)", expectedPrecision: 5, expectedUnderlyingType: "TIMESTAMP WITH TIME ZONE"},
		{input: "TIMESTAMP_TZ(   2   )", expectedPrecision: 2, expectedUnderlyingType: "TIMESTAMP_TZ"},
		{input: "    TIMESTAMP_TZ   (   7   )    ", expectedPrecision: 7, expectedUnderlyingType: "TIMESTAMP_TZ"},
		{input: fmt.Sprintf("TIMESTAMP_TZ(%d)", DefaultTimestampPrecision), expectedPrecision: DefaultTimestampPrecision, expectedUnderlyingType: "TIMESTAMP_TZ"},

		defaults("   TIMESTAMP_TZ   "),
		defaults("TIMESTAMP_TZ"),
		defaults("TIMESTAMPTZ"),
		defaults("TIMESTAMP WITH TIME ZONE"),
		defaults("timestamp_tz"),
		defaults("timestamptz"),
		defaults("timestamp with time zone"),
	}

	negativeTestCases := []test{
		negative("TIMESTAMP_TZ(38, 0)"),
		negative("TIMESTAMP_TZ(38, 2)"),
		negative("TIMESTAMP_TZ()"),
		negative("T I M E S T A M P _ T Z"),
		negative("other"),
		negative("other(3)"),
	}

	for _, tc := range positiveTestCases {
		t.Run(tc.input, func(t *testing.T) {
			parsed, err := ParseDataType(tc.input)

			require.NoError(t, err)
			require.IsType(t, &TimestampTzDataType{}, parsed)

			assert.Equal(t, tc.expectedPrecision, parsed.(*TimestampTzDataType).size)
			assert.Equal(t, tc.expectedUnderlyingType, parsed.(*TimestampTzDataType).underlyingType)

			assert.Equal(t, TimestampTzLegacyDataType, parsed.ToLegacyDataTypeSql())
			assert.Equal(t, fmt.Sprintf("%s(%d)", parsed.(*TimestampTzDataType).underlyingType, parsed.(*TimestampTzDataType).size), parsed.ToSql())
			assert.Equal(t, fmt.Sprintf("%s(%d)", TimestampTzLegacyDataType, parsed.(*TimestampTzDataType).size), parsed.Canonical())
		})
	}

	for _, tc := range negativeTestCases {
		t.Run(tc.input, func(t *testing.T) {
			parsed, err := ParseDataType(tc.input)

			require.Error(t, err)
			require.Nil(t, parsed)
		})
	}
}

func Test_ParseDataType_Variant(t *testing.T) {
	type test struct {
		input                  string
		expectedUnderlyingType string
	}
	defaults := func(input string) test {
		return test{
			input:                  input,
			expectedUnderlyingType: strings.TrimSpace(strings.ToUpper(input)),
		}
	}
	negative := func(input string) test {
		return test{input: input}
	}

	positiveTestCases := []test{
		defaults("   VARIANT   "),
		defaults("VARIANT"),
		defaults("variant"),
	}

	negativeTestCases := []test{
		negative("VARIANT(38, 0)"),
		negative("VARIANT(38, 2)"),
		negative("VARIANT(38)"),
		negative("VARIANT()"),
		negative("V A R I A N T"),
		negative("other"),
	}

	for _, tc := range positiveTestCases {
		t.Run(tc.input, func(t *testing.T) {
			parsed, err := ParseDataType(tc.input)

			require.NoError(t, err)
			require.IsType(t, &VariantDataType{}, parsed)

			assert.Equal(t, tc.expectedUnderlyingType, parsed.(*VariantDataType).underlyingType)

			assert.Equal(t, VariantLegacyDataType, parsed.ToLegacyDataTypeSql())
			assert.Equal(t, tc.expectedUnderlyingType, parsed.ToSql())
			assert.Equal(t, VariantLegacyDataType, parsed.Canonical())
		})
	}

	for _, tc := range negativeTestCases {
		t.Run(tc.input, func(t *testing.T) {
			parsed, err := ParseDataType(tc.input)

			require.Error(t, err)
			require.Nil(t, parsed)
		})
	}
}

func Test_ParseDataType_Object(t *testing.T) {
	type test struct {
		input                  string
		expectedUnderlyingType string
	}
	defaults := func(input string) test {
		return test{
			input:                  input,
			expectedUnderlyingType: strings.TrimSpace(strings.ToUpper(input)),
		}
	}
	negative := func(input string) test {
		return test{input: input}
	}

	positiveTestCases := []test{
		defaults("   OBJECT   "),
		defaults("OBJECT"),
		defaults("object"),
	}

	negativeTestCases := []test{
		negative("OBJECT(38, 0)"),
		negative("OBJECT(38, 2)"),
		negative("OBJECT(38)"),
		negative("O B J E C T"),
		negative("OBJECTS"),
		negative("other"),
		// structured
		negative("OBJECT("),
		negative("OBJECT)"),
		negative("OBJECT(a NUMBER"),
		negative("OBJECT a NUMBER)"),
		negative("OBJECT(a NUMBER))"),
		negative("OBJECT(a)"),
		negative("OBJECT(NUMBER)"),
		negative("OBJECT(a NOT NULL)"),
		negative("OBJECT(a other)"),
		negative("OBJECT(a NUMBER(x))"),
		negative("OBJECT(a NUMBER,)"),
		negative("OBJECT(, a NUMBER)"),
		negative("OBJECT(a NUMBER b VARCHAR)"),
		negative("OBJECT(a NUMBER NULL)"),
		negative("OBJECT(a NUMBER NOT NULL NOT NULL)"),
		negative("OBJECT(a TABLE(b NUMBER))"),
		negative("OBJECT(a OBJECT(b other))"),
		negative("ARRAY(OBJECT(a))"),
	}

	for _, tc := range positiveTestCases {
		t.Run(tc.input, func(t *testing.T) {
			parsed, err := ParseDataType(tc.input)

			require.NoError(t, err)
			require.IsType(t, &ObjectDataType{}, parsed)

			assert.Equal(t, tc.expectedUnderlyingType, parsed.(*ObjectDataType).underlyingType)
			assert.False(t, parsed.(*ObjectDataType).structured)
			assert.Nil(t, parsed.(*ObjectDataType).fields)

			assert.Equal(t, ObjectLegacyDataType, parsed.ToLegacyDataTypeSql())
			assert.Equal(t, tc.expectedUnderlyingType, parsed.ToSql())
			assert.Equal(t, ObjectLegacyDataType, parsed.Canonical())
		})
	}

	for _, tc := range negativeTestCases {
		t.Run(tc.input, func(t *testing.T) {
			parsed, err := ParseDataType(tc.input)

			require.Error(t, err)
			require.Nil(t, parsed)
		})
	}
}

func Test_ParseDataType_StructuredObject(t *testing.T) {
	type field struct {
		Name    string
		Type    string
		NotNull bool
	}
	type test struct {
		input             string
		expectedFields    []field
		expectedSql       string
		expectedCanonical string
	}

	positiveTestCases := []test{
		{
			input:             "OBJECT()",
			expectedFields:    []field{},
			expectedSql:       "OBJECT()",
			expectedCanonical: "OBJECT()",
		},
		{
			input:             "object()",
			expectedFields:    []field{},
			expectedSql:       "OBJECT()",
			expectedCanonical: "OBJECT()",
		},
		{
			input:             "OBJECT (  	 )",
			expectedFields:    []field{},
			expectedSql:       "OBJECT()",
			expectedCanonical: "OBJECT()",
		},
		{
			input:             "OBJECT(a NUMBER)",
			expectedFields:    []field{{"a", "NUMBER", false}},
			expectedSql:       "OBJECT(a NUMBER(38, 0))",
			expectedCanonical: "OBJECT(a NUMBER(38,0))",
		},
		{
			input:             "OBJECT(A NUMBER)",
			expectedFields:    []field{{"A", "NUMBER", false}},
			expectedSql:       "OBJECT(A NUMBER(38, 0))",
			expectedCanonical: "OBJECT(A NUMBER(38,0))",
		},
		{
			input:             "object(MixedCase int)",
			expectedFields:    []field{{"MixedCase", "INT", false}},
			expectedSql:       "OBJECT(MixedCase INT)",
			expectedCanonical: "OBJECT(MixedCase NUMBER(38,0))",
		},
		{
			input:             "OBJECT(str VARCHAR NOT NULL, num NUMBER(38,0))",
			expectedFields:    []field{{"str", "VARCHAR", true}, {"num", "NUMBER(38,0)", false}},
			expectedSql:       fmt.Sprintf("OBJECT(str VARCHAR(%d) NOT NULL, num NUMBER(38, 0))", DefaultVarcharLength),
			expectedCanonical: fmt.Sprintf("OBJECT(str VARCHAR(%d) NOT NULL, num NUMBER(38,0))", DefaultVarcharLength),
		},
		{
			input:             "OBJECT(city VARCHAR(100), zipcode NUMBER(10, 2) not null)",
			expectedFields:    []field{{"city", "VARCHAR(100)", false}, {"zipcode", "NUMBER(10, 2)", true}},
			expectedSql:       "OBJECT(city VARCHAR(100), zipcode NUMBER(10, 2) NOT NULL)",
			expectedCanonical: "OBJECT(city VARCHAR(100), zipcode NUMBER(10,2) NOT NULL)",
		},
		{
			input:             "  OBJECT  (  a   DOUBLE PRECISION   NOT   NULL ,	b  TIMESTAMP WITH LOCAL TIME ZONE(3)  )  ",
			expectedFields:    []field{{"a", "DOUBLE PRECISION", true}, {"b", "TIMESTAMP WITH LOCAL TIME ZONE(3)", false}},
			expectedSql:       "OBJECT(a DOUBLE PRECISION NOT NULL, b TIMESTAMP WITH LOCAL TIME ZONE(3))",
			expectedCanonical: "OBJECT(a FLOAT NOT NULL, b TIMESTAMP_LTZ(3))",
		},
		{
			input:             "OBJECT(a VARIANT, b ARRAY, c OBJECT)",
			expectedFields:    []field{{"a", "VARIANT", false}, {"b", "ARRAY", false}, {"c", "OBJECT", false}},
			expectedSql:       "OBJECT(a VARIANT, b ARRAY, c OBJECT)",
			expectedCanonical: "OBJECT(a VARIANT, b ARRAY, c OBJECT)",
		},
		{
			input:             "OBJECT(v VECTOR(FLOAT, 256))",
			expectedFields:    []field{{"v", "VECTOR(FLOAT, 256)", false}},
			expectedSql:       "OBJECT(v VECTOR(FLOAT, 256))",
			expectedCanonical: "OBJECT(v VECTOR(FLOAT, 256))",
		},
		// nested structured types
		{
			input:             "OBJECT(city VARCHAR(10), zipcode NUMBER, val ARRAY(BOOLEAN))",
			expectedFields:    []field{{"city", "VARCHAR(10)", false}, {"zipcode", "NUMBER", false}, {"val", "ARRAY(BOOLEAN)", false}},
			expectedSql:       "OBJECT(city VARCHAR(10), zipcode NUMBER(38, 0), val ARRAY(BOOLEAN))",
			expectedCanonical: "OBJECT(city VARCHAR(10), zipcode NUMBER(38,0), val ARRAY(BOOLEAN))",
		},
		{
			input:             "OBJECT(a ARRAY(INT NOT NULL) NOT NULL)",
			expectedFields:    []field{{"a", "ARRAY(INT NOT NULL)", true}},
			expectedSql:       "OBJECT(a ARRAY(INT NOT NULL) NOT NULL)",
			expectedCanonical: "OBJECT(a ARRAY(NUMBER(38,0) NOT NULL) NOT NULL)",
		},
		{
			input:             "OBJECT(inner OBJECT(x INT, y INT NOT NULL), empty OBJECT())",
			expectedFields:    []field{{"inner", "OBJECT(x INT, y INT NOT NULL)", false}, {"empty", "OBJECT()", false}},
			expectedSql:       "OBJECT(inner OBJECT(x INT, y INT NOT NULL), empty OBJECT())",
			expectedCanonical: "OBJECT(inner OBJECT(x NUMBER(38,0), y NUMBER(38,0) NOT NULL), empty OBJECT())",
		},
		// keys are case-sensitive
		{
			input:             "OBJECT(a INT, A INT)",
			expectedFields:    []field{{"a", "INT", false}, {"A", "INT", false}},
			expectedSql:       "OBJECT(a INT, A INT)",
			expectedCanonical: "OBJECT(a NUMBER(38,0), A NUMBER(38,0))",
		},
	}

	for _, tc := range positiveTestCases {
		t.Run(tc.input, func(t *testing.T) {
			parsed, err := ParseDataType(tc.input)

			require.NoError(t, err)
			require.IsType(t, &ObjectDataType{}, parsed)

			objectType := parsed.(*ObjectDataType)
			assert.Equal(t, ObjectLegacyDataType, objectType.underlyingType)
			assert.True(t, objectType.structured)
			require.Len(t, objectType.fields, len(tc.expectedFields))
			for i, f := range tc.expectedFields {
				parsedField := objectType.fields[i]
				assert.Equal(t, f.Name, parsedField.Name)
				assert.Equal(t, f.NotNull, parsedField.NotNull)
				expectedType, err := ParseDataType(f.Type)
				require.NoError(t, err)
				assert.Equal(t, expectedType.ToSql(), parsedField.DataType.ToSql())
			}

			assert.Equal(t, ObjectLegacyDataType, parsed.ToLegacyDataTypeSql())
			assert.Equal(t, tc.expectedSql, parsed.ToSql())
			assert.Equal(t, tc.expectedCanonical, parsed.Canonical())
		})
	}
}

func Test_ParseDataType_Array(t *testing.T) {
	type test struct {
		input                  string
		expectedUnderlyingType string
	}
	defaults := func(input string) test {
		return test{
			input:                  input,
			expectedUnderlyingType: strings.TrimSpace(strings.ToUpper(input)),
		}
	}
	negative := func(input string) test {
		return test{input: input}
	}

	positiveTestCases := []test{
		defaults("   ARRAY   "),
		defaults("ARRAY"),
		defaults("array"),
	}

	negativeTestCases := []test{
		negative("ARRAY(38, 0)"),
		negative("ARRAY(38, 2)"),
		negative("ARRAY(38)"),
		negative("ARRAY()"),
		negative("ARRAY(   )"),
		negative("A R R A Y"),
		negative("ARRAYS"),
		negative("other"),
		// structured
		negative("ARRAY(NUMBER"),
		negative("ARRAY NUMBER)"),
		negative("ARRAY(NUMBER))"),
		negative("ARRAY((NUMBER)"),
		negative("ARRAY(NUMBER, VARCHAR)"),
		negative("ARRAY(other)"),
		negative("ARRAY(NOT NULL)"),
		negative("ARRAY(NUMBER NULL)"),
		negative("ARRAY(NUMBER NOT)"),
		negative("ARRAY(NUMBER NOTNULL)"),
		negative("ARRAY(NUMBER NOT NULL NOT NULL)"),
		negative("ARRAY(NUMBER(x))"),
		negative("ARRAY(ARRAY(other))"),
		negative("ARRAY(TABLE(A NUMBER))"),
	}

	for _, tc := range positiveTestCases {
		t.Run(tc.input, func(t *testing.T) {
			parsed, err := ParseDataType(tc.input)

			require.NoError(t, err)
			require.IsType(t, &ArrayDataType{}, parsed)

			assert.Equal(t, tc.expectedUnderlyingType, parsed.(*ArrayDataType).underlyingType)
			assert.False(t, parsed.(*ArrayDataType).IsStructured())
			assert.Nil(t, parsed.(*ArrayDataType).elementType)
			assert.False(t, parsed.(*ArrayDataType).elementNotNull)

			assert.Equal(t, ArrayLegacyDataType, parsed.ToLegacyDataTypeSql())
			assert.Equal(t, tc.expectedUnderlyingType, parsed.ToSql())
			assert.Equal(t, ArrayLegacyDataType, parsed.Canonical())
		})
	}

	for _, tc := range negativeTestCases {
		t.Run(tc.input, func(t *testing.T) {
			parsed, err := ParseDataType(tc.input)

			require.Error(t, err)
			require.Nil(t, parsed)
		})
	}
}

func Test_ParseDataType_StructuredArray(t *testing.T) {
	type test struct {
		input                  string
		expectedElementType    string
		expectedElementNotNull bool
		expectedSql            string
		expectedCanonical      string
	}

	positiveTestCases := []test{
		{input: "ARRAY(NUMBER)", expectedElementType: "NUMBER", expectedSql: "ARRAY(NUMBER(38, 0))", expectedCanonical: "ARRAY(NUMBER(38,0))"},
		{input: "array(number)", expectedElementType: "NUMBER", expectedSql: "ARRAY(NUMBER(38, 0))", expectedCanonical: "ARRAY(NUMBER(38,0))"},
		{input: "ARRAY(NUMBER(38,0))", expectedElementType: "NUMBER(38,0)", expectedSql: "ARRAY(NUMBER(38, 0))", expectedCanonical: "ARRAY(NUMBER(38,0))"},
		{input: "ARRAY(NUMBER(10, 2))", expectedElementType: "NUMBER(10, 2)", expectedSql: "ARRAY(NUMBER(10, 2))", expectedCanonical: "ARRAY(NUMBER(10,2))"},
		{input: "ARRAY(INT)", expectedElementType: "INT", expectedSql: "ARRAY(INT)", expectedCanonical: "ARRAY(NUMBER(38,0))"},
		{input: "ARRAY(VARCHAR)", expectedElementType: "VARCHAR", expectedSql: fmt.Sprintf("ARRAY(VARCHAR(%d))", DefaultVarcharLength), expectedCanonical: fmt.Sprintf("ARRAY(VARCHAR(%d))", DefaultVarcharLength)},
		{input: "ARRAY(VARCHAR(100))", expectedElementType: "VARCHAR(100)", expectedSql: "ARRAY(VARCHAR(100))", expectedCanonical: "ARRAY(VARCHAR(100))"},
		{input: "ARRAY(DOUBLE PRECISION)", expectedElementType: "DOUBLE PRECISION", expectedSql: "ARRAY(DOUBLE PRECISION)", expectedCanonical: "ARRAY(FLOAT)"},
		{input: "ARRAY(TIMESTAMP WITH LOCAL TIME ZONE(3))", expectedElementType: "TIMESTAMP WITH LOCAL TIME ZONE(3)", expectedSql: "ARRAY(TIMESTAMP WITH LOCAL TIME ZONE(3))", expectedCanonical: "ARRAY(TIMESTAMP_LTZ(3))"},
		{input: "ARRAY(BOOLEAN)", expectedElementType: "BOOLEAN", expectedSql: "ARRAY(BOOLEAN)", expectedCanonical: "ARRAY(BOOLEAN)"},
		{input: "ARRAY(VARIANT)", expectedElementType: "VARIANT", expectedSql: "ARRAY(VARIANT)", expectedCanonical: "ARRAY(VARIANT)"},
		{input: "ARRAY(OBJECT)", expectedElementType: "OBJECT", expectedSql: "ARRAY(OBJECT)", expectedCanonical: "ARRAY(OBJECT)"},
		{input: "ARRAY(VECTOR(INT, 3))", expectedElementType: "VECTOR(INT, 3)", expectedSql: "ARRAY(VECTOR(INT, 3))", expectedCanonical: "ARRAY(VECTOR(INT, 3))"},
		{input: "ARRAY(NUMBER NOT NULL)", expectedElementType: "NUMBER", expectedElementNotNull: true, expectedSql: "ARRAY(NUMBER(38, 0) NOT NULL)", expectedCanonical: "ARRAY(NUMBER(38,0) NOT NULL)"},
		{input: "array(number not null)", expectedElementType: "NUMBER", expectedElementNotNull: true, expectedSql: "ARRAY(NUMBER(38, 0) NOT NULL)", expectedCanonical: "ARRAY(NUMBER(38,0) NOT NULL)"},
		{input: "ARRAY(VARCHAR(10)   NOT   NULL)", expectedElementType: "VARCHAR(10)", expectedElementNotNull: true, expectedSql: "ARRAY(VARCHAR(10) NOT NULL)", expectedCanonical: "ARRAY(VARCHAR(10) NOT NULL)"},
		{input: "    ARRAY   (   NUMBER   )    ", expectedElementType: "NUMBER", expectedSql: "ARRAY(NUMBER(38, 0))", expectedCanonical: "ARRAY(NUMBER(38,0))"},
		// semi-structured array as the element type
		{input: "ARRAY(ARRAY)", expectedElementType: "ARRAY", expectedSql: "ARRAY(ARRAY)", expectedCanonical: "ARRAY(ARRAY)"},
		// nested structured arrays
		{input: "ARRAY(ARRAY(NUMBER))", expectedElementType: "ARRAY(NUMBER)", expectedSql: "ARRAY(ARRAY(NUMBER(38, 0)))", expectedCanonical: "ARRAY(ARRAY(NUMBER(38,0)))"},
		{input: "ARRAY(ARRAY(INT NOT NULL) NOT NULL)", expectedElementType: "ARRAY(INT NOT NULL)", expectedElementNotNull: true, expectedSql: "ARRAY(ARRAY(INT NOT NULL) NOT NULL)", expectedCanonical: "ARRAY(ARRAY(NUMBER(38,0) NOT NULL) NOT NULL)"},
		{input: "ARRAY(ARRAY(ARRAY(VARCHAR(5))))", expectedElementType: "ARRAY(ARRAY(VARCHAR(5)))", expectedSql: "ARRAY(ARRAY(ARRAY(VARCHAR(5))))", expectedCanonical: "ARRAY(ARRAY(ARRAY(VARCHAR(5))))"},
		// structured objects as the element type (keys keep their case)
		{input: "ARRAY(OBJECT())", expectedElementType: "OBJECT()", expectedSql: "ARRAY(OBJECT())", expectedCanonical: "ARRAY(OBJECT())"},
		{input: "array(object(city varchar(10), Zip int not null) not null)", expectedElementType: "OBJECT(city VARCHAR(10), Zip INT NOT NULL)", expectedElementNotNull: true, expectedSql: "ARRAY(OBJECT(city VARCHAR(10), Zip INT NOT NULL) NOT NULL)", expectedCanonical: "ARRAY(OBJECT(city VARCHAR(10), Zip NUMBER(38,0) NOT NULL) NOT NULL)"},
	}

	for _, tc := range positiveTestCases {
		t.Run(tc.input, func(t *testing.T) {
			parsed, err := ParseDataType(tc.input)

			require.NoError(t, err)
			require.IsType(t, &ArrayDataType{}, parsed)

			arrayType := parsed.(*ArrayDataType)
			assert.Equal(t, ArrayLegacyDataType, arrayType.underlyingType)
			assert.True(t, arrayType.IsStructured())
			assert.Equal(t, tc.expectedElementNotNull, arrayType.ElementNotNull())

			expectedElementType, err := ParseDataType(tc.expectedElementType)
			require.NoError(t, err)
			assert.True(t, AreTheSame(expectedElementType, arrayType.ElementType()))
			assert.Equal(t, expectedElementType.ToSql(), arrayType.ElementType().ToSql())

			assert.Equal(t, ArrayLegacyDataType, parsed.ToLegacyDataTypeSql())
			assert.Equal(t, tc.expectedSql, parsed.ToSql())
			assert.Equal(t, tc.expectedCanonical, parsed.Canonical())
		})
	}
}

func Test_ParseDataType_Map(t *testing.T) {
	type test struct {
		input                string
		expectedKeyType      string
		expectedValueType    string
		expectedValueNotNull bool
		expectedSql          string
		expectedCanonical    string
	}

	positiveTestCases := []test{
		{
			input:             "MAP(VARCHAR, VARCHAR)",
			expectedKeyType:   "VARCHAR",
			expectedValueType: "VARCHAR",
			expectedSql:       fmt.Sprintf("MAP(VARCHAR(%[1]d), VARCHAR(%[1]d))", DefaultVarcharLength),
			expectedCanonical: fmt.Sprintf("MAP(VARCHAR(%[1]d), VARCHAR(%[1]d))", DefaultVarcharLength),
		},
		{
			input:             "map(number, int)",
			expectedKeyType:   "NUMBER",
			expectedValueType: "INT",
			expectedSql:       "MAP(NUMBER(38, 0), INT)",
			expectedCanonical: "MAP(NUMBER(38,0), NUMBER(38,0))",
		},
		{
			input:                "MAP(VARCHAR(10), NUMBER(10, 2) NOT NULL)",
			expectedKeyType:      "VARCHAR(10)",
			expectedValueType:    "NUMBER(10, 2)",
			expectedValueNotNull: true,
			expectedSql:          "MAP(VARCHAR(10), NUMBER(10, 2) NOT NULL)",
			expectedCanonical:    "MAP(VARCHAR(10), NUMBER(10,2) NOT NULL)",
		},
		{
			input:                "  MAP  (  NUMBER(38,0)  ,	 DOUBLE PRECISION   not   null  )  ",
			expectedKeyType:      "NUMBER(38,0)",
			expectedValueType:    "DOUBLE PRECISION",
			expectedValueNotNull: true,
			expectedSql:          "MAP(NUMBER(38, 0), DOUBLE PRECISION NOT NULL)",
			expectedCanonical:    "MAP(NUMBER(38,0), FLOAT NOT NULL)",
		},
		{
			input:             "MAP(VARCHAR(5), VARIANT)",
			expectedKeyType:   "VARCHAR(5)",
			expectedValueType: "VARIANT",
			expectedSql:       "MAP(VARCHAR(5), VARIANT)",
			expectedCanonical: "MAP(VARCHAR(5), VARIANT)",
		},
		{
			input:             "MAP(VARCHAR(5), TIMESTAMP WITH LOCAL TIME ZONE(3))",
			expectedKeyType:   "VARCHAR(5)",
			expectedValueType: "TIMESTAMP WITH LOCAL TIME ZONE(3)",
			expectedSql:       "MAP(VARCHAR(5), TIMESTAMP WITH LOCAL TIME ZONE(3))",
			expectedCanonical: "MAP(VARCHAR(5), TIMESTAMP_LTZ(3))",
		},
		// nested structured types (object keys keep their case)
		{
			input:             "MAP(INT, ARRAY(INT NOT NULL))",
			expectedKeyType:   "INT",
			expectedValueType: "ARRAY(INT NOT NULL)",
			expectedSql:       "MAP(INT, ARRAY(INT NOT NULL))",
			expectedCanonical: "MAP(NUMBER(38,0), ARRAY(NUMBER(38,0) NOT NULL))",
		},
		{
			input:                "map(varchar(5), object(MixedCase int, b varchar(5) not null) not null)",
			expectedKeyType:      "VARCHAR(5)",
			expectedValueType:    "OBJECT(MixedCase INT, b VARCHAR(5) NOT NULL)",
			expectedValueNotNull: true,
			expectedSql:          "MAP(VARCHAR(5), OBJECT(MixedCase INT, b VARCHAR(5) NOT NULL) NOT NULL)",
			expectedCanonical:    "MAP(VARCHAR(5), OBJECT(MixedCase NUMBER(38,0), b VARCHAR(5) NOT NULL) NOT NULL)",
		},
		{
			input:             "MAP(INT, MAP(VARCHAR(5), BOOLEAN))",
			expectedKeyType:   "INT",
			expectedValueType: "MAP(VARCHAR(5), BOOLEAN)",
			expectedSql:       "MAP(INT, MAP(VARCHAR(5), BOOLEAN))",
			expectedCanonical: "MAP(NUMBER(38,0), MAP(VARCHAR(5), BOOLEAN))",
		},
	}

	negativeTestCases := []string{
		"MAP",
		"map",
		"MAP()",
		"MAP(   )",
		"MAPS",
		"M A P",
		"MAP(",
		"MAP)",
		"MAP(VARCHAR, INT",
		"MAP VARCHAR, INT)",
		"MAP(VARCHAR, INT))",
		"MAP(VARCHAR, INT) NOT NULL",
		"MAP(VARCHAR)",
		"MAP(VARCHAR INT)",
		"MAP(VARCHAR, INT, INT)",
		"MAP(, INT)",
		"MAP(VARCHAR, )",
		"MAP(VARCHAR, INT,)",
		"MAP(other, INT)",
		"MAP(VARCHAR, other)",
		"MAP(VARCHAR, NOT NULL)",
		"MAP(VARCHAR NOT NULL, INT)",
		"MAP(VARCHAR, INT NULL)",
		"MAP(VARCHAR, TABLE(a INT))",
		"MAP(VARCHAR, MAP(VARCHAR))",
	}

	for _, tc := range positiveTestCases {
		t.Run(tc.input, func(t *testing.T) {
			parsed, err := ParseDataType(tc.input)

			require.NoError(t, err)
			require.IsType(t, &MapDataType{}, parsed)

			mapType := parsed.(*MapDataType)
			assert.Equal(t, MapLegacyDataType, mapType.underlyingType)
			assert.Equal(t, tc.expectedValueNotNull, mapType.valueNotNull)

			expectedKeyType, err := ParseDataType(tc.expectedKeyType)
			require.NoError(t, err)
			assert.Equal(t, expectedKeyType, mapType.keyType)

			expectedValueType, err := ParseDataType(tc.expectedValueType)
			require.NoError(t, err)
			assert.Equal(t, expectedValueType, mapType.valueType)

			assert.Equal(t, MapLegacyDataType, parsed.ToLegacyDataTypeSql())
			assert.Equal(t, tc.expectedSql, parsed.ToSql())
			assert.Equal(t, tc.expectedCanonical, parsed.Canonical())
		})
	}

	for _, input := range negativeTestCases {
		t.Run(input, func(t *testing.T) {
			parsed, err := ParseDataType(input)

			require.Error(t, err)
			require.Nil(t, parsed)
		})
	}
}

func Test_ParseDataType_Geography(t *testing.T) {
	type test struct {
		input                  string
		expectedUnderlyingType string
	}
	defaults := func(input string) test {
		return test{
			input:                  input,
			expectedUnderlyingType: strings.TrimSpace(strings.ToUpper(input)),
		}
	}
	negative := func(input string) test {
		return test{input: input}
	}

	positiveTestCases := []test{
		defaults("   GEOGRAPHY   "),
		defaults("GEOGRAPHY"),
		defaults("geography"),
	}

	negativeTestCases := []test{
		negative("GEOGRAPHY(38, 0)"),
		negative("GEOGRAPHY(38, 2)"),
		negative("GEOGRAPHY(38)"),
		negative("GEOGRAPHY()"),
		negative("G E O G R A P H Y"),
		negative("other"),
	}

	for _, tc := range positiveTestCases {
		t.Run(tc.input, func(t *testing.T) {
			parsed, err := ParseDataType(tc.input)

			require.NoError(t, err)
			require.IsType(t, &GeographyDataType{}, parsed)

			assert.Equal(t, tc.expectedUnderlyingType, parsed.(*GeographyDataType).underlyingType)

			assert.Equal(t, GeographyLegacyDataType, parsed.ToLegacyDataTypeSql())
			assert.Equal(t, tc.expectedUnderlyingType, parsed.ToSql())
			assert.Equal(t, GeographyLegacyDataType, parsed.Canonical())
		})
	}

	for _, tc := range negativeTestCases {
		t.Run(tc.input, func(t *testing.T) {
			parsed, err := ParseDataType(tc.input)

			require.Error(t, err)
			require.Nil(t, parsed)
		})
	}
}

func Test_ParseDataType_Geometry(t *testing.T) {
	type test struct {
		input                  string
		expectedUnderlyingType string
	}
	defaults := func(input string) test {
		return test{
			input:                  input,
			expectedUnderlyingType: strings.TrimSpace(strings.ToUpper(input)),
		}
	}
	negative := func(input string) test {
		return test{input: input}
	}

	positiveTestCases := []test{
		defaults("   GEOMETRY   "),
		defaults("GEOMETRY"),
		defaults("geometry"),
	}

	negativeTestCases := []test{
		negative("GEOMETRY(38, 0)"),
		negative("GEOMETRY(38, 2)"),
		negative("GEOMETRY(38)"),
		negative("GEOMETRY()"),
		negative("G E O M E T R Y"),
		negative("other"),
	}

	for _, tc := range positiveTestCases {
		t.Run(tc.input, func(t *testing.T) {
			parsed, err := ParseDataType(tc.input)

			require.NoError(t, err)
			require.IsType(t, &GeometryDataType{}, parsed)

			assert.Equal(t, tc.expectedUnderlyingType, parsed.(*GeometryDataType).underlyingType)

			assert.Equal(t, GeometryLegacyDataType, parsed.ToLegacyDataTypeSql())
			assert.Equal(t, tc.expectedUnderlyingType, parsed.ToSql())
			assert.Equal(t, GeometryLegacyDataType, parsed.Canonical())
		})
	}

	for _, tc := range negativeTestCases {
		t.Run(tc.input, func(t *testing.T) {
			parsed, err := ParseDataType(tc.input)

			require.Error(t, err)
			require.Nil(t, parsed)
		})
	}
}

func Test_ParseDataType_Uuid(t *testing.T) {
	type test struct {
		input                  string
		expectedUnderlyingType string
	}
	defaults := func(input string) test {
		return test{
			input:                  input,
			expectedUnderlyingType: strings.TrimSpace(strings.ToUpper(input)),
		}
	}
	negative := func(input string) test {
		return test{input: input}
	}

	positiveTestCases := []test{
		defaults("   UUID   "),
		defaults("UUID"),
		defaults("uuid"),
		defaults("  uuid \t "),
	}

	negativeTestCases := []test{
		negative("UUID(38, 0)"),
		negative("UUID(38)"),
		negative("UUID()"),
		negative("U U I D"),
		negative("UUIDX"),
	}

	for _, tc := range positiveTestCases {
		t.Run(tc.input, func(t *testing.T) {
			parsed, err := ParseDataType(tc.input)

			require.NoError(t, err)
			require.IsType(t, &UuidDataType{}, parsed)

			assert.Equal(t, tc.expectedUnderlyingType, parsed.(*UuidDataType).underlyingType)

			assert.Equal(t, UuidLegacyDataType, parsed.ToLegacyDataTypeSql())
			assert.Equal(t, tc.expectedUnderlyingType, parsed.ToSql())
			assert.Equal(t, UuidLegacyDataType, parsed.Canonical())
			assert.Equal(t, tc.expectedUnderlyingType, parsed.ToSqlWithoutUnknowns())
		})
	}

	for _, tc := range negativeTestCases {
		t.Run(tc.input, func(t *testing.T) {
			parsed, err := ParseDataType(tc.input)

			require.Error(t, err)
			require.Nil(t, parsed)
		})
	}
}

func Test_ParseDataType_UuidInStructuredTypes(t *testing.T) {
	for _, input := range []string{"ARRAY(UUID)", "ARRAY(UUID NOT NULL)", "OBJECT(a UUID)", "OBJECT(a UUID NOT NULL)", "MAP(VARCHAR, UUID)", "MAP(VARCHAR, UUID NOT NULL)"} {
		t.Run(input, func(t *testing.T) {
			parsed, err := ParseDataType(input)
			require.NoError(t, err)
			assert.Equal(t, input, parsed.ToSqlWithoutUnknowns())
		})
	}
}

func Test_ParseDataType_Vector(t *testing.T) {
	type test struct {
		input             string
		expectedInnerType string
		expectedDimension int
	}
	negative := func(input string) test {
		return test{input: input}
	}

	positiveTestCases := []test{
		{input: "VECTOR(INT, 2)", expectedInnerType: "INT", expectedDimension: 2},
		{input: "VECTOR(FLOAT, 2)", expectedInnerType: "FLOAT", expectedDimension: 2},
		{input: "VeCtOr   ( InT    ,     40     )", expectedInnerType: "INT", expectedDimension: 40},
		{input: "      VECTOR   ( INT    ,     40     )", expectedInnerType: "INT", expectedDimension: 40},
	}

	negativeTestCases := []test{
		negative("VECTOR(1, 2)"),
		negative("VECTOR(1)"),
		negative("VECTOR(2, INT)"),
		negative("VECTOR()"),
		negative("VECTOR"),
		negative("VECTOR(INT, 2, 3)"),
		negative("VECTOR(INT)"),
		negative("VECTOR(x, 2)"),
		negative("VECTOR("),
		negative("VECTOR)"),
		negative("VEC TOR"),
	}

	for _, tc := range positiveTestCases {
		t.Run(tc.input, func(t *testing.T) {
			parsed, err := ParseDataType(tc.input)

			require.NoError(t, err)
			require.IsType(t, &VectorDataType{}, parsed)

			assert.Equal(t, tc.expectedInnerType, parsed.(*VectorDataType).innerType)
			assert.Equal(t, tc.expectedDimension, parsed.(*VectorDataType).dimension)
			assert.Equal(t, "VECTOR", parsed.(*VectorDataType).underlyingType)

			assert.Equal(t, fmt.Sprintf("%s(%s, %d)", parsed.(*VectorDataType).underlyingType, parsed.(*VectorDataType).innerType, parsed.(*VectorDataType).dimension), parsed.ToLegacyDataTypeSql())
			assert.Equal(t, fmt.Sprintf("%s(%s, %d)", parsed.(*VectorDataType).underlyingType, parsed.(*VectorDataType).innerType, parsed.(*VectorDataType).dimension), parsed.ToSql())
			assert.Equal(t, fmt.Sprintf("%s(%s, %d)", parsed.(*VectorDataType).underlyingType, parsed.(*VectorDataType).innerType, parsed.(*VectorDataType).dimension), parsed.Canonical())
		})
	}

	for _, tc := range negativeTestCases {
		t.Run(tc.input, func(t *testing.T) {
			parsed, err := ParseDataType(tc.input)

			require.Error(t, err)
			require.Nil(t, parsed)
		})
	}
}

func Test_ParseDataType_Table(t *testing.T) {
	type column struct {
		Name string
		Type string
	}
	type test struct {
		input           string
		expectedColumns []column
	}

	positiveTestCases := []test{
		{input: "TABLE()", expectedColumns: []column{}},
		{input: "TABLE ()", expectedColumns: []column{}},
		{input: "TABLE ( 	 )", expectedColumns: []column{}},
		{input: "TABLE(arg_name NUMBER)", expectedColumns: []column{{"arg_name", "NUMBER"}}},
		{input: "TABLE(arg_name double precision, arg_name_2 NUMBER)", expectedColumns: []column{{"arg_name", "double precision"}, {"arg_name_2", "NUMBER"}}},
		{input: "TABLE(arg_name NUMBER(38))", expectedColumns: []column{{"arg_name", "NUMBER(38)"}}},
		{input: "TABLE(arg_name NUMBER(38), arg_name_2 VARCHAR)", expectedColumns: []column{{"arg_name", "NUMBER(38)"}, {"arg_name_2", "VARCHAR"}}},
		{input: "TABLE(arg_name number, second float, third GEOGRAPHY)", expectedColumns: []column{{"arg_name", "number"}, {"second", "float"}, {"third", "GEOGRAPHY"}}},
		{input: "TABLE  (		arg_name 		varchar, 		second 	date, third TIME 			)", expectedColumns: []column{{"arg_name", "varchar"}, {"second", "date"}, {"third", "time"}}},
		// parametrized column types
		{input: "TABLE(A NUMBER(38,0))", expectedColumns: []column{{"A", "NUMBER(38,0)"}}},
		{input: "TABLE(A NUMBER(38,0), B VARCHAR)", expectedColumns: []column{{"A", "NUMBER(38,0)"}, {"B", "VARCHAR"}}},
		{input: "TABLE(O_ERR_CODE NUMBER(38,0), O_ERR_SEVERITY VARCHAR)", expectedColumns: []column{{"O_ERR_CODE", "NUMBER(38,0)"}, {"O_ERR_SEVERITY", "VARCHAR"}}},
		{input: "TABLE(A NUMBER(10,2), B NUMBER(38,0), C TEXT)", expectedColumns: []column{{"A", "NUMBER(10,2)"}, {"B", "NUMBER(38,0)"}, {"C", "TEXT"}}},
		{input: "TABLE(A VARCHAR(100), B NUMBER(5,2))", expectedColumns: []column{{"A", "VARCHAR(100)"}, {"B", "NUMBER(5,2)"}}},
		{input: "TABLE(A VECTOR(FLOAT, 256), B NUMBER)", expectedColumns: []column{{"A", "VECTOR(FLOAT, 256)"}, {"B", "NUMBER"}}},
		{input: "TABLE(A ARRAY(NUMBER(38,0) NOT NULL), B ARRAY)", expectedColumns: []column{{"A", "ARRAY(NUMBER(38,0) NOT NULL)"}, {"B", "ARRAY"}}},
		{input: "TABLE(A OBJECT(city VARCHAR, zip NUMBER NOT NULL), B OBJECT)", expectedColumns: []column{{"A", "OBJECT(city VARCHAR, zip NUMBER NOT NULL)"}, {"B", "OBJECT"}}},
		{input: "TABLE(A MAP(VARCHAR, NUMBER NOT NULL), B MAP(INT, ARRAY))", expectedColumns: []column{{"A", "MAP(VARCHAR, NUMBER NOT NULL)"}, {"B", "MAP(INT, ARRAY)"}}},
		// type-only columns (abbreviated argument/grant form)
		{input: "TABLE(DATE)", expectedColumns: []column{{"", "DATE"}}},
		{input: "TABLE(INT)", expectedColumns: []column{{"", "INT"}}},
		{input: "TABLE(INT, INT)", expectedColumns: []column{{"", "INT"}, {"", "INT"}}},
		{input: "TABLE(NUMBER(38,0))", expectedColumns: []column{{"", "NUMBER(38,0)"}}},
		{input: "TABLE(DATE, NUMBER)", expectedColumns: []column{{"", "DATE"}, {"", "NUMBER"}}},
		{input: "TABLE(ARRAY(VARCHAR), NUMBER)", expectedColumns: []column{{"", "ARRAY(VARCHAR)"}, {"", "NUMBER"}}},
		// TODO [SNOW-2054316]: Support nested tables, e.g. TABLE(ARG NUMBER, NESTED TABLE(A VARCHAR, B GEOMETRY))
		// TODO [SNOW-2054316]: Support complex argument names (with quotes / spaces / special characters / etc)
	}

	negativeTestCases := []test{
		{input: "TABLE())"},
		{input: "TABLE(1, 2)"},
		{input: "TABLE(a b)"},
		{input: "TABLE(1)"},
		{input: "TABLE(2, INT)"},
		{input: "TABLE"},
		{input: "TABLE(INT, 2, 3)"},
		{input: "TABLE(x, 2)"},
		{input: "TABLE("},
		{input: "TABLE)"},
		{input: "TA BLE"},
	}

	for _, tc := range positiveTestCases {
		t.Run(tc.input, func(t *testing.T) {
			parsed, err := ParseDataType(tc.input)

			require.NoError(t, err)
			require.IsType(t, &TableDataType{}, parsed)

			assert.Equal(t, "TABLE", parsed.(*TableDataType).underlyingType)
			assert.Len(t, parsed.(*TableDataType).columns, len(tc.expectedColumns))
			for i, column := range tc.expectedColumns {
				assert.Equal(t, column.Name, parsed.(*TableDataType).columns[i].name)
				parsedType, err := ParseDataType(column.Type)
				require.NoError(t, err)
				assert.Equal(t, parsedType.ToLegacyDataTypeSql(), parsed.(*TableDataType).columns[i].dataType.ToLegacyDataTypeSql())
			}

			legacyColumns := strings.Join(collections.Map(tc.expectedColumns, func(col column) string {
				parsedType, err := ParseDataType(col.Type)
				require.NoError(t, err)
				if col.Name == "" {
					return parsedType.ToLegacyDataTypeSql()
				}
				return fmt.Sprintf("%s %s", col.Name, parsedType.ToLegacyDataTypeSql())
			}), ", ")
			assert.Equal(t, fmt.Sprintf("TABLE(%s)", legacyColumns), parsed.ToLegacyDataTypeSql())

			canonicalColumns := strings.Join(collections.Map(tc.expectedColumns, func(col column) string {
				parsedType, err := ParseDataType(col.Type)
				require.NoError(t, err)
				if col.Name == "" {
					return parsedType.Canonical()
				}
				return fmt.Sprintf("%s %s", col.Name, parsedType.Canonical())
			}), ", ")
			assert.Equal(t, fmt.Sprintf("TABLE(%s)", canonicalColumns), parsed.Canonical())

			columns := strings.Join(collections.Map(tc.expectedColumns, func(col column) string {
				parsedType, err := ParseDataType(col.Type)
				require.NoError(t, err)
				if col.Name == "" {
					return parsedType.ToSql()
				}
				return fmt.Sprintf("%s %s", col.Name, parsedType.ToSql())
			}), ", ")
			assert.Equal(t, fmt.Sprintf("TABLE(%s)", columns), parsed.ToSql())
		})
	}

	for _, tc := range negativeTestCases {
		t.Run("negative: "+tc.input, func(t *testing.T) {
			parsed, err := ParseDataType(tc.input)

			require.Error(t, err)
			require.Nil(t, parsed)
		})
	}
}

func Test_AreTheSame(t *testing.T) {
	// empty d1/d2 means nil DataType input
	type test struct {
		d1              string
		d2              string
		expectedOutcome bool
	}

	testCases := []test{
		{d1: "", d2: "", expectedOutcome: true},
		{d1: "", d2: "NUMBER", expectedOutcome: false},
		{d1: "NUMBER", d2: "", expectedOutcome: false},

		{d1: "UUID", d2: "UUID", expectedOutcome: true},
		{d1: "UUID", d2: "uuid", expectedOutcome: true},
		{d1: "UUID", d2: "VARCHAR", expectedOutcome: false},
		{d1: "DECFLOAT(20)", d2: "DECFLOAT(21)", expectedOutcome: false},
		{d1: "DECFLOAT(38)", d2: "DECFLOAT(38)", expectedOutcome: true},
		{d1: "DECFLOAT", d2: "DECFLOAT(38)", expectedOutcome: true},
		{d1: "DECFLOAT", d2: fmt.Sprintf("DECFLOAT(%d)", DefaultDecfloatPrecision), expectedOutcome: true},
		{d1: "NUMBER(20)", d2: "NUMBER(20, 2)", expectedOutcome: false},
		{d1: "NUMBER(20, 1)", d2: "NUMBER(20, 2)", expectedOutcome: false},
		{d1: "NUMBER", d2: "NUMBER(20, 2)", expectedOutcome: false},
		{d1: "NUMBER", d2: fmt.Sprintf("NUMBER(%d, %d)", DefaultNumberPrecision, DefaultNumberScale), expectedOutcome: true},
		{d1: fmt.Sprintf("NUMBER(%d)", DefaultNumberPrecision), d2: fmt.Sprintf("NUMBER(%d, %d)", DefaultNumberPrecision, DefaultNumberScale), expectedOutcome: true},
		{d1: "NUMBER", d2: "NUMBER", expectedOutcome: true},
		{d1: "NUMBER(20)", d2: "NUMBER(20)", expectedOutcome: true},
		{d1: "NUMBER(20, 2)", d2: "NUMBER(20, 2)", expectedOutcome: true},
		{d1: "INT", d2: "NUMBER", expectedOutcome: true},
		{d1: "INT", d2: fmt.Sprintf("NUMBER(%d, %d)", DefaultNumberPrecision, DefaultNumberScale), expectedOutcome: true},
		{d1: "INT", d2: "NUMBER(20)", expectedOutcome: false},
		{d1: "NUMBER", d2: "number", expectedOutcome: true},
		{d1: "NUMBER", d2: "DECIMAL", expectedOutcome: true},
		{d1: "NUMBER(30)", d2: "DECIMAL(30)", expectedOutcome: true},
		{d1: "NUMBER", d2: "DECIMAL(30)", expectedOutcome: false},
		{d1: "NUMBER(35)", d2: "NUMBER(30)", expectedOutcome: false},
		{d1: "NUMBER(30, 2)", d2: "DECIMAL(30, 1)", expectedOutcome: false},
		{d1: "NUMBER(30)", d2: fmt.Sprintf("DECIMAL(30, %d)", DefaultNumberScale), expectedOutcome: true},
		{d1: "NUMBER(30)", d2: "DECIMAL(30, 3)", expectedOutcome: false},
		{d1: "NUMBER", d2: fmt.Sprintf("DECIMAL(%d, 2)", DefaultNumberPrecision), expectedOutcome: false},
		{d1: "NUMBER", d2: "VARCHAR", expectedOutcome: false},
		{d1: "VARCHAR", d2: "TEXT", expectedOutcome: true},
		{d1: "VARCHAR(30)", d2: "TEXT(30)", expectedOutcome: true},
		{d1: "VARCHAR(30)", d2: "TEXT(40)", expectedOutcome: false},
		{d1: "VARCHAR", d2: fmt.Sprintf("TEXT(%d)", DefaultVarcharLength), expectedOutcome: true},
		{d1: "VARCHAR", d2: "TEXT(40)", expectedOutcome: false},
		{d1: "FLOAT", d2: "DOUBLE", expectedOutcome: true},
		{d1: "NUMBER(20)", d2: "VARCHAR(20)", expectedOutcome: false},
		{d1: "CHAR", d2: "VARCHAR", expectedOutcome: false},
		{d1: "CHAR", d2: fmt.Sprintf("VARCHAR(%d)", DefaultCharLength), expectedOutcome: true},
		{d1: fmt.Sprintf("CHAR(%d)", DefaultVarcharLength), d2: "VARCHAR", expectedOutcome: true},
		{d1: "BINARY", d2: "BINARY", expectedOutcome: true},
		{d1: "BINARY", d2: "VARBINARY", expectedOutcome: true},
		{d1: "BINARY(20)", d2: "BINARY(20)", expectedOutcome: true},
		{d1: "BINARY(20)", d2: "BINARY(30)", expectedOutcome: false},
		{d1: "BINARY", d2: "BINARY(30)", expectedOutcome: false},
		{d1: fmt.Sprintf("BINARY(%d)", DefaultBinarySize), d2: "BINARY", expectedOutcome: true},
		{d1: "FLOAT", d2: "FLOAT4", expectedOutcome: true},
		{d1: "DOUBLE", d2: "FLOAT8", expectedOutcome: true},
		{d1: "DOUBLE PRECISION", d2: "REAL", expectedOutcome: true},
		{d1: "TIMESTAMPLTZ", d2: "TIMESTAMPNTZ", expectedOutcome: false},
		{d1: "TIMESTAMPLTZ", d2: "TIMESTAMPTZ", expectedOutcome: false},
		{d1: "TIMESTAMPLTZ", d2: fmt.Sprintf("TIMESTAMPLTZ(%d)", DefaultTimestampPrecision), expectedOutcome: true},
		{d1: "VECTOR(INT, 20)", d2: "VECTOR(INT, 20)", expectedOutcome: true},
		{d1: "VECTOR(INT, 20)", d2: "VECTOR(INT, 30)", expectedOutcome: false},
		{d1: "VECTOR(FLOAT, 20)", d2: "VECTOR(INT, 30)", expectedOutcome: false},
		{d1: "VECTOR(FLOAT, 20)", d2: "VECTOR(INT, 20)", expectedOutcome: false},
		{d1: "VECTOR(FLOAT, 20)", d2: "VECTOR(FLOAT, 20)", expectedOutcome: true},
		{d1: "VECTOR(FLOAT, 20)", d2: "FLOAT", expectedOutcome: false},
		{d1: "TIME", d2: "TIME", expectedOutcome: true},
		{d1: "TIME", d2: "TIME(5)", expectedOutcome: false},
		{d1: "TIME", d2: fmt.Sprintf("TIME(%d)", DefaultTimePrecision), expectedOutcome: true},
		{d1: "TABLE()", d2: "TABLE()", expectedOutcome: true},
		{d1: "TABLE(A NUMBER)", d2: "TABLE(B NUMBER)", expectedOutcome: false},
		{d1: "TABLE(A NUMBER)", d2: "TABLE(a NUMBER)", expectedOutcome: false},
		{d1: "TABLE(A NUMBER)", d2: "TABLE(A VARCHAR)", expectedOutcome: false},
		{d1: "TABLE(A NUMBER, B VARCHAR)", d2: "TABLE(A NUMBER, B VARCHAR)", expectedOutcome: true},
		{d1: "TABLE(A NUMBER, B NUMBER)", d2: "TABLE(A NUMBER, B VARCHAR)", expectedOutcome: false},
		{d1: "TABLE()", d2: "TABLE(A NUMBER)", expectedOutcome: false},
		{d1: "TABLE(A NUMBER(38,0), B VARCHAR(16777216))", d2: "TABLE(A NUMBER(38,0), B VARCHAR(16777216))", expectedOutcome: true},
		{d1: "TABLE(A NUMBER, B VARCHAR)", d2: "TABLE(A NUMBER(38,0), B VARCHAR(16777216))", expectedOutcome: true},
		{d1: "TABLE(A NUMBER(24,2), B VARCHAR)", d2: "TABLE(A NUMBER(24,2), B VARCHAR)", expectedOutcome: true},
		{d1: "TABLE(A NUMBER(24,2), B VARCHAR)", d2: "TABLE(A NUMBER(38,0), B VARCHAR)", expectedOutcome: false},
		{d1: "TABLE(A NUMBER(24,2), B VARCHAR(100))", d2: "TABLE(A NUMBER(24,2), B VARCHAR(200))", expectedOutcome: false},
		{d1: "ARRAY", d2: "ARRAY", expectedOutcome: true},
		{d1: "ARRAY", d2: "ARRAY(NUMBER)", expectedOutcome: false},
		{d1: "ARRAY(NUMBER)", d2: "ARRAY", expectedOutcome: false},
		{d1: "ARRAY(NUMBER)", d2: "ARRAY(NUMBER)", expectedOutcome: true},
		{d1: "ARRAY(NUMBER)", d2: "ARRAY(NUMBER(38,0))", expectedOutcome: true},
		{d1: "ARRAY(INT)", d2: "ARRAY(NUMBER(38,0))", expectedOutcome: true},
		{d1: "ARRAY(NUMBER)", d2: "ARRAY(NUMBER(20, 2))", expectedOutcome: false},
		{d1: "ARRAY(NUMBER)", d2: "ARRAY(VARCHAR)", expectedOutcome: false},
		{d1: "ARRAY(NUMBER)", d2: "ARRAY(NUMBER NOT NULL)", expectedOutcome: false},
		{d1: "ARRAY(NUMBER NOT NULL)", d2: "ARRAY(NUMBER(38,0) NOT NULL)", expectedOutcome: true},
		{d1: "ARRAY(ARRAY(NUMBER))", d2: "ARRAY(ARRAY(NUMBER(38,0)))", expectedOutcome: true},
		{d1: "ARRAY(ARRAY(NUMBER))", d2: "ARRAY(ARRAY)", expectedOutcome: false},
		{d1: "ARRAY(ARRAY(NUMBER))", d2: "ARRAY(ARRAY(NUMBER NOT NULL))", expectedOutcome: false},
		{d1: "ARRAY(NUMBER)", d2: "NUMBER", expectedOutcome: false},
		{d1: "OBJECT", d2: "OBJECT", expectedOutcome: true},
		{d1: "OBJECT", d2: "OBJECT()", expectedOutcome: false},
		{d1: "OBJECT()", d2: "OBJECT()", expectedOutcome: true},
		{d1: "OBJECT()", d2: "OBJECT(a NUMBER)", expectedOutcome: false},
		{d1: "OBJECT(a NUMBER)", d2: "OBJECT(a NUMBER(38,0))", expectedOutcome: true},
		{d1: "OBJECT(a INT)", d2: "OBJECT(a NUMBER)", expectedOutcome: true},
		{d1: "OBJECT(a NUMBER)", d2: "OBJECT(A NUMBER)", expectedOutcome: false},
		{d1: "OBJECT(a NUMBER)", d2: "OBJECT(b NUMBER)", expectedOutcome: false},
		{d1: "OBJECT(a NUMBER)", d2: "OBJECT(a VARCHAR)", expectedOutcome: false},
		{d1: "OBJECT(a NUMBER)", d2: "OBJECT(a NUMBER(20, 2))", expectedOutcome: false},
		{d1: "OBJECT(a NUMBER)", d2: "OBJECT(a NUMBER NOT NULL)", expectedOutcome: false},
		{d1: "OBJECT(a NUMBER, b VARCHAR)", d2: "OBJECT(a NUMBER, b VARCHAR)", expectedOutcome: true},
		{d1: "OBJECT(a NUMBER, b VARCHAR)", d2: "OBJECT(b VARCHAR, a NUMBER)", expectedOutcome: false},
		{d1: "OBJECT(a NUMBER)", d2: "OBJECT(a NUMBER, b VARCHAR)", expectedOutcome: false},
		{d1: "OBJECT(a OBJECT(b INT))", d2: "OBJECT(a OBJECT(b NUMBER(38,0)))", expectedOutcome: true},
		{d1: "OBJECT(a OBJECT(b INT))", d2: "OBJECT(a OBJECT)", expectedOutcome: false},
		{d1: "ARRAY(OBJECT(a INT))", d2: "ARRAY(OBJECT(a NUMBER))", expectedOutcome: true},
		{d1: "ARRAY(OBJECT(a INT))", d2: "ARRAY(OBJECT(A INT))", expectedOutcome: false},
		{d1: "MAP(VARCHAR, INT)", d2: "MAP(VARCHAR, INT)", expectedOutcome: true},
		{d1: "MAP(VARCHAR, INT)", d2: fmt.Sprintf("MAP(VARCHAR(%d), NUMBER(38,0))", DefaultVarcharLength), expectedOutcome: true},
		{d1: "MAP(VARCHAR, INT)", d2: "MAP(VARCHAR(10), INT)", expectedOutcome: false},
		{d1: "MAP(VARCHAR, INT)", d2: "MAP(NUMBER, INT)", expectedOutcome: false},
		{d1: "MAP(VARCHAR, INT)", d2: "MAP(VARCHAR, VARCHAR)", expectedOutcome: false},
		{d1: "MAP(VARCHAR, INT)", d2: "MAP(VARCHAR, NUMBER(20, 2))", expectedOutcome: false},
		{d1: "MAP(VARCHAR, INT)", d2: "MAP(VARCHAR, INT NOT NULL)", expectedOutcome: false},
		{d1: "MAP(VARCHAR, INT NOT NULL)", d2: "MAP(VARCHAR, NUMBER(38,0) NOT NULL)", expectedOutcome: true},
		{d1: "MAP(VARCHAR, MAP(INT, OBJECT(a INT)))", d2: "MAP(VARCHAR, MAP(NUMBER, OBJECT(a NUMBER(38,0))))", expectedOutcome: true},
		{d1: "MAP(VARCHAR, MAP(INT, OBJECT(a INT)))", d2: "MAP(VARCHAR, MAP(INT, OBJECT(A INT)))", expectedOutcome: false},
		{d1: "MAP(VARCHAR, OBJECT)", d2: "OBJECT", expectedOutcome: false},
		{d1: "MAP(VARCHAR, OBJECT)", d2: "OBJECT(a VARCHAR)", expectedOutcome: false},
	}

	for _, tc := range testCases {
		t.Run(fmt.Sprintf(`compare "%s" with "%s" expecting %t`, tc.d1, tc.d2, tc.expectedOutcome), func(t *testing.T) {
			var p1, p2 DataType
			var err error

			if tc.d1 != "" {
				p1, err = ParseDataType(tc.d1)
				require.NoError(t, err)
			}

			if tc.d2 != "" {
				p2, err = ParseDataType(tc.d2)
				require.NoError(t, err)
			}

			require.Equal(t, tc.expectedOutcome, AreTheSame(p1, p2))
		})
	}
}

func Test_AreDefinitelyDifferent(t *testing.T) {
	// empty d1/d2 means nil DataType input
	type test struct {
		d1              string
		d2              string
		expectedOutcome bool
	}

	testCases := []test{
		{d1: "", d2: "", expectedOutcome: false},
		{d1: "", d2: "NUMBER", expectedOutcome: true},
		{d1: "NUMBER", d2: "", expectedOutcome: true},

		{d1: "UUID", d2: "UUID", expectedOutcome: false},
		{d1: "UUID", d2: "uuid", expectedOutcome: false},
		{d1: "UUID", d2: "VARCHAR", expectedOutcome: true},
		{d1: "DECFLOAT(20)", d2: "DECFLOAT(21)", expectedOutcome: true},
		{d1: "DECFLOAT(38)", d2: "DECFLOAT(38)", expectedOutcome: false},
		{d1: "DECFLOAT", d2: "DECFLOAT(38)", expectedOutcome: false},
		{d1: "DECFLOAT", d2: "DECFLOAT(34)", expectedOutcome: false},
		{d1: "DECFLOAT", d2: fmt.Sprintf("DECFLOAT(%d)", DefaultDecfloatPrecision), expectedOutcome: false},
		{d1: "NUMBER(20)", d2: "NUMBER(20, 2)", expectedOutcome: false},
		{d1: "NUMBER(20, 1)", d2: "NUMBER(20, 2)", expectedOutcome: true},
		{d1: "NUMBER", d2: "NUMBER(20, 2)", expectedOutcome: false},
		{d1: "NUMBER", d2: fmt.Sprintf("NUMBER(%d, %d)", DefaultNumberPrecision, DefaultNumberScale), expectedOutcome: false},
		{d1: fmt.Sprintf("NUMBER(%d)", DefaultNumberPrecision), d2: fmt.Sprintf("NUMBER(%d, %d)", DefaultNumberPrecision, DefaultNumberScale), expectedOutcome: false},
		{d1: "NUMBER", d2: "NUMBER", expectedOutcome: false},
		{d1: "NUMBER(20)", d2: "NUMBER(20)", expectedOutcome: false},
		{d1: "NUMBER(20, 2)", d2: "NUMBER(20, 2)", expectedOutcome: false},
		{d1: "INT", d2: "NUMBER", expectedOutcome: false},
		{d1: "INT", d2: fmt.Sprintf("NUMBER(%d, %d)", DefaultNumberPrecision, DefaultNumberScale), expectedOutcome: false},
		{d1: "INT", d2: "NUMBER(20)", expectedOutcome: true},
		{d1: "INT", d2: "NUMBER(20, 4)", expectedOutcome: true},
		{d1: "INT", d2: fmt.Sprintf("NUMBER(%d, %d)", DefaultNumberPrecision, 5), expectedOutcome: true},
		{d1: "NUMBER", d2: "VARCHAR", expectedOutcome: true},
		{d1: "NUMBER(20)", d2: "VARCHAR(20)", expectedOutcome: true},
		{d1: "CHAR", d2: "VARCHAR", expectedOutcome: false},
		{d1: "CHAR", d2: fmt.Sprintf("VARCHAR(%d)", DefaultCharLength), expectedOutcome: false},
		{d1: fmt.Sprintf("CHAR(%d)", DefaultVarcharLength), d2: "VARCHAR", expectedOutcome: false},
		{d1: "BINARY", d2: "BINARY", expectedOutcome: false},
		{d1: "BINARY", d2: "VARBINARY", expectedOutcome: false},
		{d1: "BINARY(20)", d2: "BINARY(20)", expectedOutcome: false},
		{d1: "BINARY(20)", d2: "BINARY(30)", expectedOutcome: true},
		{d1: "BINARY", d2: "BINARY(30)", expectedOutcome: false},
		{d1: fmt.Sprintf("BINARY(%d)", DefaultBinarySize), d2: "BINARY", expectedOutcome: false},
		{d1: "FLOAT", d2: "FLOAT4", expectedOutcome: false},
		{d1: "DOUBLE", d2: "FLOAT8", expectedOutcome: false},
		{d1: "DOUBLE PRECISION", d2: "REAL", expectedOutcome: false},
		{d1: "TIMESTAMPLTZ", d2: "TIMESTAMPNTZ", expectedOutcome: true},
		{d1: "TIMESTAMPLTZ", d2: "TIMESTAMPTZ", expectedOutcome: true},
		{d1: "TIMESTAMPLTZ", d2: fmt.Sprintf("TIMESTAMPLTZ(%d)", DefaultTimestampPrecision), expectedOutcome: false},
		{d1: "VECTOR(INT, 20)", d2: "VECTOR(INT, 20)", expectedOutcome: false},
		{d1: "VECTOR(INT, 20)", d2: "VECTOR(INT, 30)", expectedOutcome: true},
		{d1: "VECTOR(FLOAT, 20)", d2: "VECTOR(INT, 30)", expectedOutcome: true},
		{d1: "VECTOR(FLOAT, 20)", d2: "VECTOR(INT, 20)", expectedOutcome: true},
		{d1: "VECTOR(FLOAT, 20)", d2: "VECTOR(FLOAT, 20)", expectedOutcome: false},
		{d1: "VECTOR(FLOAT, 20)", d2: "FLOAT", expectedOutcome: true},
		{d1: "TIME", d2: "TIME", expectedOutcome: false},
		{d1: "TIME", d2: "TIME(5)", expectedOutcome: false},
		{d1: "TIME", d2: fmt.Sprintf("TIME(%d)", DefaultTimePrecision), expectedOutcome: false},
		{d1: "TABLE()", d2: "TABLE()", expectedOutcome: false},
		{d1: "TABLE(A NUMBER)", d2: "TABLE(B NUMBER)", expectedOutcome: true},
		{d1: "TABLE(A NUMBER)", d2: "TABLE(a NUMBER)", expectedOutcome: true},
		{d1: "TABLE(A NUMBER)", d2: "TABLE(A VARCHAR)", expectedOutcome: true},
		{d1: "TABLE(A NUMBER, B VARCHAR)", d2: "TABLE(A NUMBER, B VARCHAR)", expectedOutcome: false},
		{d1: "TABLE(A NUMBER, B NUMBER)", d2: "TABLE(A NUMBER, B VARCHAR)", expectedOutcome: true},
		{d1: "TABLE()", d2: "TABLE(A NUMBER)", expectedOutcome: true},
		{d1: "TABLE(B CHAR)", d2: "TABLE()", expectedOutcome: true},
		{d1: "TABLE(A NUMBER)", d2: "TABLE(A NUMBER, B VARCHAR)", expectedOutcome: true},
		{d1: "TABLE(A NUMBER(38,0), B VARCHAR(16777216))", d2: "TABLE(A NUMBER(38,0), B VARCHAR(16777216))", expectedOutcome: false},
		{d1: "TABLE(A NUMBER, B VARCHAR)", d2: "TABLE(A NUMBER(38,0), B VARCHAR(16777216))", expectedOutcome: false},
		{d1: "TABLE(A NUMBER(24,2), B VARCHAR)", d2: "TABLE(A NUMBER(24,2), B VARCHAR)", expectedOutcome: false},
		{d1: "TABLE(A NUMBER(24,2), B VARCHAR)", d2: "TABLE(A NUMBER(38,0), B VARCHAR)", expectedOutcome: true},
		{d1: "TABLE(A NUMBER(24,2), B VARCHAR(100))", d2: "TABLE(A NUMBER(24,2), B VARCHAR(200))", expectedOutcome: true},
		{d1: "ARRAY", d2: "ARRAY", expectedOutcome: false},
		{d1: "ARRAY", d2: "ARRAY(NUMBER)", expectedOutcome: true},
		{d1: "ARRAY(NUMBER)", d2: "ARRAY", expectedOutcome: true},
		{d1: "ARRAY(NUMBER)", d2: "ARRAY(NUMBER)", expectedOutcome: false},
		{d1: "ARRAY(NUMBER)", d2: "ARRAY(NUMBER(38,0))", expectedOutcome: false},
		{d1: "ARRAY(NUMBER)", d2: "ARRAY(NUMBER(20, 2))", expectedOutcome: false},
		{d1: "ARRAY(NUMBER(20, 1))", d2: "ARRAY(NUMBER(20, 2))", expectedOutcome: true},
		{d1: "ARRAY(NUMBER)", d2: "ARRAY(VARCHAR)", expectedOutcome: true},
		{d1: "ARRAY(NUMBER)", d2: "ARRAY(NUMBER NOT NULL)", expectedOutcome: true},
		{d1: "ARRAY(NUMBER NOT NULL)", d2: "ARRAY(NUMBER(38,0) NOT NULL)", expectedOutcome: false},
		{d1: "ARRAY(VARCHAR)", d2: "ARRAY(VARCHAR(100))", expectedOutcome: false},
		{d1: "ARRAY(VARCHAR(50))", d2: "ARRAY(VARCHAR(100))", expectedOutcome: true},
		{d1: "ARRAY(ARRAY(NUMBER))", d2: "ARRAY(ARRAY(NUMBER(38,0)))", expectedOutcome: false},
		{d1: "ARRAY(ARRAY(NUMBER))", d2: "ARRAY(ARRAY)", expectedOutcome: true},
		{d1: "ARRAY(ARRAY(NUMBER))", d2: "ARRAY(ARRAY(NUMBER NOT NULL))", expectedOutcome: true},
		{d1: "ARRAY(NUMBER)", d2: "NUMBER", expectedOutcome: true},
		{d1: "OBJECT", d2: "OBJECT", expectedOutcome: false},
		{d1: "OBJECT", d2: "OBJECT()", expectedOutcome: true},
		{d1: "OBJECT()", d2: "OBJECT", expectedOutcome: true},
		{d1: "OBJECT()", d2: "OBJECT()", expectedOutcome: false},
		{d1: "OBJECT()", d2: "OBJECT(a NUMBER)", expectedOutcome: true},
		{d1: "OBJECT(a NUMBER)", d2: "OBJECT(a NUMBER(38,0))", expectedOutcome: false},
		{d1: "OBJECT(a NUMBER)", d2: "OBJECT(a NUMBER(20, 2))", expectedOutcome: false},
		{d1: "OBJECT(a NUMBER(20, 1))", d2: "OBJECT(a NUMBER(20, 2))", expectedOutcome: true},
		{d1: "OBJECT(a NUMBER)", d2: "OBJECT(A NUMBER)", expectedOutcome: true},
		{d1: "OBJECT(a NUMBER)", d2: "OBJECT(b NUMBER)", expectedOutcome: true},
		{d1: "OBJECT(a NUMBER)", d2: "OBJECT(a VARCHAR)", expectedOutcome: true},
		{d1: "OBJECT(a NUMBER)", d2: "OBJECT(a NUMBER NOT NULL)", expectedOutcome: true},
		{d1: "OBJECT(a NUMBER, b VARCHAR)", d2: "OBJECT(a NUMBER, b VARCHAR(100))", expectedOutcome: false},
		{d1: "OBJECT(a NUMBER, b VARCHAR)", d2: "OBJECT(b VARCHAR, a NUMBER)", expectedOutcome: true},
		{d1: "OBJECT(a NUMBER)", d2: "OBJECT(a NUMBER, b VARCHAR)", expectedOutcome: true},
		{d1: "OBJECT(a OBJECT(b INT))", d2: "OBJECT(a OBJECT(b NUMBER(38,0)))", expectedOutcome: false},
		{d1: "OBJECT(a OBJECT(b INT))", d2: "OBJECT(a OBJECT)", expectedOutcome: true},
		{d1: "ARRAY(OBJECT(a INT))", d2: "ARRAY(OBJECT(a NUMBER))", expectedOutcome: false},
		{d1: "ARRAY(OBJECT(a INT))", d2: "ARRAY(OBJECT(A INT))", expectedOutcome: true},
		{d1: "MAP(VARCHAR, INT)", d2: "MAP(VARCHAR, INT)", expectedOutcome: false},
		{d1: "MAP(VARCHAR, INT)", d2: fmt.Sprintf("MAP(VARCHAR(%d), NUMBER(38,0))", DefaultVarcharLength), expectedOutcome: false},
		{d1: "MAP(VARCHAR, INT)", d2: "MAP(VARCHAR(10), INT)", expectedOutcome: false},
		{d1: "MAP(VARCHAR(5), INT)", d2: "MAP(VARCHAR(10), INT)", expectedOutcome: true},
		{d1: "MAP(VARCHAR, INT)", d2: "MAP(NUMBER, INT)", expectedOutcome: true},
		{d1: "MAP(VARCHAR, INT)", d2: "MAP(VARCHAR, VARCHAR)", expectedOutcome: true},
		{d1: "MAP(VARCHAR, NUMBER)", d2: "MAP(VARCHAR, NUMBER(20, 2))", expectedOutcome: false},
		{d1: "MAP(VARCHAR, NUMBER(20, 1))", d2: "MAP(VARCHAR, NUMBER(20, 2))", expectedOutcome: true},
		{d1: "MAP(VARCHAR, INT)", d2: "MAP(VARCHAR, INT NOT NULL)", expectedOutcome: true},
		{d1: "MAP(VARCHAR, INT NOT NULL)", d2: "MAP(VARCHAR, NUMBER(38,0) NOT NULL)", expectedOutcome: false},
		{d1: "MAP(VARCHAR, MAP(INT, OBJECT(a INT)))", d2: "MAP(VARCHAR, MAP(NUMBER, OBJECT(a NUMBER(38,0))))", expectedOutcome: false},
		{d1: "MAP(VARCHAR, MAP(INT, OBJECT(a INT)))", d2: "MAP(VARCHAR, MAP(INT, OBJECT(A INT)))", expectedOutcome: true},
		{d1: "MAP(VARCHAR, OBJECT)", d2: "OBJECT", expectedOutcome: true},
		{d1: "MAP(VARCHAR, OBJECT)", d2: "OBJECT(a VARCHAR)", expectedOutcome: true},
	}

	for _, tc := range testCases {
		t.Run(fmt.Sprintf(`check if "%s" is definitely different than "%s", expecting %t`, tc.d1, tc.d2, tc.expectedOutcome), func(t *testing.T) {
			var p1, p2 DataType
			var err error

			if tc.d1 != "" {
				p1, err = ParseDataType(tc.d1)
				require.NoError(t, err)
			}

			if tc.d2 != "" {
				p2, err = ParseDataType(tc.d2)
				require.NoError(t, err)
			}

			require.Equal(t, tc.expectedOutcome, AreDefinitelyDifferent(p1, p2))
		})
	}
}

func Test_ToSqlWithoutUnknowns(t *testing.T) {
	type test struct {
		dt string
	}

	testCases := []test{
		{dt: "UUID"},
		{dt: "DECFLOAT"},
		{dt: fmt.Sprintf("DECFLOAT(%d)", DefaultDecfloatPrecision)},
		{dt: "NUMBER"},
		{dt: "NUMBER(20)"},
		{dt: "NUMBER(20, 4)"},
		{dt: fmt.Sprintf("NUMBER(%d, %d)", DefaultNumberPrecision, DefaultNumberScale)},
		{dt: "INT"},
		{dt: "VARCHAR"},
		{dt: "VARCHAR(15)"},
		{dt: "CHAR"},
		{dt: "CHAR(5)"},
		{dt: fmt.Sprintf("VARCHAR(%d)", DefaultCharLength)},
		{dt: fmt.Sprintf("CHAR(%d)", DefaultVarcharLength)},
		{dt: "BINARY"},
		{dt: "VARBINARY"},
		{dt: "BINARY(20)"},
		{dt: "VARBINARY(30)"},
		{dt: fmt.Sprintf("BINARY(%d)", DefaultBinarySize)},
		{dt: "FLOAT"},
		{dt: "FLOAT4"},
		{dt: "DOUBLE PRECISION"},
		{dt: "TIME"},
		{dt: fmt.Sprintf("TIME(%d)", DefaultTimePrecision)},
		{dt: "TIMESTAMPLTZ"},
		{dt: fmt.Sprintf("TIMESTAMPLTZ(%d)", DefaultTimestampPrecision)},
		{dt: "TIMESTAMPNTZ"},
		{dt: fmt.Sprintf("TIMESTAMPNTZ(%d)", DefaultTimestampPrecision)},
		{dt: "TIMESTAMPTZ"},
		{dt: fmt.Sprintf("TIMESTAMPTZ(%d)", DefaultTimestampPrecision)},
		{dt: "TIMESTAMP WITHOUT TIME ZONE"},
		{dt: "VECTOR(INT, 20)"},
		{dt: "VECTOR(FLOAT, 30)"},
		{dt: "TABLE()"},
		{dt: "TABLE(A NUMBER)"},
		{dt: "TABLE(A NUMBER, B INT, C VARCHAR)"},
		{dt: "ARRAY"},
		{dt: "ARRAY(NUMBER)"},
		{dt: "ARRAY(NUMBER(20, 4))"},
		{dt: "ARRAY(INT NOT NULL)"},
		{dt: "ARRAY(VARCHAR(15))"},
		{dt: "ARRAY(ARRAY)"},
		{dt: "ARRAY(ARRAY(TIMESTAMPLTZ) NOT NULL)"},
		{dt: "OBJECT"},
		{dt: "OBJECT()"},
		{dt: "OBJECT(a NUMBER)"},
		{dt: "OBJECT(str VARCHAR NOT NULL, num NUMBER(10, 2))"},
		{dt: "OBJECT(a ARRAY(INT NOT NULL), b OBJECT(c TIME))"},
		{dt: "ARRAY(OBJECT(City VARCHAR(10)) NOT NULL)"},
		{dt: "MAP(VARCHAR, INT)"},
		{dt: "MAP(VARCHAR(10), NUMBER(20, 4) NOT NULL)"},
		{dt: "MAP(INT, MAP(VARCHAR, OBJECT(Key TIME) NOT NULL))"},
		{dt: "ARRAY(MAP(VARCHAR, ARRAY(BOOLEAN)))"},
		{dt: "OBJECT(m MAP(NUMBER, VARIANT) NOT NULL)"},
	}

	for _, tc := range testCases {
		t.Run(fmt.Sprintf(`check if ToSqlWithoutUnknowns method works correctly for "%s"`, tc.dt), func(t *testing.T) {
			parsed, err := ParseDataType(tc.dt)
			require.NoError(t, err)
			require.Equal(t, tc.dt, parsed.ToSqlWithoutUnknowns())
		})
	}
}
