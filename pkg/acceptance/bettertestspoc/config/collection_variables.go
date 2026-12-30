package config

import (
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/collections"
	tfconfig "github.com/hashicorp/terraform-plugin-testing/config"
)

// StringListVariable is a list of strings. An empty one is written as an empty list, see EmptyListVariable.
func StringListVariable(values ...string) tfconfig.Variable {
	return ListVariableOf(values, func(value string) string { return value })
}

// StringSetVariable is a set of strings.
func StringSetVariable(values ...string) tfconfig.Variable {
	return SetVariableOf(values, func(value string) string { return value })
}

// ListVariableOf is a list of the strings that toString gives for the values. An empty one is written as an empty list, see EmptyListVariable.
func ListVariableOf[T any](values []T, toString func(T) string) tfconfig.Variable {
	if len(values) == 0 {
		return EmptyListVariable()
	}
	return tfconfig.ListVariable(stringVariables(values, toString)...)
}

// SetVariableOf is a set of the strings that toString gives for the values.
func SetVariableOf[T any](values []T, toString func(T) string) tfconfig.Variable {
	return tfconfig.SetVariable(stringVariables(values, toString)...)
}

func stringVariables[T any](values []T, toString func(T) string) []tfconfig.Variable {
	return collections.Map(values, func(value T) tfconfig.Variable { return tfconfig.StringVariable(toString(value)) })
}
