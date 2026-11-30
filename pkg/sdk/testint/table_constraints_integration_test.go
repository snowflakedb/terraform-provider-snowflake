//go:build non_account_level_tests

package testint

import (
	"testing"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/testdatatypes"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestInt_TableConstraints_StandardAndHybrid runs the same constraint statements on a standard table and on a hybrid
// table, so that code which manages constraints can tell what the two table types share. Both are altered with Tables,
// because the statements are the same. The differences are tested in TestInt_Table and TestInt_HybridTables: a hybrid
// table cannot drop its primary key and rejects RELY on ADD and CHECK constraints, a comment alone resets RELY on a
// standard table and keeps it on a hybrid table, and properties that a standard table accepts without creating the
// constraint are rejected or applied on a hybrid table.
func TestInt_TableConstraints_StandardAndHybrid(t *testing.T) {
	client := testClient(t)
	ctx := testContext(t)

	// Each table type creates a table with the columns ID, CODE, and EXTRA, and the primary key PK_ID on ID.
	tableTypes := []struct {
		name   string
		create func(t *testing.T) sdk.SchemaObjectIdentifier
	}{
		{
			name: "standard",
			create: func(t *testing.T) sdk.SchemaObjectIdentifier {
				t.Helper()
				table, cleanup := testClientHelper().Table.CreateWithRequest(t, sdk.NewCreateTableRequest(
					testClientHelper().Ids.RandomSchemaObjectIdentifier(),
					*sdk.NewCreateTableColumnsAndConstraintsRequest().
						WithColumns([]sdk.TableColumnRequest{
							*sdk.NewTableColumnRequest("ID", testdatatypes.DataTypeNumber_38_0).WithNotNull(true),
							*sdk.NewTableColumnRequest("CODE", testdatatypes.DataTypeVarchar_50),
							*sdk.NewTableColumnRequest("EXTRA", testdatatypes.DataTypeNumber_38_0),
						}).
						WithOutOfLineConstraint([]sdk.TableOutOfLineConstraintRequest{
							*sdk.NewTableOutOfLineConstraintRequest().WithUniquePK(*sdk.NewTableOutOfLineUniquePKRequest().
								WithPrimaryKey(true).WithName("PK_ID").WithColumns([]sdk.Column{{Value: "ID"}})),
						}),
				))
				t.Cleanup(cleanup)
				return table.ID()
			},
		},
		{
			name: "hybrid",
			create: func(t *testing.T) sdk.SchemaObjectIdentifier {
				t.Helper()
				id, cleanup := testClientHelper().HybridTable.CreateWithRequest(t, testClientHelper().Ids.RandomSchemaObjectIdentifier(), sdk.HybridTableColumnsConstraintsAndIndexesRequest{
					Columns: []sdk.HybridTableColumnRequest{
						{Name: "ID", DataType: testdatatypes.DataTypeNumber_38_0, NotNull: sdk.Bool(true)},
						{Name: "CODE", DataType: testdatatypes.DataTypeVarchar_50},
						{Name: "EXTRA", DataType: testdatatypes.DataTypeNumber_38_0},
					},
					OutOfLineConstraint: []sdk.HybridTableOutOfLineConstraintRequest{
						{Name: sdk.String("PK_ID"), ColumnConstraintType: sdk.ColumnConstraintTypePrimaryKey, Columns: []sdk.Column{{Value: "ID"}}},
					},
				})
				t.Cleanup(cleanup)
				return id
			},
		},
	}

	alter := func(t *testing.T, id sdk.SchemaObjectIdentifier, action *sdk.TableConstraintActionRequest) {
		t.Helper()
		require.NoError(t, client.Tables.Alter(ctx, sdk.NewAlterTableRequest(id).WithConstraintAction(*action)))
	}

	for _, tableType := range tableTypes {
		t.Run(tableType.name, func(t *testing.T) {
			t.Run("unique key: add, rename, and drop", func(t *testing.T) {
				id := tableType.create(t)

				alter(t, id, sdk.NewTableConstraintActionRequest().WithAdd(*sdk.NewTableOutOfLineConstraintRequest().WithUniquePK(*sdk.NewTableOutOfLineUniquePKRequest().
					WithUnique(true).WithName("UQ_CODE").WithColumns([]sdk.Column{{Value: "CODE"}}))))
				constraints, err := client.Tables.GetConstraints(ctx, id)
				require.NoError(t, err)
				require.Len(t, constraints, 2)
				assert.Equal(t, sdk.ColumnConstraintTypeUnique, constraints[1].Kind)
				assert.Equal(t, "UQ_CODE", constraints[1].Name)
				assert.Equal(t, []string{"CODE"}, constraints[1].Columns)

				alter(t, id, sdk.NewTableConstraintActionRequest().WithRename(*sdk.NewTableConstraintRenameActionRequest("UQ_CODE", "UQ_RENAMED")))
				constraints, err = client.Tables.GetConstraints(ctx, id)
				require.NoError(t, err)
				require.Len(t, constraints, 2)
				assert.Equal(t, "UQ_RENAMED", constraints[1].Name)

				alter(t, id, sdk.NewTableConstraintActionRequest().WithDrop(*sdk.NewTableConstraintDropActionRequest().WithConstraintName("UQ_RENAMED")))
				constraints, err = client.Tables.GetConstraints(ctx, id)
				require.NoError(t, err)
				require.Len(t, constraints, 1)
			})

			t.Run("foreign key: add and drop", func(t *testing.T) {
				id, parentId := tableType.create(t), tableType.create(t)

				alter(t, id, sdk.NewTableConstraintActionRequest().WithAdd(*sdk.NewTableOutOfLineConstraintRequest().WithFK(*sdk.NewTableOutOfLineFKRequest(parentId).
					WithName("FK_EXTRA").WithColumns([]sdk.Column{{Value: "EXTRA"}}).WithRefColumns([]sdk.Column{{Value: "ID"}}))))
				constraints, err := client.Tables.GetConstraints(ctx, id)
				require.NoError(t, err)
				require.Len(t, constraints, 2)
				assert.Equal(t, "FK_EXTRA", constraints[1].Name)
				assert.Equal(t, parentId, constraints[1].ReferencedTable)
				assert.Equal(t, []string{"ID"}, constraints[1].ReferencedColumns)
				assert.Equal(t, sdk.ForeignKeyActionNoAction, constraints[1].UpdateRule)
				assert.Equal(t, sdk.ForeignKeyActionNoAction, constraints[1].DeleteRule)

				alter(t, id, sdk.NewTableConstraintActionRequest().WithDrop(*sdk.NewTableConstraintDropActionRequest().WithConstraintName("FK_EXTRA")))
				constraints, err = client.Tables.GetConstraints(ctx, id)
				require.NoError(t, err)
				require.Len(t, constraints, 1)
			})

			t.Run("rely and norely", func(t *testing.T) {
				id := tableType.create(t)

				alter(t, id, sdk.NewTableConstraintActionRequest().WithAlter(*sdk.NewTableConstraintAlterActionRequest().WithConstraintName("PK_ID").WithRely(true)))
				constraints, err := client.Tables.GetConstraints(ctx, id)
				require.NoError(t, err)
				require.Len(t, constraints, 1)
				assert.True(t, constraints[0].Rely)

				alter(t, id, sdk.NewTableConstraintActionRequest().WithAlter(*sdk.NewTableConstraintAlterActionRequest().WithConstraintName("PK_ID").WithNorely(true)))
				constraints, err = client.Tables.GetConstraints(ctx, id)
				require.NoError(t, err)
				require.Len(t, constraints, 1)
				assert.False(t, constraints[0].Rely)
			})
		})
	}
}
