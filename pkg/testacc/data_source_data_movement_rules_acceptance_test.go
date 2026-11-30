//go:build non_account_level_tests

package testacc

import (
	"fmt"
	"regexp"
	"strings"
	"testing"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/assert"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/assert/resourceshowoutputassert"
	accconfig "github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/config"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/config/datasourcemodel"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/config/model"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/helpers/random"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/snowflakeroles"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/tfversion"
)

const dataMovementRuleMaxRows = "(100)"

func TestAcc_DataMovementRules_BasicUseCase(t *testing.T) {
	id := testClient().Ids.RandomSchemaObjectIdentifier()
	comment := random.Comment()

	ruleModel := model.DataMovementRule("test", id.DatabaseName(), id.SchemaName(), id.Name(), dataMovementRuleMaxRows, string(sdk.DataMovementRuleTypeCopyIntoExternalStage)).
		WithComment(comment)

	dataMovementRulesModel := datasourcemodel.DataMovementRules("test").
		WithLike(id.Name()).
		WithInDatabase(id.DatabaseId()).
		WithDependsOn(ruleModel.ResourceReference())

	dataMovementRulesModelWithoutDescribe := datasourcemodel.DataMovementRules("test").
		WithWithDescribe(false).
		WithLike(id.Name()).
		WithInDatabase(id.DatabaseId()).
		WithDependsOn(ruleModel.ResourceReference())

	showOutputAssertions := func(ref string) *resourceshowoutputassert.DataMovementRuleShowOutputAssert {
		return resourceshowoutputassert.DataMovementRulesDatasourceShowOutput(t, ref).
			HasCreatedOnNotEmpty().
			HasName(id.Name()).
			HasDatabaseName(id.DatabaseName()).
			HasSchemaName(id.SchemaName()).
			HasType(sdk.DataMovementRuleTypeCopyIntoExternalStage).
			HasOwner(snowflakeroles.Accountadmin.Name()).
			HasComment(comment).
			HasOwnerRoleType("ROLE")
	}

	withoutDescribe := dataMovementRulesResult(dataMovementRulesModelWithoutDescribe.DatasourceReference(), 1)
	withoutDescribe.CollectionLength("data_movement_rules.0.describe_output", 0)

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.RequireAbove(tfversion.Version1_5_0),
		},
		Steps: []resource.TestStep{
			// Read a matching rule with show and describe output.
			{
				Config: accconfig.FromModels(t, ruleModel, dataMovementRulesModel),
				Check: assertThat(
					t,
					dataMovementRulesResult(dataMovementRulesModel.DatasourceReference(), 1),
					showOutputAssertions(dataMovementRulesModel.DatasourceReference()),
					resourceshowoutputassert.DataMovementRulesDatasourceDescribeOutput(t, dataMovementRulesModel.DatasourceReference()).
						HasCreatedOnNotEmpty().
						HasName(id.Name()).
						HasType(sdk.DataMovementRuleTypeCopyIntoExternalStage).
						HasMaxRowsSignature("()").
						HasMaxRowsBody(dataMovementRuleMaxRows),
				),
			},
			// Read the same rule with describe output disabled.
			{
				Config: accconfig.FromModels(t, ruleModel, dataMovementRulesModelWithoutDescribe),
				Check: assertThat(
					t,
					withoutDescribe,
					showOutputAssertions(dataMovementRulesModelWithoutDescribe.DatasourceReference()),
				),
			},
		},
	})
}

