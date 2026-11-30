//go:build non_account_level_tests

package testint

import (
	"strings"
	"testing"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/assert/objectassert"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/assert/objectparametersassert"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/testdatatypes"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/collections"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"
	"github.com/stretchr/testify/require"
)

func TestInt_HybridTables(t *testing.T) {
	client := testClient(t)
	ctx := testContext(t)

	t.Run("create operations", func(t *testing.T) {
		t.Run("basic", func(t *testing.T) {
			id, cleanup := testClientHelper().HybridTable.Create(t)
			t.Cleanup(cleanup)

			role, err := client.ContextFunctions.CurrentRole(ctx)
			require.NoError(t, err)

			assertThatObject(t, objectassert.HybridTable(t, id).
				HasName(id.Name()).
				HasDatabaseName(id.DatabaseName()).
				HasSchemaName(id.SchemaName()).
				HasOwner(role.Value.Name()).
				HasComment("").
				HasOwnerRoleType("ROLE"))
		})

		t.Run("complete - all column and constraint options", func(t *testing.T) {
			refId, refCleanup := testClientHelper().HybridTable.CreateWithColumns(t, []sdk.HybridTableColumnRequest{
				{Name: "REF_ID", DataType: testdatatypes.DataTypeNumber_38_0, InlineConstraint: &sdk.ColumnInlineConstraint{Type: sdk.ColumnConstraintTypePrimaryKey}},
			})
			t.Cleanup(refCleanup)

			id := testClientHelper().Ids.RandomSchemaObjectIdentifier()
			tableComment := "integration test table"
			columnComment := "primary key column"
			collation := "en-ci"
			defaultExpr := "'default_value'"
			notNull := true

			columns := sdk.HybridTableColumnsConstraintsAndIndexesRequest{
				Columns: []sdk.HybridTableColumnRequest{
					{
						Name:             "ID",
						DataType:         testdatatypes.DataTypeNumber_38_0,
						InlineConstraint: &sdk.ColumnInlineConstraint{Type: sdk.ColumnConstraintTypePrimaryKey},
						Comment:          &columnComment,
					},
					{
						Name:     "NAME",
						DataType: testdatatypes.DataTypeVarchar_100,
						NotNull:  &notNull,
					},
					{
						Name:         "STATUS",
						DataType:     testdatatypes.DataTypeVarchar_50,
						DefaultValue: &sdk.ColumnDefaultValue{Expression: &defaultExpr},
					},
					{
						Name:     "COUNTER",
						DataType: testdatatypes.DataTypeNumber_38_0,
						DefaultValue: &sdk.ColumnDefaultValue{
							Identity: &sdk.ColumnIdentity{Start: 100, Increment: 5, Order: sdk.Bool(true)},
						},
					},
					{
						Name:     "NOTES",
						DataType: testdatatypes.DataTypeVarchar_200,
						Collate:  &collation,
					},
					{
						Name:     "REF_FK_COL",
						DataType: testdatatypes.DataTypeNumber_38_0,
					},
				},
				OutOfLineConstraint: []sdk.HybridTableOutOfLineConstraintRequest{
					{
						Name:                 sdk.String("uq_name"),
						ColumnConstraintType: sdk.ColumnConstraintTypeUnique,
						Columns:              []sdk.Column{{Value: "NAME"}},
					},
					{
						ColumnConstraintType: sdk.ColumnConstraintTypeForeignKey,
						Columns:              []sdk.Column{{Value: "REF_FK_COL"}},
						ForeignKey:           &sdk.HybridTableOutOfLineForeignKeyRequest{TableName: refId, ColumnNames: []sdk.Column{{Value: "REF_ID"}}},
					},
				},
				OutOfLineIndex: []sdk.HybridTableOutOfLineIndexRequest{
					{Name: "idx_status", Columns: []sdk.Column{{Value: "STATUS"}}, IncludeColumns: []sdk.Column{{Value: "NAME"}}},
				},
			}

			req := sdk.NewCreateHybridTableRequest(id, columns).WithIfNotExists(true).WithComment(tableComment)
			err := client.HybridTables.Create(ctx, req)
			require.NoError(t, err)
			t.Cleanup(testClientHelper().HybridTable.DropFunc(t, id))

			assertThatObject(t, objectassert.HybridTable(t, id).
				HasName(id.Name()).
				HasDatabaseName(id.DatabaseName()).
				HasSchemaName(id.SchemaName()).
				HasComment(tableComment).
				HasOwnerRoleType("ROLE"))

			details, err := client.HybridTables.Describe(ctx, id)
			require.NoError(t, err)
			require.Len(t, details, 6)

			pk := details[0]
			require.Equal(t, "ID", pk.Name)
			require.Equal(t, testdatatypes.DataTypeNumber_38_0, pk.Type)
			require.Equal(t, "NUMBER(38,0)", pk.DataTypeRaw)
			require.Equal(t, "COLUMN", pk.Kind)
			require.False(t, pk.IsNullable)
			require.True(t, pk.PrimaryKey)
			require.False(t, pk.UniqueKey)
			require.Equal(t, columnComment, pk.Comment)

			nameCol := details[1]
			require.Equal(t, "NAME", nameCol.Name)
			require.Equal(t, testdatatypes.DataTypeVarchar_100, nameCol.Type)
			require.Equal(t, "VARCHAR(100)", nameCol.DataTypeRaw)
			require.Equal(t, "COLUMN", nameCol.Kind)
			require.False(t, nameCol.IsNullable)
			require.False(t, nameCol.PrimaryKey)
			require.True(t, nameCol.UniqueKey)
			require.Empty(t, nameCol.Default)
			require.Empty(t, nameCol.Check)
			require.Empty(t, nameCol.Expression)
			require.Empty(t, nameCol.Comment)
			require.Empty(t, nameCol.PolicyName)
			require.Empty(t, nameCol.PrivacyDomain)
			require.Empty(t, nameCol.SchemaEvolutionRecord)

			statusCol := details[2]
			require.Equal(t, "STATUS", statusCol.Name)
			require.Equal(t, testdatatypes.DataTypeVarchar_50, statusCol.Type)
			require.Equal(t, "VARCHAR(50)", statusCol.DataTypeRaw)
			require.Equal(t, "COLUMN", statusCol.Kind)
			require.True(t, statusCol.IsNullable)
			require.False(t, statusCol.PrimaryKey)
			require.False(t, statusCol.UniqueKey)
			require.NotEmpty(t, statusCol.Default)
			require.Empty(t, statusCol.Check)
			require.Empty(t, statusCol.Expression)
			require.Empty(t, statusCol.Comment)
			require.Empty(t, statusCol.PolicyName)
			require.Empty(t, statusCol.PrivacyDomain)
			require.Empty(t, statusCol.SchemaEvolutionRecord)

			counterCol := details[3]
			require.Equal(t, "COUNTER", counterCol.Name)
			require.Equal(t, testdatatypes.DataTypeNumber_38_0, counterCol.Type)
			require.Equal(t, "NUMBER(38,0)", counterCol.DataTypeRaw)
			require.Equal(t, "COLUMN", counterCol.Kind)
			require.True(t, counterCol.IsNullable)
			require.False(t, counterCol.PrimaryKey)
			require.False(t, counterCol.UniqueKey)
			require.NotEmpty(t, counterCol.Default)
			require.Empty(t, counterCol.Check)
			require.Empty(t, counterCol.Expression)
			require.Empty(t, counterCol.Comment)

			notesCol := details[4]
			require.Equal(t, "NOTES", notesCol.Name)
			require.Equal(t, testdatatypes.DataTypeVarchar_200, notesCol.Type)
			require.Equal(t, "VARCHAR(200)", notesCol.DataTypeRaw)
			require.NotNil(t, notesCol.Collation)
			require.Equal(t, "en-ci", *notesCol.Collation)
			require.Equal(t, "COLUMN", notesCol.Kind)
			require.True(t, notesCol.IsNullable)
			require.False(t, notesCol.PrimaryKey)
			require.False(t, notesCol.UniqueKey)

			refFkCol := details[5]
			require.Equal(t, "REF_FK_COL", refFkCol.Name)
			require.Equal(t, testdatatypes.DataTypeNumber_38_0, refFkCol.Type)
			require.Equal(t, "NUMBER(38,0)", refFkCol.DataTypeRaw)
			require.Equal(t, "COLUMN", refFkCol.Kind)
			require.True(t, refFkCol.IsNullable)
			require.False(t, refFkCol.PrimaryKey)
			require.False(t, refFkCol.UniqueKey)
		})

		t.Run("composite primary key", func(t *testing.T) {
			id := testClientHelper().Ids.RandomSchemaObjectIdentifier()
			columns := sdk.HybridTableColumnsConstraintsAndIndexesRequest{
				Columns: []sdk.HybridTableColumnRequest{
					{Name: "PART_A", DataType: testdatatypes.DataTypeNumber_38_0},
					{Name: "PART_B", DataType: testdatatypes.DataTypeNumber_38_0},
					{Name: "DATA", DataType: testdatatypes.DataTypeVarchar_100},
				},
				OutOfLineConstraint: []sdk.HybridTableOutOfLineConstraintRequest{
					{ColumnConstraintType: sdk.ColumnConstraintTypePrimaryKey, Columns: []sdk.Column{{Value: "PART_A"}, {Value: "PART_B"}}},
				},
			}
			err := client.HybridTables.Create(ctx, sdk.NewCreateHybridTableRequest(id, columns))
			require.NoError(t, err)
			t.Cleanup(testClientHelper().HybridTable.DropFunc(t, id))

			details, err := client.HybridTables.Describe(ctx, id)
			require.NoError(t, err)
			require.Len(t, details, 3)
			require.True(t, details[0].PrimaryKey)
			require.True(t, details[1].PrimaryKey)
			require.False(t, details[2].PrimaryKey)
		})

		t.Run("or replace", func(t *testing.T) {
			id := testClientHelper().Ids.RandomSchemaObjectIdentifier()
			columns := sdk.HybridTableColumnsConstraintsAndIndexesRequest{
				Columns: []sdk.HybridTableColumnRequest{
					{Name: "ID", DataType: testdatatypes.DataTypeNumber_38_0, InlineConstraint: &sdk.ColumnInlineConstraint{Type: sdk.ColumnConstraintTypePrimaryKey}},
				},
			}
			err := client.HybridTables.Create(ctx, sdk.NewCreateHybridTableRequest(id, columns).WithComment("original"))
			require.NoError(t, err)
			t.Cleanup(testClientHelper().HybridTable.DropFunc(t, id))

			err = client.HybridTables.Create(ctx, sdk.NewCreateHybridTableRequest(id, columns).WithOrReplace(true).WithComment("replaced"))
			require.NoError(t, err)

			assertThatObject(t, objectassert.HybridTable(t, id).
				HasComment("replaced"))
		})

		t.Run("if not exists", func(t *testing.T) {
			id := testClientHelper().Ids.RandomSchemaObjectIdentifier()
			columns := sdk.HybridTableColumnsConstraintsAndIndexesRequest{
				Columns: []sdk.HybridTableColumnRequest{
					{Name: "ID", DataType: testdatatypes.DataTypeNumber_38_0, InlineConstraint: &sdk.ColumnInlineConstraint{Type: sdk.ColumnConstraintTypePrimaryKey}},
				},
			}
			err := client.HybridTables.Create(ctx, sdk.NewCreateHybridTableRequest(id, columns).WithIfNotExists(true))
			require.NoError(t, err)
			t.Cleanup(testClientHelper().HybridTable.DropFunc(t, id))

			err = client.HybridTables.Create(ctx, sdk.NewCreateHybridTableRequest(id, columns).WithIfNotExists(true))
			require.NoError(t, err)
		})

		t.Run("with retention parameters", func(t *testing.T) {
			id := testClientHelper().Ids.RandomSchemaObjectIdentifier()
			columns := sdk.HybridTableColumnsConstraintsAndIndexesRequest{
				Columns: []sdk.HybridTableColumnRequest{
					{Name: "ID", DataType: testdatatypes.DataTypeNumber_38_0, InlineConstraint: &sdk.ColumnInlineConstraint{Type: sdk.ColumnConstraintTypePrimaryKey}},
				},
			}
			err := client.HybridTables.Create(ctx, sdk.NewCreateHybridTableRequest(id, columns).
				WithDataRetentionTimeInDays(5).
				WithMaxDataExtensionTimeInDays(10))
			require.NoError(t, err)
			t.Cleanup(testClientHelper().HybridTable.DropFunc(t, id))

			// Both parameters must be set at TABLE level by the CREATE itself,
			// proving they are accepted in CREATE HYBRID TABLE despite the docs omission.
			assertThatObject(t, objectparametersassert.HybridTableParameters(t, id).
				HasDataRetentionTimeInDays(5).
				HasMaxDataExtensionTimeInDays(10))
		})
	})

	t.Run("create operations - error cases", func(t *testing.T) {
		t.Run("missing primary key", func(t *testing.T) {
			id := testClientHelper().Ids.RandomSchemaObjectIdentifier()
			columns := sdk.HybridTableColumnsConstraintsAndIndexesRequest{
				Columns: []sdk.HybridTableColumnRequest{
					{Name: "ID", DataType: testdatatypes.DataTypeNumber_38_0},
				},
			}
			err := client.HybridTables.Create(ctx, sdk.NewCreateHybridTableRequest(id, columns))
			require.ErrorContains(t, err, "primary key")
		})
	})

	t.Run("alter operations", func(t *testing.T) {
		t.Run("rename", func(t *testing.T) {
			id, cleanup := testClientHelper().HybridTable.Create(t)
			t.Cleanup(cleanup)

			newId := testClientHelper().Ids.RandomSchemaObjectIdentifier()
			err := client.HybridTables.Alter(ctx, sdk.NewAlterHybridTableRequest(id).WithRenameTo(newId))
			require.NoError(t, err)
			t.Cleanup(testClientHelper().HybridTable.DropFunc(t, newId))

			_, err = client.HybridTables.ShowByID(ctx, id)
			require.ErrorIs(t, err, collections.ErrObjectNotFound)

			assertThatObject(t, objectassert.HybridTable(t, newId).
				HasName(newId.Name()))
		})

		t.Run("add and drop column", func(t *testing.T) {
			id, cleanup := testClientHelper().HybridTable.CreateWithColumns(t, []sdk.HybridTableColumnRequest{
				{Name: "ID", DataType: testdatatypes.DataTypeNumber_38_0, InlineConstraint: &sdk.ColumnInlineConstraint{Type: sdk.ColumnConstraintTypePrimaryKey}},
				{Name: "NAME", DataType: testdatatypes.DataTypeVarchar_100},
			})
			t.Cleanup(cleanup)

			colComment := "email column"
			err := client.HybridTables.Alter(ctx, sdk.NewAlterHybridTableRequest(id).
				WithAddColumnAction(*sdk.NewHybridTableAddColumnActionRequest("EMAIL", testdatatypes.DataTypeVarchar_200).WithIfNotExists(true).WithComment(colComment)))
			require.NoError(t, err)

			details, err := client.HybridTables.Describe(ctx, id)
			require.NoError(t, err)
			require.Len(t, details, 3)
			require.Equal(t, "EMAIL", details[2].Name)
			require.Equal(t, colComment, details[2].Comment)

			err = client.HybridTables.Alter(ctx, sdk.NewAlterHybridTableRequest(id).
				WithDropColumnAction(*sdk.NewHybridTableDropColumnActionRequest([]sdk.Column{{Value: "NAME"}}).WithIfExists(true)))
			require.NoError(t, err)

			details, err = client.HybridTables.Describe(ctx, id)
			require.NoError(t, err)
			require.Len(t, details, 2)
			require.Equal(t, "ID", details[0].Name)
			require.Equal(t, "EMAIL", details[1].Name)

			// Test ADD COLUMN with Collate and DefaultValue
			defaultVal := "'N/A'"
			err = client.HybridTables.Alter(ctx, sdk.NewAlterHybridTableRequest(id).
				WithAddColumnAction(*sdk.NewHybridTableAddColumnActionRequest("NOTES", testdatatypes.DataTypeVarchar_200).
					WithCollate("en-ci").
					WithDefaultValue(sdk.ColumnDefaultValue{Expression: &defaultVal})))
			require.NoError(t, err)

			details, err = client.HybridTables.Describe(ctx, id)
			require.NoError(t, err)
			require.Len(t, details, 3)
			require.Equal(t, "NOTES", details[2].Name)
			require.NotEmpty(t, details[2].Default)

			// NOTE: InlineConstraint on ADD COLUMN is not tested — hybrid tables reject
			// adding UNIQUE/FK constraints post-creation (same limitation as ADD CONSTRAINT).
		})

		t.Run("alter column - set data type and comment", func(t *testing.T) {
			id, cleanup := testClientHelper().HybridTable.CreateWithColumns(t, []sdk.HybridTableColumnRequest{
				{Name: "ID", DataType: testdatatypes.DataTypeNumber_38_0, InlineConstraint: &sdk.ColumnInlineConstraint{Type: sdk.ColumnConstraintTypePrimaryKey}},
				{Name: "NAME", DataType: testdatatypes.DataTypeVarchar_100},
			})
			t.Cleanup(cleanup)

			err := client.HybridTables.Alter(ctx, sdk.NewAlterHybridTableRequest(id).
				WithAlterColumnAction([]sdk.HybridTableAlterColumnActionRequest{
					*sdk.NewHybridTableAlterColumnActionRequest("NAME").WithDataType(testdatatypes.DataTypeVarchar_500),
				}))
			require.NoError(t, err)

			columnComment := "widened column"
			err = client.HybridTables.Alter(ctx, sdk.NewAlterHybridTableRequest(id).
				WithAlterColumnAction([]sdk.HybridTableAlterColumnActionRequest{
					*sdk.NewHybridTableAlterColumnActionRequest("NAME").WithComment(columnComment),
				}))
			require.NoError(t, err)

			details, err := client.HybridTables.Describe(ctx, id)
			require.NoError(t, err)
			require.Equal(t, testdatatypes.DataTypeVarchar_500, details[1].Type)
			require.Equal(t, "VARCHAR(500)", details[1].DataTypeRaw)
			require.Equal(t, columnComment, details[1].Comment)

			err = client.HybridTables.Alter(ctx, sdk.NewAlterHybridTableRequest(id).
				WithAlterColumnAction([]sdk.HybridTableAlterColumnActionRequest{
					*sdk.NewHybridTableAlterColumnActionRequest("NAME").WithUnsetComment(true),
				}))
			require.NoError(t, err)

			details, err = client.HybridTables.Describe(ctx, id)
			require.NoError(t, err)
			require.Empty(t, details[1].Comment)
		})

		// NOTE: ALTER TABLE UNSET COMMENT succeeds on hybrid tables.
		// Other UNSET properties may or may not be supported.

		t.Run("set properties", func(t *testing.T) {
			id, cleanup := testClientHelper().HybridTable.Create(t)
			t.Cleanup(cleanup)

			// Set comment (also tests IfExists)
			err := client.HybridTables.Alter(ctx, sdk.NewAlterHybridTableRequest(id).WithIfExists(true).
				WithSet(*sdk.NewHybridTableSetPropertiesRequest().WithComment("new comment")))
			require.NoError(t, err)
			assertThatObject(t, objectassert.HybridTable(t, id).HasComment("new comment"))

			// Overwrite comment (UNSET is not supported for hybrid tables)
			err = client.HybridTables.Alter(ctx, sdk.NewAlterHybridTableRequest(id).
				WithSet(*sdk.NewHybridTableSetPropertiesRequest().WithComment("updated comment")))
			require.NoError(t, err)
			assertThatObject(t, objectassert.HybridTable(t, id).HasComment("updated comment"))

			// Set data retention
			err = client.HybridTables.Alter(ctx, sdk.NewAlterHybridTableRequest(id).
				WithSet(*sdk.NewHybridTableSetPropertiesRequest().WithDataRetentionTimeInDays(7)))
			require.NoError(t, err)
			assertThatObject(t, objectparametersassert.HybridTableParameters(t, id).HasDataRetentionTimeInDays(7))

			// Set max data extension
			err = client.HybridTables.Alter(ctx, sdk.NewAlterHybridTableRequest(id).
				WithSet(*sdk.NewHybridTableSetPropertiesRequest().WithMaxDataExtensionTimeInDays(28)))
			require.NoError(t, err)
			assertThatObject(t, objectparametersassert.HybridTableParameters(t, id).HasMaxDataExtensionTimeInDays(28))
		})

		t.Run("set both retention parameters in single ALTER", func(t *testing.T) {
			id, cleanup := testClientHelper().HybridTable.Create(t)
			t.Cleanup(cleanup)

			err := client.HybridTables.Alter(ctx, sdk.NewAlterHybridTableRequest(id).
				WithSet(*sdk.NewHybridTableSetPropertiesRequest().
					WithDataRetentionTimeInDays(5).
					WithMaxDataExtensionTimeInDays(14)))
			require.NoError(t, err, "ALTER SET with both retention parameters must succeed")

			params, err := client.HybridTables.ShowParameters(ctx, id)
			require.NoError(t, err)

			retention, err := collections.FindFirst(params, func(p *sdk.Parameter) bool {
				return p.Key == string(sdk.ObjectParameterDataRetentionTimeInDays)
			})
			require.NoError(t, err, "DATA_RETENTION_TIME_IN_DAYS must be present in ShowParameters")
			require.Equal(t, "5", (*retention).Value)
			require.Equal(t, sdk.ParameterTypeTable, (*retention).Level)

			maxExtension, err := collections.FindFirst(params, func(p *sdk.Parameter) bool {
				return p.Key == string(sdk.ObjectParameterMaxDataExtensionTimeInDays)
			})
			require.NoError(t, err, "MAX_DATA_EXTENSION_TIME_IN_DAYS must be present in ShowParameters")
			require.Equal(t, "14", (*maxExtension).Value)
			require.Equal(t, sdk.ParameterTypeTable, (*maxExtension).Level)
		})

		t.Run("show parameters", func(t *testing.T) {
			id, cleanup := testClientHelper().HybridTable.Create(t)
			t.Cleanup(cleanup)

			// Parity: client.Parameters.ShowParameters with ParametersIn{Table: id} returns the same
			// payload as the HybridTables extension method.
			parametersDirect, err := client.Parameters.ShowParameters(ctx, &sdk.ShowParametersOptions{
				In: &sdk.ParametersIn{Table: id},
			})
			require.NoError(t, err)
			require.NotEmpty(t, parametersDirect)

			parametersExt, err := client.HybridTables.ShowParameters(ctx, id)
			require.NoError(t, err)
			require.Equal(t, parametersDirect, parametersExt)

			// After SET, the TABLE-level Level value is returned for that parameter.
			err = client.HybridTables.Alter(ctx, sdk.NewAlterHybridTableRequest(id).
				WithSet(*sdk.NewHybridTableSetPropertiesRequest().WithDataRetentionTimeInDays(3)))
			require.NoError(t, err)

			parametersAfterSet, err := client.HybridTables.ShowParameters(ctx, id)
			require.NoError(t, err)

			retention, err := collections.FindFirst(parametersAfterSet, func(p *sdk.Parameter) bool {
				return p.Key == string(sdk.ObjectParameterDataRetentionTimeInDays)
			})
			require.NoError(t, err, "DATA_RETENTION_TIME_IN_DAYS parameter must be present after SET")
			require.Equal(t, "3", (*retention).Value)
			require.Equal(t, sdk.ParameterTypeTable, (*retention).Level,
				"expected Level=%q (SHOW PARAMETERS returns TABLE for hybrid tables)", sdk.ParameterTypeTable)
		})

		t.Run("show object parameter", func(t *testing.T) {
			id, cleanup := testClientHelper().HybridTable.Create(t)
			t.Cleanup(cleanup)

			err := client.HybridTables.Alter(ctx, sdk.NewAlterHybridTableRequest(id).
				WithSet(*sdk.NewHybridTableSetPropertiesRequest().WithDataRetentionTimeInDays(3)))
			require.NoError(t, err)

			parameter, err := client.Parameters.ShowObjectParameter(ctx, sdk.ObjectParameterDataRetentionTimeInDays, sdk.Object{ObjectType: sdk.ObjectTypeHybridTable, Name: id})
			require.NoError(t, err)
			require.Equal(t, "3", parameter.Value)
			require.Equal(t, sdk.ParameterTypeTable, parameter.Level)
		})

		t.Run("unset properties", func(t *testing.T) {
			// Arrange: create the table with COMMENT and the retention properties set,
			// so the multi-property UNSET below has all three fields at non-default values.
			id := testClientHelper().Ids.RandomSchemaObjectIdentifier()
			err := client.HybridTables.Create(ctx, sdk.NewCreateHybridTableRequest(id, sdk.HybridTableColumnsConstraintsAndIndexesRequest{
				Columns: []sdk.HybridTableColumnRequest{
					{
						Name:     "id",
						DataType: testdatatypes.DataTypeInteger,
						InlineConstraint: &sdk.ColumnInlineConstraint{
							Type: sdk.ColumnConstraintTypePrimaryKey,
						},
					},
				},
			}).
				WithComment("to be unset").
				WithDataRetentionTimeInDays(3).
				WithMaxDataExtensionTimeInDays(7))
			require.NoError(t, err)
			t.Cleanup(testClientHelper().HybridTable.DropFunc(t, id))

			// Single-property UNSET — baseline (expected to succeed regardless of multi-property capability).
			err = client.HybridTables.Alter(ctx, sdk.NewAlterHybridTableRequest(id).
				WithUnset(*sdk.NewHybridTableUnsetPropertiesRequest().WithComment(true)))
			require.NoError(t, err, "single-property UNSET COMMENT must succeed")
			assertThatObject(t, objectassert.HybridTable(t, id).HasComment(""))

			// Re-set COMMENT (cleared by the single-UNSET above) so the multi-UNSET
			// has all three properties at non-default values to clear in one ALTER.
			err = client.HybridTables.Alter(ctx, sdk.NewAlterHybridTableRequest(id).
				WithSet(*sdk.NewHybridTableSetPropertiesRequest().WithComment("about to be multi-unset")))
			require.NoError(t, err, "re-SET COMMENT must succeed before multi-UNSET")

			// Multi-property UNSET (COMMENT + DATA_RETENTION_TIME_IN_DAYS + MAX_DATA_EXTENSION_TIME_IN_DAYS)
			// in a single ALTER. The SDK emits `UNSET COMMENT, DATA_RETENTION_TIME_IN_DAYS,
			// MAX_DATA_EXTENSION_TIME_IN_DAYS` (comma-separated) — the form the parser accepts.
			// Mirrors NetworkPolicyUnset in pkg/sdk/network_policies_gen.go:74.
			err = client.HybridTables.Alter(ctx, sdk.NewAlterHybridTableRequest(id).
				WithUnset(*sdk.NewHybridTableUnsetPropertiesRequest().
					WithComment(true).
					WithDataRetentionTimeInDays(true).
					WithMaxDataExtensionTimeInDays(true)))
			require.NoError(t, err, "multi-property UNSET in a single ALTER must succeed")

			// Verify COMMENT is cleared and the TABLE-level override on the two
			// retention parameters is gone. The fallback level (ACCOUNT/DATABASE/SCHEMA/default)
			// is environment-dependent, so we only assert what we changed, not the inherited level.
			assertThatObject(t, objectassert.HybridTable(t, id).HasComment(""))
			parametersAfterUnset, err := client.HybridTables.ShowParameters(ctx, id)
			require.NoError(t, err)
			for _, p := range parametersAfterUnset {
				if p.Key == string(sdk.ObjectParameterDataRetentionTimeInDays) || p.Key == string(sdk.ObjectParameterMaxDataExtensionTimeInDays) {
					require.NotEqual(t, sdk.ParameterTypeTable, p.Level, "TABLE-level override for %s must be cleared after UNSET", p.Key)
				}
			}

			// UNSET with IfExists — ensures the ALTER wrapper works for UNSET too.
			err = client.HybridTables.Alter(ctx, sdk.NewAlterHybridTableRequest(id).WithIfExists(true).
				WithUnset(*sdk.NewHybridTableUnsetPropertiesRequest().WithComment(true)))
			require.NoError(t, err, "UNSET with IfExists must succeed on existing table")
		})

		// NOTE: The following ALTER TABLE SET properties are NOT supported on hybrid tables and are
		// therefore absent from HybridTableSetProperties in the SDK — no tests are added for them:
		//   - CHANGE_TRACKING: hybrid tables use an internal mechanism for change tracking; this
		//     property is not user-configurable on hybrid tables.
		//   - DEFAULT_DDL_COLLATION: not supported on hybrid tables per Snowflake documentation.
		//   - ENABLE_SCHEMA_EVOLUTION: schema evolution is not supported on hybrid tables.
		//   - CONTACT / CONTACT_PURPOSE: governance/data-sharing fields not applicable to hybrid tables.
		//   - ROW_TIMESTAMP: row-level timestamp designation is not supported on hybrid tables.
		// Attempting any of these via raw SQL results in a runtime error from Snowflake. The SDK
		// intentionally omits them from HybridTableSetProperties.

		// ALTER TABLE ADD UNIQUE and ADD FOREIGN KEY work on an empty hybrid table, like on a standard table. See
		// TestInt_TableConstraints_StandardAndHybrid for how constraints differ between the two table types.

		t.Run("rename and drop constraint", func(t *testing.T) {
			id := testClientHelper().Ids.RandomSchemaObjectIdentifier()
			columns := sdk.HybridTableColumnsConstraintsAndIndexesRequest{
				Columns: []sdk.HybridTableColumnRequest{
					{Name: "ID", DataType: testdatatypes.DataTypeNumber_38_0, InlineConstraint: &sdk.ColumnInlineConstraint{Type: sdk.ColumnConstraintTypePrimaryKey}},
					{Name: "CODE", DataType: testdatatypes.DataTypeVarchar_50},
				},
				OutOfLineConstraint: []sdk.HybridTableOutOfLineConstraintRequest{
					{Name: sdk.String("uq_code"), ColumnConstraintType: sdk.ColumnConstraintTypeUnique, Columns: []sdk.Column{{Value: "CODE"}}},
				},
			}
			_, cleanup := testClientHelper().HybridTable.CreateWithRequest(t, id, columns)
			t.Cleanup(cleanup)

			err := client.HybridTables.Alter(ctx, sdk.NewAlterHybridTableRequest(id).
				WithConstraintAction(*sdk.NewHybridTableConstraintActionRequest().
					WithRename(*sdk.NewHybridTableConstraintActionRenameRequest("uq_code", "uq_code_renamed"))))
			require.NoError(t, err)

			details, err := client.HybridTables.Describe(ctx, id)
			require.NoError(t, err)
			require.True(t, details[1].UniqueKey)

			err = client.HybridTables.Alter(ctx, sdk.NewAlterHybridTableRequest(id).
				WithConstraintAction(*sdk.NewHybridTableConstraintActionRequest().
					WithDrop(*sdk.NewHybridTableConstraintActionDropRequest().WithConstraintName("uq_code_renamed"))))
			require.NoError(t, err)

			details, err = client.HybridTables.Describe(ctx, id)
			require.NoError(t, err)
			require.False(t, details[1].UniqueKey)
		})

		t.Run("alter column - drop default", func(t *testing.T) {
			id, cleanup := testClientHelper().HybridTable.CreateWithRequest(t,
				testClientHelper().Ids.RandomSchemaObjectIdentifier(),
				sdk.HybridTableColumnsConstraintsAndIndexesRequest{
					Columns: []sdk.HybridTableColumnRequest{
						{Name: "ID", DataType: testdatatypes.DataTypeNumber_38_0, InlineConstraint: &sdk.ColumnInlineConstraint{Type: sdk.ColumnConstraintTypePrimaryKey}},
						{Name: "STATUS", DataType: testdatatypes.DataTypeVarchar_50, DefaultValue: &sdk.ColumnDefaultValue{Expression: sdk.String("'ACTIVE'")}},
					},
				})
			t.Cleanup(cleanup)

			err := client.HybridTables.Alter(ctx, sdk.NewAlterHybridTableRequest(id).
				WithAlterColumnAction([]sdk.HybridTableAlterColumnActionRequest{
					*sdk.NewHybridTableAlterColumnActionRequest("STATUS").WithDropDefault(true),
				}))
			require.NoError(t, err)

			details, err := client.HybridTables.Describe(ctx, id)
			require.NoError(t, err)
			require.Empty(t, details[1].Default)
		})

		// NOTE: AlterColumn.SetDefault (SET DEFAULT seq.NEXTVAL) is not tested — it is unclear
		// whether hybrid tables support sequence-based column defaults set post-creation.
		// This needs clarification with the Snowflake table team before a test can be added.

		t.Run("drop constraint - by type", func(t *testing.T) {
			// Drop UNIQUE by type
			id := testClientHelper().Ids.RandomSchemaObjectIdentifier()
			columns := sdk.HybridTableColumnsConstraintsAndIndexesRequest{
				Columns: []sdk.HybridTableColumnRequest{
					{Name: "ID", DataType: testdatatypes.DataTypeNumber_38_0, InlineConstraint: &sdk.ColumnInlineConstraint{Type: sdk.ColumnConstraintTypePrimaryKey}},
					{Name: "EMAIL", DataType: testdatatypes.DataTypeVarchar_255},
				},
				OutOfLineConstraint: []sdk.HybridTableOutOfLineConstraintRequest{
					{ColumnConstraintType: sdk.ColumnConstraintTypeUnique, Columns: []sdk.Column{{Value: "EMAIL"}}},
				},
			}
			_, cleanup := testClientHelper().HybridTable.CreateWithRequest(t, id, columns)
			t.Cleanup(cleanup)

			err := client.HybridTables.Alter(ctx, sdk.NewAlterHybridTableRequest(id).
				WithConstraintAction(*sdk.NewHybridTableConstraintActionRequest().
					WithDrop(*sdk.NewHybridTableConstraintActionDropRequest().WithUnique(true).WithColumns([]sdk.Column{{Value: "EMAIL"}}).WithCascade(true))))
			require.NoError(t, err)

			details, err := client.HybridTables.Describe(ctx, id)
			require.NoError(t, err)
			require.False(t, details[1].UniqueKey)

			// Drop FOREIGN KEY by type
			parentId, parentCleanup := testClientHelper().HybridTable.CreateWithColumns(t, []sdk.HybridTableColumnRequest{
				{Name: "PID", DataType: testdatatypes.DataTypeNumber_38_0, InlineConstraint: &sdk.ColumnInlineConstraint{Type: sdk.ColumnConstraintTypePrimaryKey}},
			})
			t.Cleanup(parentCleanup)

			childId := testClientHelper().Ids.RandomSchemaObjectIdentifier()
			_, childCleanup := testClientHelper().HybridTable.CreateWithRequest(t, childId, sdk.HybridTableColumnsConstraintsAndIndexesRequest{
				Columns: []sdk.HybridTableColumnRequest{
					{Name: "CID", DataType: testdatatypes.DataTypeNumber_38_0, InlineConstraint: &sdk.ColumnInlineConstraint{Type: sdk.ColumnConstraintTypePrimaryKey}},
					{Name: "PARENT_REF", DataType: testdatatypes.DataTypeNumber_38_0},
				},
				OutOfLineConstraint: []sdk.HybridTableOutOfLineConstraintRequest{
					{
						ColumnConstraintType: sdk.ColumnConstraintTypeForeignKey, Columns: []sdk.Column{{Value: "PARENT_REF"}},
						ForeignKey: &sdk.HybridTableOutOfLineForeignKeyRequest{TableName: parentId, ColumnNames: []sdk.Column{{Value: "PID"}}},
					},
				},
			})
			t.Cleanup(childCleanup)

			err = client.HybridTables.Alter(ctx, sdk.NewAlterHybridTableRequest(childId).
				WithConstraintAction(*sdk.NewHybridTableConstraintActionRequest().
					WithDrop(*sdk.NewHybridTableConstraintActionDropRequest().WithForeignKey(true).WithColumns([]sdk.Column{{Value: "PARENT_REF"}}).WithRestrict(true))))
			require.NoError(t, err)
		})

		// A hybrid table is altered with Tables in the tests below, because HybridTables cannot add or alter constraints.
		createWithPrimaryKey := func(t *testing.T) sdk.SchemaObjectIdentifier {
			t.Helper()
			id, cleanup := testClientHelper().HybridTable.CreateWithColumns(t, []sdk.HybridTableColumnRequest{
				{Name: "ID", DataType: testdatatypes.DataTypeNumber_38_0, InlineConstraint: &sdk.ColumnInlineConstraint{Name: sdk.String("PK_ID"), Type: sdk.ColumnConstraintTypePrimaryKey}},
				{Name: "CODE", DataType: testdatatypes.DataTypeVarchar_50},
				{Name: "EXTRA", DataType: testdatatypes.DataTypeNumber_38_0},
			})
			t.Cleanup(cleanup)
			return id
		}

		t.Run("primary key cannot be dropped or redefined", func(t *testing.T) {
			id := createWithPrimaryKey(t)

			err := client.Tables.Alter(ctx, sdk.NewAlterTableRequest(id).
				WithConstraintAction(*sdk.NewTableConstraintActionRequest().WithDrop(*sdk.NewTableConstraintDropActionRequest().WithPrimaryKey(true))))
			require.ErrorContains(t, err, "primary key of a hybrid table cannot be dropped")

			err = client.Tables.Alter(ctx, sdk.NewAlterTableRequest(id).
				WithConstraintAction(*sdk.NewTableConstraintActionRequest().WithDrop(*sdk.NewTableConstraintDropActionRequest().WithConstraintName("PK_ID"))))
			require.ErrorContains(t, err, "primary key of a hybrid table cannot be dropped")

			err = client.Tables.Alter(ctx, sdk.NewAlterTableRequest(id).
				WithConstraintAction(*sdk.NewTableConstraintActionRequest().WithAdd(*sdk.NewTableOutOfLineConstraintRequest().WithUniquePK(*sdk.NewTableOutOfLineUniquePKRequest().
					WithPrimaryKey(true).WithName("PK_CODE").WithColumns([]sdk.Column{{Value: "CODE"}})))))
			require.ErrorContains(t, err, "cannot be redefined")
		})

		t.Run("add constraint - rely, not enforced, and check are rejected", func(t *testing.T) {
			id := createWithPrimaryKey(t)
			addUnique := func(unique *sdk.TableOutOfLineUniquePKRequest) error {
				return client.Tables.Alter(ctx, sdk.NewAlterTableRequest(id).
					WithConstraintAction(*sdk.NewTableConstraintActionRequest().WithAdd(*sdk.NewTableOutOfLineConstraintRequest().
						WithUniquePK(*unique.WithUnique(true).WithName("UQ_CODE").WithColumns([]sdk.Column{{Value: "CODE"}})))))
			}

			require.ErrorContains(t, addUnique(sdk.NewTableOutOfLineUniquePKRequest().WithRely(true)), "RELY can only be set after the constraint is completely built")
			require.ErrorContains(t, addUnique(sdk.NewTableOutOfLineUniquePKRequest().WithNotEnforced(true)), "invalid constraint property")

			err := client.Tables.Alter(ctx, sdk.NewAlterTableRequest(id).
				WithConstraintAction(*sdk.NewTableConstraintActionRequest().WithAdd(*sdk.NewTableOutOfLineConstraintRequest().
					WithCH(*sdk.NewTableOutOfLineCHRequest("ID > 0").WithName("CH_ID").WithEnableNovalidate(true)))))
			require.ErrorContains(t, err, "Unsupported table type for CHECK constraint")

			constraints, err := client.HybridTables.GetConstraints(ctx, id)
			require.NoError(t, err)
			require.Len(t, constraints, 1)
		})

		t.Run("add constraint - enable creates the constraint", func(t *testing.T) {
			id := createWithPrimaryKey(t)

			err := client.Tables.Alter(ctx, sdk.NewAlterTableRequest(id).
				WithConstraintAction(*sdk.NewTableConstraintActionRequest().WithAdd(*sdk.NewTableOutOfLineConstraintRequest().WithUniquePK(*sdk.NewTableOutOfLineUniquePKRequest().
					WithUnique(true).WithName("UQ_CODE").WithColumns([]sdk.Column{{Value: "CODE"}}).WithEnable(true)))))
			require.NoError(t, err)

			constraints, err := client.HybridTables.GetConstraints(ctx, id)
			require.NoError(t, err)
			require.Len(t, constraints, 2)
			require.Equal(t, "UQ_CODE", constraints[1].Name)
		})

		t.Run("add constraint - foreign key actions are rejected", func(t *testing.T) {
			id, parentId := createWithPrimaryKey(t), createWithPrimaryKey(t)

			err := client.Tables.Alter(ctx, sdk.NewAlterTableRequest(id).
				WithConstraintAction(*sdk.NewTableConstraintActionRequest().WithAdd(*sdk.NewTableOutOfLineConstraintRequest().WithFK(*sdk.NewTableOutOfLineFKRequest(parentId).
					WithName("FK_EXTRA").
					WithColumns([]sdk.Column{{Value: "EXTRA"}}).
					WithRefColumns([]sdk.Column{{Value: "ID"}}).
					WithOn(*sdk.NewForeignKeyOnAction().WithOnDelete(new(sdk.ForeignKeyActionCascade)))))))
			require.ErrorContains(t, err, "Unsupported feature 'Delete action for the constraint'")
		})

		t.Run("alter constraint - a comment alone keeps rely", func(t *testing.T) {
			id := createWithPrimaryKey(t)

			err := client.Tables.Alter(ctx, sdk.NewAlterTableRequest(id).
				WithConstraintAction(*sdk.NewTableConstraintActionRequest().WithAlter(*sdk.NewTableConstraintAlterActionRequest().WithConstraintName("PK_ID").WithRely(true))))
			require.NoError(t, err)
			err = client.Tables.Alter(ctx, sdk.NewAlterTableRequest(id).
				WithConstraintAction(*sdk.NewTableConstraintActionRequest().WithAlter(*sdk.NewTableConstraintAlterActionRequest().WithConstraintName("PK_ID").WithComment("a comment"))))
			require.NoError(t, err)

			constraints, err := client.HybridTables.GetConstraints(ctx, id)
			require.NoError(t, err)
			require.Equal(t, []sdk.HybridTableConstraint{
				{Name: "PK_ID", Kind: sdk.ColumnConstraintTypePrimaryKey, Columns: []string{"ID"}, Rely: true, Comment: new("a comment")},
			}, constraints)
		})

		t.Run("clustering operations", func(t *testing.T) {
			// Snowflake currently rejects CLUSTER BY on hybrid tables (error 391407).
			// We verify the SDK generates valid SQL and Snowflake returns the expected error.
			id, cleanup := testClientHelper().HybridTable.CreateWithColumns(t, []sdk.HybridTableColumnRequest{
				{Name: "ID", DataType: testdatatypes.DataTypeNumber_38_0, InlineConstraint: &sdk.ColumnInlineConstraint{Type: sdk.ColumnConstraintTypePrimaryKey}},
				{Name: "CATEGORY", DataType: testdatatypes.DataTypeVarchar_50},
			})
			t.Cleanup(cleanup)

			err := client.HybridTables.Alter(ctx, sdk.NewAlterHybridTableRequest(id).
				WithClusteringAction(*sdk.NewHybridTableClusteringActionRequest().WithClusterBy([]string{"CATEGORY"})))
			require.ErrorContains(t, err, "CLUSTER BY cannot be set for a hybrid table")
		})
	})

	t.Run("show filter operations", func(t *testing.T) {
		t.Run("SHOW with LIKE - single table", func(t *testing.T) {
			id, cleanup := testClientHelper().HybridTable.Create(t)
			t.Cleanup(cleanup)

			tables, err := client.HybridTables.Show(ctx, sdk.NewShowHybridTableRequest().
				WithLike(sdk.Like{Pattern: sdk.String(id.Name())}))
			require.NoError(t, err)
			require.Len(t, tables, 1)
		})

		t.Run("SHOW with LIKE - excludes non-matching", func(t *testing.T) {
			id1, cleanup1 := testClientHelper().HybridTable.Create(t)
			t.Cleanup(cleanup1)
			id2, cleanup2 := testClientHelper().HybridTable.Create(t)
			t.Cleanup(cleanup2)

			tables, err := client.HybridTables.Show(ctx, sdk.NewShowHybridTableRequest().
				WithLike(sdk.Like{Pattern: sdk.String(id1.Name())}))
			require.NoError(t, err)
			require.Len(t, tables, 1)
			require.Equal(t, id1.Name(), tables[0].Name)
			// Verify the other table is NOT returned
			for _, tbl := range tables {
				require.NotEqual(t, id2.Name(), tbl.Name)
			}
		})

		t.Run("SHOW with IN DATABASE", func(t *testing.T) {
			id, cleanup := testClientHelper().HybridTable.Create(t)
			t.Cleanup(cleanup)

			tables, err := client.HybridTables.Show(ctx, sdk.NewShowHybridTableRequest().
				WithIn(sdk.In{Database: sdk.NewAccountObjectIdentifier(id.DatabaseName())}).
				WithLike(sdk.Like{Pattern: sdk.String(id.Name())}))
			require.NoError(t, err)
			require.Len(t, tables, 1)
			require.Equal(t, id.Name(), tables[0].Name)
		})

		t.Run("SHOW with IN SCHEMA", func(t *testing.T) {
			id1, cleanup1 := testClientHelper().HybridTable.Create(t)
			t.Cleanup(cleanup1)

			// Create a second schema with a same-named table
			schema, schemaCleanup := testClientHelper().Schema.CreateSchema(t)
			t.Cleanup(schemaCleanup)

			id2InOtherSchema := testClientHelper().Ids.NewSchemaObjectIdentifierInSchema(id1.Name(), schema.ID())
			columns := sdk.HybridTableColumnsConstraintsAndIndexesRequest{
				Columns: []sdk.HybridTableColumnRequest{
					{Name: "ID", DataType: testdatatypes.DataTypeNumber_38_0, InlineConstraint: &sdk.ColumnInlineConstraint{Type: sdk.ColumnConstraintTypePrimaryKey}},
				},
			}
			_, cleanup2 := testClientHelper().HybridTable.CreateWithRequest(t, id2InOtherSchema, columns)
			t.Cleanup(cleanup2)

			// Query IN SCHEMA should return only the table in the original schema
			tables, err := client.HybridTables.Show(ctx, sdk.NewShowHybridTableRequest().
				WithIn(sdk.In{Schema: sdk.NewDatabaseObjectIdentifier(id1.DatabaseName(), id1.SchemaName())}).
				WithLike(sdk.Like{Pattern: sdk.String(id1.Name())}))
			require.NoError(t, err)
			require.Len(t, tables, 1)
			require.Equal(t, id1.SchemaName(), tables[0].SchemaName)
		})

		t.Run("SHOW with STARTS WITH", func(t *testing.T) {
			prefix := "HTSWTEST"
			otherPrefix := "XOTHER"
			columns := sdk.HybridTableColumnsConstraintsAndIndexesRequest{
				Columns: []sdk.HybridTableColumnRequest{
					{Name: "ID", DataType: testdatatypes.DataTypeNumber_38_0, InlineConstraint: &sdk.ColumnInlineConstraint{Type: sdk.ColumnConstraintTypePrimaryKey}},
				},
			}

			id1 := testClientHelper().Ids.RandomSchemaObjectIdentifierWithPrefix(prefix)
			_, c1 := testClientHelper().HybridTable.CreateWithRequest(t, id1, columns)
			t.Cleanup(c1)

			id2 := testClientHelper().Ids.RandomSchemaObjectIdentifierWithPrefix(otherPrefix)
			_, c2 := testClientHelper().HybridTable.CreateWithRequest(t, id2, columns)
			t.Cleanup(c2)

			tables, err := client.HybridTables.Show(ctx, sdk.NewShowHybridTableRequest().WithStartsWith(prefix))
			require.NoError(t, err)

			var found1, found2 bool
			for _, tbl := range tables {
				if tbl.Name == id1.Name() {
					found1 = true
				}
				if tbl.Name == id2.Name() {
					found2 = true
				}
			}
			require.True(t, found1, "expected table with matching prefix to be returned")
			require.False(t, found2, "expected table with non-matching prefix to be excluded")
		})

		t.Run("SHOW with LIMIT", func(t *testing.T) {
			prefix := "HTLIMTEST"
			columns := sdk.HybridTableColumnsConstraintsAndIndexesRequest{
				Columns: []sdk.HybridTableColumnRequest{
					{Name: "ID", DataType: testdatatypes.DataTypeNumber_38_0, InlineConstraint: &sdk.ColumnInlineConstraint{Type: sdk.ColumnConstraintTypePrimaryKey}},
				},
			}
			id1 := testClientHelper().Ids.RandomSchemaObjectIdentifierWithPrefix(prefix)
			id2 := testClientHelper().Ids.RandomSchemaObjectIdentifierWithPrefix(prefix)
			_, c1 := testClientHelper().HybridTable.CreateWithRequest(t, id1, columns)
			t.Cleanup(c1)
			_, c2 := testClientHelper().HybridTable.CreateWithRequest(t, id2, columns)
			t.Cleanup(c2)

			tables, err := client.HybridTables.Show(ctx, sdk.NewShowHybridTableRequest().
				WithStartsWith(prefix).WithLimit(sdk.LimitFrom{Rows: sdk.Int(1)}))
			require.NoError(t, err)
			require.Len(t, tables, 1)
		})

		t.Run("SHOW TERSE", func(t *testing.T) {
			id, cleanup := testClientHelper().HybridTable.Create(t)
			t.Cleanup(cleanup)

			tables, err := client.HybridTables.Show(ctx, sdk.NewShowHybridTableRequest().
				WithTerse(true).WithLike(sdk.Like{Pattern: sdk.String(id.Name())}))
			require.NoError(t, err)
			require.Len(t, tables, 1)
			require.Equal(t, id.Name(), tables[0].Name)
			require.NotZero(t, tables[0].CreatedOn)
			require.Nil(t, tables[0].Rows)
			require.Nil(t, tables[0].Bytes)
		})
	})

	t.Run("describe operations", func(t *testing.T) {
		t.Run("all fields validated", func(t *testing.T) {
			notNull := true
			id, cleanup := testClientHelper().HybridTable.CreateWithRequest(t,
				testClientHelper().Ids.RandomSchemaObjectIdentifier(),
				sdk.HybridTableColumnsConstraintsAndIndexesRequest{
					Columns: []sdk.HybridTableColumnRequest{
						{Name: "ID", DataType: testdatatypes.DataTypeNumber_38_0, InlineConstraint: &sdk.ColumnInlineConstraint{Type: sdk.ColumnConstraintTypePrimaryKey}},
						{Name: "EMAIL", DataType: testdatatypes.DataTypeVarchar_255, NotNull: &notNull},
					},
					OutOfLineConstraint: []sdk.HybridTableOutOfLineConstraintRequest{
						{ColumnConstraintType: sdk.ColumnConstraintTypeUnique, Columns: []sdk.Column{{Value: "EMAIL"}}},
					},
				})
			t.Cleanup(cleanup)

			details, err := client.HybridTables.Describe(ctx, id)
			require.NoError(t, err)
			require.Len(t, details, 2)

			// Validate all 13 fields for PK column
			pk := details[0]
			require.Equal(t, "ID", pk.Name)
			require.Equal(t, testdatatypes.DataTypeNumber_38_0, pk.Type)
			require.Equal(t, "NUMBER(38,0)", pk.DataTypeRaw)
			require.Equal(t, "COLUMN", pk.Kind)
			require.False(t, pk.IsNullable)
			require.True(t, pk.PrimaryKey)
			require.False(t, pk.UniqueKey)
			require.Empty(t, pk.Default)
			require.Empty(t, pk.Check)
			require.Empty(t, pk.Expression)
			require.Empty(t, pk.Comment)
			require.Empty(t, pk.PolicyName)
			require.Empty(t, pk.PrivacyDomain)
			require.Empty(t, pk.SchemaEvolutionRecord)

			// Validate all 13 fields for UNIQUE + NOT NULL column
			email := details[1]
			require.Equal(t, "EMAIL", email.Name)
			require.Equal(t, testdatatypes.DataTypeVarchar_255, email.Type)
			require.Equal(t, "VARCHAR(255)", email.DataTypeRaw)
			require.Equal(t, "COLUMN", email.Kind)
			require.False(t, email.IsNullable)
			require.False(t, email.PrimaryKey)
			require.True(t, email.UniqueKey)
			require.Empty(t, email.Default)
			require.Empty(t, email.Check)
			require.Empty(t, email.Expression)
			require.Empty(t, email.Comment)
			require.Empty(t, email.PolicyName)
			require.Empty(t, email.PrivacyDomain)
			require.Empty(t, email.SchemaEvolutionRecord)
		})

		t.Run("non-existent table", func(t *testing.T) {
			_, err := client.HybridTables.Describe(ctx, testClientHelper().Ids.RandomSchemaObjectIdentifier())
			require.ErrorIs(t, err, sdk.ErrObjectNotExistOrAuthorized)
		})
	})

	t.Run("show_by_id operations", func(t *testing.T) {
		t.Run("existing", func(t *testing.T) {
			id, cleanup := testClientHelper().HybridTable.Create(t)
			t.Cleanup(cleanup)

			ht, err := client.HybridTables.ShowByID(ctx, id)
			require.NoError(t, err)
			require.Equal(t, id.Name(), ht.Name)
			require.Equal(t, id.DatabaseName(), ht.DatabaseName)
			require.Equal(t, id.SchemaName(), ht.SchemaName)
		})

		t.Run("non-existent table", func(t *testing.T) {
			_, err := client.HybridTables.ShowByID(ctx, testClientHelper().Ids.RandomSchemaObjectIdentifier())
			require.ErrorIs(t, err, collections.ErrObjectNotFound)
		})
	})

	t.Run("drop operations", func(t *testing.T) {
		t.Run("basic drop", func(t *testing.T) {
			id, cleanup := testClientHelper().HybridTable.Create(t)
			t.Cleanup(cleanup)
			err := client.HybridTables.Drop(ctx, sdk.NewDropHybridTableRequest(id))
			require.NoError(t, err)
			_, err = client.HybridTables.ShowByID(ctx, id)
			require.ErrorIs(t, err, collections.ErrObjectNotFound)
		})

		t.Run("drop non-existent with IF EXISTS", func(t *testing.T) {
			err := client.HybridTables.Drop(ctx, sdk.NewDropHybridTableRequest(testClientHelper().Ids.RandomSchemaObjectIdentifier()).WithIfExists(true))
			require.NoError(t, err)
		})

		t.Run("drop non-existent without IF EXISTS", func(t *testing.T) {
			err := client.HybridTables.Drop(ctx, sdk.NewDropHybridTableRequest(testClientHelper().Ids.RandomSchemaObjectIdentifier()))
			require.ErrorIs(t, err, sdk.ErrObjectNotExistOrAuthorized)
		})

		t.Run("drop with CASCADE and RESTRICT", func(t *testing.T) {
			id1, cleanup1 := testClientHelper().HybridTable.Create(t)
			t.Cleanup(cleanup1)
			err := client.HybridTables.Drop(ctx, sdk.NewDropHybridTableRequest(id1).WithCascade(true))
			require.NoError(t, err)
			_, err = client.HybridTables.ShowByID(ctx, id1)
			require.ErrorIs(t, err, collections.ErrObjectNotFound)

			id2, cleanup2 := testClientHelper().HybridTable.Create(t)
			t.Cleanup(cleanup2)
			err = client.HybridTables.Drop(ctx, sdk.NewDropHybridTableRequest(id2).WithRestrict(true))
			require.NoError(t, err)
			_, err = client.HybridTables.ShowByID(ctx, id2)
			require.ErrorIs(t, err, collections.ErrObjectNotFound)
		})
	})

	// NOTE: INDEX operations (CREATE INDEX, DROP INDEX, SHOW INDEXES) are blocked by an SDK design
	// issue — Snowflake expects unqualified index names but the SDK generates fully qualified
	// identifiers. Index tests are omitted until the SDK identifier handling is resolved.
}

