package sdk

import (
	"testing"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk/datatypes"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func Test_parseFunctionOrProcedureShowArguments(t *testing.T) {
	mustParse := func(sql string) datatypes.DataType {
		dataType, err := datatypes.ParseDataType(sql)
		require.NoError(t, err)
		return dataType
	}

	testCases := []struct {
		name                  string
		arguments             string
		expectedArgumentsRaw  []string
		expectedArguments     []datatypes.DataType
		expectedModes         []*ProcedureArgumentMode
		expectedReturnType    datatypes.DataType
		expectedReturnTypeRaw string
	}{
		{
			name:                  "no arguments",
			arguments:             "NAME() RETURN VARCHAR",
			expectedArgumentsRaw:  []string{},
			expectedArguments:     []datatypes.DataType{},
			expectedReturnType:    mustParse("VARCHAR"),
			expectedReturnTypeRaw: "VARCHAR",
		},
		{
			name:                  "multiple arguments",
			arguments:             "NAME(NUMBER, VARCHAR, VECTOR(INT, 16)) RETURN TABLE ()",
			expectedArgumentsRaw:  []string{"NUMBER", "VARCHAR", "VECTOR(INT, 16)"},
			expectedArguments:     []datatypes.DataType{mustParse("NUMBER"), mustParse("VARCHAR"), mustParse("VECTOR(INT, 16)")},
			expectedReturnType:    mustParse("TABLE ()"),
			expectedReturnTypeRaw: "TABLE ()",
		},
		{
			name:                  "arguments with modes",
			arguments:             "NAME(NUMBER, OUT VARCHAR, IN FLOAT) RETURN FLOAT",
			expectedArgumentsRaw:  []string{"NUMBER", "VARCHAR", "FLOAT"},
			expectedArguments:     []datatypes.DataType{mustParse("NUMBER"), mustParse("VARCHAR"), mustParse("FLOAT")},
			expectedModes:         []*ProcedureArgumentMode{nil, new(ProcedureArgumentModeOut), new(ProcedureArgumentModeIn)},
			expectedReturnType:    mustParse("FLOAT"),
			expectedReturnTypeRaw: "FLOAT",
		},
		{
			name:                  "argument mode aliases",
			arguments:             "NAME(INPUT NUMBER, OUTPUT VARCHAR) RETURN FLOAT",
			expectedArgumentsRaw:  []string{"NUMBER", "VARCHAR"},
			expectedArguments:     []datatypes.DataType{mustParse("NUMBER"), mustParse("VARCHAR")},
			expectedModes:         []*ProcedureArgumentMode{new(ProcedureArgumentModeIn), new(ProcedureArgumentModeOut)},
			expectedReturnType:    mustParse("FLOAT"),
			expectedReturnTypeRaw: "FLOAT",
		},
		{
			name:                  "unparseable argument and return type fall back to nil",
			arguments:             "NAME(UNKNOWN_TYPE, FLOAT) RETURN UNKNOWN_TYPE",
			expectedArgumentsRaw:  []string{"UNKNOWN_TYPE", "FLOAT"},
			expectedArguments:     []datatypes.DataType{nil, mustParse("FLOAT")},
			expectedReturnType:    nil,
			expectedReturnTypeRaw: "UNKNOWN_TYPE",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			showArguments, err := parseFunctionOrProcedureShowArguments("NAME", tc.arguments)
			require.NoError(t, err)

			assert.Equal(t, tc.expectedArgumentsRaw, showArguments.ArgumentsRaw)
			if tc.expectedModes == nil {
				assert.Equal(t, make([]*ProcedureArgumentMode, len(tc.expectedArgumentsRaw)), showArguments.ArgumentModes)
			} else {
				assert.Equal(t, tc.expectedModes, showArguments.ArgumentModes)
			}
			require.Len(t, showArguments.Arguments, len(tc.expectedArguments))
			for i, expected := range tc.expectedArguments {
				assert.True(t, datatypes.AreTheSame(expected, showArguments.Arguments[i]), "argument %d: expected %v, got %v", i, expected, showArguments.Arguments[i])
			}
			assert.True(t, datatypes.AreTheSame(tc.expectedReturnType, showArguments.ReturnType))
			assert.Equal(t, tc.expectedReturnTypeRaw, showArguments.ReturnTypeRaw)
		})
	}
}

func Test_parseFunctionOrProcedureShowArguments_invalidMode(t *testing.T) {
	_, err := parseFunctionOrProcedureShowArguments("NAME", "NAME(INOUT NUMBER) RETURN FLOAT")
	require.ErrorContains(t, err, "invalid procedure argument mode")
}