func TestAcc_DataMovementRules_Filtering(t *testing.T) {
	secondSchema, secondSchemaCleanup := testClient().Schema.CreateSchemaInDatabase(t, sdk.NewAccountObjectIdentifier(TestDatabaseName))
	t.Cleanup(secondSchemaCleanup)

	prefix := random.AlphaN(4)
	id1 := testClient().Ids.RandomSchemaObjectIdentifierWithPrefix(prefix)
	id2 := testClient().Ids.RandomSchemaObjectIdentifierWithPrefix(prefix)
	id3 := testClient().Ids.RandomSchemaObjectIdentifierInSchemaWithPrefix(prefix, secondSchema.ID())

	firstName, secondName := id1.Name(), id2.Name()
	if firstName > secondName {
		firstName, secondName = secondName, firstName
	}

	movementType := string(sdk.DataMovementRuleTypeCopyIntoExternalStage)
	model1 := model.DataMovementRule("test1", id1.DatabaseName(), id1.SchemaName(), id1.Name(), dataMovementRuleMaxRows, movementType)
	model2 := model.DataMovementRule("test2", id2.DatabaseName(), id2.SchemaName(), id2.Name(), dataMovementRuleMaxRows, movementType)
	model3 := model.DataMovementRule("test3", id3.DatabaseName(), id3.SchemaName(), id3.Name(), dataMovementRuleMaxRows, movementType)
	dependsOn := []string{model1.ResourceReference(), model2.ResourceReference(), model3.ResourceReference()}

	likeFirst := datasourcemodel.DataMovementRules("test").
		WithLike(id1.Name()).
		WithInDatabase(id1.DatabaseId()).
		WithDependsOn(dependsOn...)
	likePrefix := datasourcemodel.DataMovementRules("test").
		WithLike(prefix + "%").
		WithInDatabase(id1.DatabaseId()).
		WithDependsOn(dependsOn...)
	inSchema := datasourcemodel.DataMovementRules("test").
		WithLike(prefix + "%").
		WithInSchema(id1.SchemaId()).
		WithDependsOn(dependsOn...)
	withLimit := datasourcemodel.DataMovementRules("test").
		WithLike(prefix + "%").
		WithInDatabase(id1.DatabaseId()).
		WithLimit(1).
		WithDependsOn(dependsOn...)
	otherCasePrefix := strings.ToUpper(prefix)
	if otherCasePrefix == prefix {
		otherCasePrefix = strings.ToLower(prefix)
	}
	likeOtherCase := datasourcemodel.DataMovementRules("test").
		WithLike(otherCasePrefix + "%").
		WithInDatabase(id1.DatabaseId()).
		WithDependsOn(dependsOn...)
	inAccount := datasourcemodel.DataMovementRules("test").
		WithLike(prefix + "%").
		WithInAccount().
		WithDependsOn(dependsOn...)
	withLimitFrom := datasourcemodel.DataMovementRules("test").
		WithLike(prefix+"%").
		WithInSchema(id1.SchemaId()).
		WithRowsAndFrom(1, secondName).
		WithDependsOn(dependsOn...)
	likePrefixWithoutDescribe := datasourcemodel.DataMovementRules("test").
		WithLike(prefix + "%").
		WithInDatabase(id1.DatabaseId()).
		WithWithDescribe(false).
		WithDependsOn(dependsOn...)

	prefixResult := dataMovementRulesResult(likePrefix.DatasourceReference(), 3)
	prefixResult.ValueSet("id", "data_movement_rules_read")
	prefixResultAssertions := []assert.TestCheckFuncProvider{prefixResult}
	withoutDescribe := dataMovementRulesResult(likePrefixWithoutDescribe.DatasourceReference(), 3)
	withoutDescribeAssertions := []assert.TestCheckFuncProvider{withoutDescribe}
	for i := range 3 {
		prefixResultAssertions = append(prefixResultAssertions,
			resourceshowoutputassert.DataMovementRulesDatasourceDescribeOutputOnIdx(t, likePrefix.DatasourceReference(), i).
				HasMaxRowsBody(dataMovementRuleMaxRows),
			assert.Check(resource.TestCheckResourceAttrPair(
				likePrefix.DatasourceReference(), fmt.Sprintf("data_movement_rules.%d.show_output.0.name", i),
				likePrefix.DatasourceReference(), fmt.Sprintf("data_movement_rules.%d.describe_output.0.name", i),
			)),
		)
		withoutDescribe.CollectionLength(fmt.Sprintf("data_movement_rules.%d.describe_output", i), 0)
		withoutDescribeAssertions = append(withoutDescribeAssertions,
			resourceshowoutputassert.DataMovementRulesDatasourceShowOutputOnIdx(t, likePrefixWithoutDescribe.DatasourceReference(), i).
				HasType(sdk.DataMovementRuleTypeCopyIntoExternalStage),
		)
	}

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.RequireAbove(tfversion.Version1_5_0),
		},
		Steps: []resource.TestStep{
			// Match exactly one rule by name.
			{
				Config: accconfig.FromModels(t, model1, model2, model3, likeFirst),
				Check: assertThat(t,
					dataMovementRulesResult(likeFirst.DatasourceReference(), 1),
					resourceshowoutputassert.DataMovementRulesDatasourceShowOutput(t, likeFirst.DatasourceReference()).
						HasName(id1.Name()),
				),
			},
			// Match all three rules by prefix and verify each describe result belongs to its rule.
			{
				Config: accconfig.FromModels(t, model1, model2, model3, likePrefix),
				Check:  assertThat(t, prefixResultAssertions...),
			},
			// Return all three matching rules with describe output disabled.
			{
				Config: accconfig.FromModels(t, model1, model2, model3, likePrefixWithoutDescribe),
				Check:  assertThat(t, withoutDescribeAssertions...),
			},
			// Verify that the prefix filter matches regardless of case.
			{
				Config: accconfig.FromModels(t, model1, model2, model3, likeOtherCase),
				Check:  assertThat(t, dataMovementRulesResult(likeOtherCase.DatasourceReference(), 3)),
			},
			// Find all three matching rules at account scope.
			{
				Config: accconfig.FromModels(t, model1, model2, model3, inAccount),
				Check:  assertThat(t, dataMovementRulesResult(inAccount.DatasourceReference(), 3)),
			},
			// Verify that the limit returns the first rule because Snowflake currently ignores FROM.
			{
				Config: accconfig.FromModels(t, model1, model2, model3, withLimitFrom),
				Check: assertThat(t,
					dataMovementRulesResult(withLimitFrom.DatasourceReference(), 1),
					resourceshowoutputassert.DataMovementRulesDatasourceShowOutput(t, withLimitFrom.DatasourceReference()).
						HasName(firstName),
				),
			},
			// Return only the two matching rules in the selected schema.
			{
				Config: accconfig.FromModels(t, model1, model2, model3, inSchema),
				Check: assertThat(t,
					dataMovementRulesResult(inSchema.DatasourceReference(), 2),
					resourceshowoutputassert.DataMovementRulesDatasourceShowOutputOnIdx(t, inSchema.DatasourceReference(), 0).
						HasSchemaName(id1.SchemaName()),
					resourceshowoutputassert.DataMovementRulesDatasourceShowOutputOnIdx(t, inSchema.DatasourceReference(), 1).
						HasSchemaName(id1.SchemaName()),
				),
			},
			// Limit the database-wide prefix search to one result.
			{
				Config: accconfig.FromModels(t, model1, model2, model3, withLimit),
				Check:  assertThat(t, dataMovementRulesResult(withLimit.DatasourceReference(), 1)),
			},
		},
	})
}