func TestInt_HybridTableConstraints(t *testing.T) {
	client := testClient(t)
	ctx := testContext(t)

	// Create a parent hybrid table: PK on id.
	parentId, parentCleanup := testClientHelper().HybridTable.CreateWithRequest(
		t,
		testClientHelper().Ids.RandomSchemaObjectIdentifier(),
		sdk.HybridTableColumnsConstraintsAndIndexesRequest{
			Columns: []sdk.HybridTableColumnRequest{
				{
					Name:     "ID",
					DataType: testdatatypes.DataTypeNumber,
					NotNull:  sdk.Bool(true),
					InlineConstraint: &sdk.ColumnInlineConstraint{
						Name: sdk.String("pk_parent"),
						Type: sdk.ColumnConstraintTypePrimaryKey,
					},
				},
				{
					Name:     "CODE",
					DataType: testdatatypes.DataTypeVarchar_50,
				},
			},
		},
	)
	t.Cleanup(parentCleanup)

	// Create the child table via SDK, controlling exact constraint names,
	// including an anonymous UNIQUE which Snowflake will assign a SYS_CONSTRAINT_* name.
	childId, childCleanup := testClientHelper().HybridTable.CreateWithRequest(
		t,
		testClientHelper().Ids.RandomSchemaObjectIdentifier(),
		sdk.HybridTableColumnsConstraintsAndIndexesRequest{
			Columns: []sdk.HybridTableColumnRequest{
				{Name: "ID", DataType: testdatatypes.DataTypeNumber, NotNull: sdk.Bool(true)},
				{Name: "PARENT_ID", DataType: testdatatypes.DataTypeNumber, NotNull: sdk.Bool(true)},
				{Name: "COL_A", DataType: testdatatypes.DataTypeVarchar_50},
				{Name: "COL_B", DataType: testdatatypes.DataTypeVarchar_50},
			},
			OutOfLineConstraint: []sdk.HybridTableOutOfLineConstraintRequest{
				{
					Name:                 sdk.String("pk_child"),
					ColumnConstraintType: sdk.ColumnConstraintTypePrimaryKey,
					Columns:              []sdk.Column{{Value: "ID"}},
				},
				{
					Name:                 sdk.String("uq_named"),
					ColumnConstraintType: sdk.ColumnConstraintTypeUnique,
					Columns:              []sdk.Column{{Value: "COL_A"}},
				},
				{
					// No Name → Snowflake assigns a SYS_CONSTRAINT_* name.
					ColumnConstraintType: sdk.ColumnConstraintTypeUnique,
					Columns:              []sdk.Column{{Value: "COL_B"}},
				},
				{
					Name:                 sdk.String("fk_named"),
					ColumnConstraintType: sdk.ColumnConstraintTypeForeignKey,
					Columns:              []sdk.Column{{Value: "PARENT_ID"}},
					ForeignKey:           &sdk.HybridTableOutOfLineForeignKeyRequest{TableName: parentId, ColumnNames: []sdk.Column{{Value: "ID"}}},
				},
			},
		},
	)
	t.Cleanup(childCleanup)

	constraints, err := client.HybridTables.GetConstraints(ctx, childId)
	require.NoError(t, err)

	t.Run("primary key", func(t *testing.T) {
		pks := collections.Filter(constraints, func(c sdk.HybridTableConstraint) bool { return c.Kind == sdk.ColumnConstraintTypePrimaryKey })
		require.Len(t, pks, 1, "expected exactly one PRIMARY KEY constraint")
		require.Equal(t, "pk_child", pks[0].Name)
		require.Equal(t, []string{"ID"}, pks[0].Columns)
	})

	t.Run("unique keys", func(t *testing.T) {
		uqs := collections.Filter(constraints, func(c sdk.HybridTableConstraint) bool { return c.Kind == sdk.ColumnConstraintTypeUnique })
		require.Len(t, uqs, 2, "expected exactly two UNIQUE constraints")

		// Named UNIQUE
		namedUQ, err := collections.FindFirst(uqs, func(c sdk.HybridTableConstraint) bool { return c.Name == "uq_named" })
		require.NoError(t, err, "expected UNIQUE constraint uq_named")
		require.Equal(t, []string{"COL_A"}, namedUQ.Columns)

		// Anonymous UNIQUE — Snowflake assigns a SYS_CONSTRAINT_* name.
		var anonUQ *sdk.HybridTableConstraint
		for i := range uqs {
			if strings.HasPrefix(uqs[i].Name, "SYS_CONSTRAINT_") {
				anonUQ = &uqs[i]
				break
			}
		}
		require.NotNil(t, anonUQ, "expected an anonymous UNIQUE constraint with SYS_CONSTRAINT_* name")
		require.Equal(t, []string{"COL_B"}, anonUQ.Columns)
	})

	t.Run("foreign keys", func(t *testing.T) {
		fks := collections.Filter(constraints, func(c sdk.HybridTableConstraint) bool { return c.Kind == sdk.ColumnConstraintTypeForeignKey })
		require.Len(t, fks, 1, "expected exactly one FOREIGN KEY constraint")
		require.Equal(t, "fk_named", fks[0].Name)
		require.Equal(t, []string{"PARENT_ID"}, fks[0].Columns)
		require.Equal(t, []string{"ID"}, fks[0].ReferencedColumns)
		require.Equal(t, parentId.DatabaseName(), fks[0].ReferencedTable.DatabaseName())
		require.Equal(t, parentId.SchemaName(), fks[0].ReferencedTable.SchemaName())
		require.Equal(t, parentId.Name(), fks[0].ReferencedTable.Name())
	})
}

