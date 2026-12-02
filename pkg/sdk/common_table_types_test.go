package sdk

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func Test_ToColumnConstraintType(t *testing.T) {
	type test struct {
		input string
		want  ColumnConstraintType
	}

	positiveTests := []test{
		{input: "UNIQUE", want: ColumnConstraintTypeUnique},
		{input: "unique", want: ColumnConstraintTypeUnique},
		{input: "uNiQuE", want: ColumnConstraintTypeUnique},
		{input: "PRIMARY KEY", want: ColumnConstraintTypePrimaryKey},
		{input: "primary key", want: ColumnConstraintTypePrimaryKey},
		{input: "PRIMARY key", want: ColumnConstraintTypePrimaryKey},
		{input: "FOREIGN KEY", want: ColumnConstraintTypeForeignKey},
		{input: "foreign key", want: ColumnConstraintTypeForeignKey},
		{input: "foreign KEY", want: ColumnConstraintTypeForeignKey},
	}

	negativeTests := []test{
		{input: "foreign key "},
		{input: "not null"},
		{input: "NOT NULL"},
		{input: "abc"},
		{input: ""},
	}

	for _, tc := range positiveTests {
		t.Run(tc.input, func(t *testing.T) {
			got, err := ToColumnConstraintType(tc.input)
			require.NoError(t, err)
			require.Equal(t, tc.want, got)
		})
	}

	for _, tc := range negativeTests {
		t.Run(tc.input, func(t *testing.T) {
			got, err := ToColumnConstraintType(tc.input)
			require.Error(t, err)
			require.Empty(t, got)
		})
	}
}

func Test_ToForeignKeyAction(t *testing.T) {
	type test struct {
		input string
		want  ForeignKeyAction
	}

	positiveTests := []test{
		{input: string(ForeignKeyActionCascade), want: ForeignKeyActionCascade},
		{input: "CASCADE", want: ForeignKeyActionCascade},
		{input: "cascade", want: ForeignKeyActionCascade},
		{input: string(ForeignKeyActionSetNull), want: ForeignKeyActionSetNull},
		{input: "SET NULL", want: ForeignKeyActionSetNull},
		{input: "set null", want: ForeignKeyActionSetNull},
		{input: string(ForeignKeyActionSetDefault), want: ForeignKeyActionSetDefault},
		{input: "SET DEFAULT", want: ForeignKeyActionSetDefault},
		{input: "set default", want: ForeignKeyActionSetDefault},
		{input: string(ForeignKeyActionRestrict), want: ForeignKeyActionRestrict},
		{input: "RESTRICT", want: ForeignKeyActionRestrict},
		{input: "restrict", want: ForeignKeyActionRestrict},
		{input: string(ForeignKeyActionNoAction), want: ForeignKeyActionNoAction},
		{input: "NO ACTION", want: ForeignKeyActionNoAction},
		{input: "no action", want: ForeignKeyActionNoAction},
	}

	negativeTests := []test{
		{input: "no action "},
		{input: " RESTRICT"},
		{input: "not null"},
		{input: "abc"},
		{input: ""},
	}

	for _, tc := range positiveTests {
		t.Run(tc.input, func(t *testing.T) {
			got, err := ToForeignKeyAction(tc.input)
			require.NoError(t, err)
			require.Equal(t, tc.want, got)
		})
	}

	for _, tc := range negativeTests {
		t.Run(tc.input, func(t *testing.T) {
			got, err := ToForeignKeyAction(tc.input)
			require.Error(t, err)
			require.Empty(t, got)
		})
	}
}