func TestAcc_DataMovementRules_emptyIn(t *testing.T) {
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.RequireAbove(tfversion.Version1_5_0),
		},
		CheckDestroy: nil,
		Steps: []resource.TestStep{
			// Reject an in block without a scope.
			{
				Config:      accconfig.FromModels(t, datasourcemodel.DataMovementRules("test").WithEmptyIn()),
				ExpectError: regexp.MustCompile("Invalid combination of arguments"),
			},
		},
	})
}

func TestAcc_DataMovementRules_EmptyResult(t *testing.T) {
	id := testClient().Ids.RandomSchemaObjectIdentifier()
	dataMovementRulesModel := datasourcemodel.DataMovementRules("test").
		WithLike(id.Name()).
		WithInDatabase(id.DatabaseId())

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.RequireAbove(tfversion.Version1_5_0),
		},
		Steps: []resource.TestStep{
			// Return an empty list when no rule matches the name filter.
			{
				Config: accconfig.FromModels(t, dataMovementRulesModel),
				Check:  assertThat(t, dataMovementRulesResult(dataMovementRulesModel.DatasourceReference(), 0)),
			},
		},
	})
}

func dataMovementRulesResult(ref string, count int) *assert.ResourceAssert {
	result := assert.NewResourceAssert(ref)
	result.CollectionLength("data_movement_rules", count)
	return result
}