// TestInt_HybridTableShowIndexes proves the existing ShowIndexes method returns the
// shapes the resource Read path relies on (settled in the design's step-1 e2e capture):
//   - user secondary indexes report is_unique = "N" (IsUnique points to false);
//   - the PK- and UNIQUE-backed indexes report "Y" (IsUnique points to true);
//   - columns / included_columns are bracketed, uppercase, comma-space lists.
//
// No SDK production code is exercised beyond the already-generated ShowIndexes.
func TestInt_HybridTableShowIndexes(t *testing.T) {
	client := testClient(t)
	ctx := testContext(t)

	id, cleanup := testClientHelper().HybridTable.CreateWithRequest(
		t,
		testClientHelper().Ids.RandomSchemaObjectIdentifier(),
		sdk.HybridTableColumnsConstraintsAndIndexesRequest{
			Columns: []sdk.HybridTableColumnRequest{
				{
					Name:     "ID",
					DataType: testdatatypes.DataTypeNumber,
					NotNull:  sdk.Bool(true),
					InlineConstraint: &sdk.ColumnInlineConstraint{
						Name: sdk.String("pk_fixture"),
						Type: sdk.ColumnConstraintTypePrimaryKey,
					},
				},
				{
					Name:     "EMAIL",
					DataType: testdatatypes.DataTypeVarchar_256,
					InlineConstraint: &sdk.ColumnInlineConstraint{
						Name: sdk.String("uq_email"),
						Type: sdk.ColumnConstraintTypeUnique,
					},
				},
				{
					Name:     "STATUS",
					DataType: testdatatypes.DataTypeVarchar_50,
				},
				{
					Name:     "REGION",
					DataType: testdatatypes.DataTypeVarchar_50,
				},
				{
					Name:     "SCORE",
					DataType: testdatatypes.DataTypeNumber_38_0,
				},
			},
			OutOfLineIndex: []sdk.HybridTableOutOfLineIndexRequest{
				*sdk.NewHybridTableOutOfLineIndexRequest("IDX_STATUS", []sdk.Column{{Value: "STATUS"}}),
				*sdk.NewHybridTableOutOfLineIndexRequest("IDX_REGION_INC", []sdk.Column{{Value: "REGION"}}).
					WithIncludeColumns([]sdk.Column{{Value: "SCORE"}}),
			},
		},
	)
	t.Cleanup(cleanup)

	indexes, err := client.HybridTables.ShowIndexes(ctx,
		sdk.NewShowIndexesHybridTableRequest().WithIn(sdk.TableIn{Table: id}))
	require.NoError(t, err)

	t.Run("user secondary indexes report is_unique false", func(t *testing.T) {
		secondary := collections.Filter(indexes, func(i sdk.HybridTableIndex) bool {
			return i.IsUnique != nil && !*i.IsUnique
		})
		require.Len(t, secondary, 2, "expected exactly two user secondary indexes (is_unique=N)")

		status, err := collections.FindFirst(secondary, func(i sdk.HybridTableIndex) bool { return i.Name == "IDX_STATUS" })
		require.NoError(t, err, "expected secondary index IDX_STATUS")
		require.NotNil(t, status.Columns)
		require.Equal(t, "[STATUS]", *status.Columns)
		// Snowflake returns the literal "[]" (not NULL/empty) when an index has no INCLUDE columns.
		require.Equal(t, "[]", status.IncludedColumns)

		regionInc, err := collections.FindFirst(secondary, func(i sdk.HybridTableIndex) bool { return i.Name == "IDX_REGION_INC" })
		require.NoError(t, err, "expected secondary index IDX_REGION_INC")
		require.NotNil(t, regionInc.Columns)
		require.Equal(t, "[REGION]", *regionInc.Columns)
		require.Equal(t, "[SCORE]", regionInc.IncludedColumns)
	})

	t.Run("PK- and UNIQUE-backed indexes report is_unique true", func(t *testing.T) {
		unique := collections.Filter(indexes, func(i sdk.HybridTableIndex) bool {
			return i.IsUnique != nil && *i.IsUnique
		})
		// At least the PK-backed and the UNIQUE-backed indexes. Assert the discriminator
		// excludes them from the secondary-index set rather than an exact count, because
		// constraint-backed index naming is not part of this feature's contract.
		require.GreaterOrEqual(t, len(unique), 2, "expected PK- and UNIQUE-backed indexes to report is_unique=Y")
		for _, i := range unique {
			require.NotEqual(t, "IDX_STATUS", i.Name)
			require.NotEqual(t, "IDX_REGION_INC", i.Name)
		}
	})
}
