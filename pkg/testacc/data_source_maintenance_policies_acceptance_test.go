//go:build non_account_level_tests

package testacc

import (
	"regexp"
	"strings"
	"testing"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/assert"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/assert/resourceshowoutputassert"
	accconfig "github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/config"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/config/datasourcemodel"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/config/model"
	acchelpers "github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/helpers"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/helpers/random"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/snowflakeroles"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/tfversion"
)

func TestAcc_MaintenancePolicies_BasicUseCase(t *testing.T) {
	id := testClient().Ids.RandomSchemaObjectIdentifier()
	schedule := acchelpers.MaintenancePolicySchedule
	comment := random.Comment()

	policyModel := model.MaintenancePolicyFromId("test", id, schedule).
		WithComment(comment)

	maintenancePoliciesModel := datasourcemodel.MaintenancePolicies("test").
		WithLike(id.Name()).
		WithInDatabase(id.DatabaseId()).
		WithDependsOn(policyModel.ResourceReference())

	maintenancePoliciesModelWithoutDescribe := datasourcemodel.MaintenancePolicies("test").
		WithWithDescribe(false).
		WithLike(id.Name()).
		WithInDatabase(id.DatabaseId()).
		WithDependsOn(policyModel.ResourceReference())

	showOutputAssertions := resourceshowoutputassert.MaintenancePoliciesDatasourceShowOutput(t, maintenancePoliciesModel.DatasourceReference()).
		HasCreatedOnNotEmpty().
		HasName(id.Name()).
		HasDatabaseName(id.DatabaseName()).
		HasSchemaName(id.SchemaName()).
		HasKind("MAINTENANCE_POLICY").
		HasOwner(snowflakeroles.Accountadmin.Name()).
		HasComment(comment).
		HasOwnerRoleType("ROLE").
		HasOptions("")

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.RequireAbove(tfversion.Version1_5_0),
		},
		Steps: []resource.TestStep{
			// Read the policy with SHOW and DESCRIBE output.
			{
				Config: accconfig.FromModels(t, policyModel, maintenancePoliciesModel),
				Check: assertThat(
					t,
					assert.Check(resource.TestCheckResourceAttr(maintenancePoliciesModel.DatasourceReference(), "maintenance_policies.#", "1")),
					showOutputAssertions,
					resourceshowoutputassert.MaintenancePoliciesDatasourceDescribeOutput(t, maintenancePoliciesModel.DatasourceReference()).
						HasCreatedOnNotEmpty().
						HasName(id.Name()).
						HasOwner(snowflakeroles.Accountadmin.Name()).
						HasOwnerRoleType("ROLE").
						HasComment(comment).
						HasSchedule(schedule),
				),
			},
			// Read the policy with SHOW output only.
			{
				Config: accconfig.FromModels(t, policyModel, maintenancePoliciesModelWithoutDescribe),
				Check: assertThat(
					t,
					assert.Check(resource.TestCheckResourceAttr(maintenancePoliciesModelWithoutDescribe.DatasourceReference(), "maintenance_policies.#", "1")),
					showOutputAssertions,
					assert.Check(resource.TestCheckResourceAttr(maintenancePoliciesModelWithoutDescribe.DatasourceReference(), "maintenance_policies.0.describe_output.#", "0")),
				),
			},
		},
	})
}

func TestAcc_MaintenancePolicies_Filtering(t *testing.T) {
	secondSchema, secondSchemaCleanup := testClient().Schema.CreateSchemaInDatabase(t, sdk.NewAccountObjectIdentifier(TestDatabaseName))
	t.Cleanup(secondSchemaCleanup)

	schedule := acchelpers.MaintenancePolicySchedule
	prefix := random.AlphaN(4)
	id1 := testClient().Ids.RandomSchemaObjectIdentifierWithPrefix(prefix)
	id2 := testClient().Ids.RandomSchemaObjectIdentifierWithPrefix(prefix)
	id3 := testClient().Ids.RandomSchemaObjectIdentifierInSchemaWithPrefix(prefix, secondSchema.ID())

	firstName, secondName := id1.Name(), id2.Name()
	if firstName > secondName {
		firstName, secondName = secondName, firstName
	}

	model1 := model.MaintenancePolicyFromId("test1", id1, schedule)
	model2 := model.MaintenancePolicyFromId("test2", id2, schedule)
	model3 := model.MaintenancePolicyFromId("test3", id3, schedule)
	dependsOn := []string{model1.ResourceReference(), model2.ResourceReference(), model3.ResourceReference()}

	likeFirst := datasourcemodel.MaintenancePolicies("test").
		WithLike(id1.Name()).
		WithInDatabase(id1.DatabaseId()).
		WithDependsOn(dependsOn...)
	likePrefix := datasourcemodel.MaintenancePolicies("test").
		WithLike(prefix + "%").
		WithInDatabase(id1.DatabaseId()).
		WithDependsOn(dependsOn...)
	likePrefixWithoutDescribe := datasourcemodel.MaintenancePolicies("test").
		WithLike(prefix + "%").
		WithInDatabase(id1.DatabaseId()).
		WithWithDescribe(false).
		WithDependsOn(dependsOn...)
	otherCasePrefix := strings.ToUpper(prefix)
	if otherCasePrefix == prefix {
		otherCasePrefix = strings.ToLower(prefix)
	}
	likeOtherCase := datasourcemodel.MaintenancePolicies("test").
		WithLike(otherCasePrefix + "%").
		WithInDatabase(id1.DatabaseId()).
		WithDependsOn(dependsOn...)
	inAccount := datasourcemodel.MaintenancePolicies("test").
		WithLike(prefix + "%").
		WithInAccount().
		WithDependsOn(dependsOn...)
	inSchema := datasourcemodel.MaintenancePolicies("test").
		WithInSchema(id1.SchemaId()).
		WithStartsWith(prefix).
		WithDependsOn(dependsOn...)
	startsWithInDatabase := datasourcemodel.MaintenancePolicies("test").
		WithStartsWith(prefix).
		WithInDatabase(id1.DatabaseId()).
		WithDependsOn(dependsOn...)
	withLimit := datasourcemodel.MaintenancePolicies("test").
		WithStartsWith(prefix).
		WithInDatabase(id1.DatabaseId()).
		WithLimit(1).
		WithDependsOn(dependsOn...)
	withLimitFrom := datasourcemodel.MaintenancePolicies("test").
		WithStartsWith(prefix).
		WithInSchema(id1.SchemaId()).
		WithRowsAndFrom(1, secondName).
		WithDependsOn(dependsOn...)

	ref := likePrefix.DatasourceReference()
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.RequireAbove(tfversion.Version1_5_0),
		},
		Steps: []resource.TestStep{
			// Filter by the exact name of one policy.
			{
				Config: accconfig.FromModels(t, model1, model2, model3, likeFirst),
				Check:  resource.ComposeTestCheckFunc(resource.TestCheckResourceAttr(ref, "maintenance_policies.#", "1")),
			},
			// Filter by a prefix, so every returned policy has its own SHOW and DESCRIBE output.
			{
				Config: accconfig.FromModels(t, model1, model2, model3, likePrefix),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(ref, "id", "maintenance_policies_read"),
					resource.TestCheckResourceAttr(ref, "maintenance_policies.#", "3"),
					resource.TestCheckResourceAttr(ref, "maintenance_policies.0.describe_output.#", "1"),
					resource.TestCheckResourceAttrPair(ref, "maintenance_policies.0.show_output.0.name", ref, "maintenance_policies.0.describe_output.0.name"),
					resource.TestCheckResourceAttr(ref, "maintenance_policies.1.describe_output.#", "1"),
					resource.TestCheckResourceAttrPair(ref, "maintenance_policies.1.show_output.0.name", ref, "maintenance_policies.1.describe_output.0.name"),
					resource.TestCheckResourceAttr(ref, "maintenance_policies.2.describe_output.#", "1"),
					resource.TestCheckResourceAttrPair(ref, "maintenance_policies.2.show_output.0.name", ref, "maintenance_policies.2.describe_output.0.name"),
				),
			},
			// Filter by a prefix without DESCRIBE.
			{
				Config: accconfig.FromModels(t, model1, model2, model3, likePrefixWithoutDescribe),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(ref, "maintenance_policies.#", "3"),
					resource.TestCheckResourceAttr(ref, "maintenance_policies.0.describe_output.#", "0"),
					resource.TestCheckResourceAttr(ref, "maintenance_policies.1.describe_output.#", "0"),
					resource.TestCheckResourceAttr(ref, "maintenance_policies.2.describe_output.#", "0"),
				),
			},
			// Filter by the prefix in another case, because LIKE is case-insensitive.
			{
				Config: accconfig.FromModels(t, model1, model2, model3, likeOtherCase),
				Check:  resource.ComposeTestCheckFunc(resource.TestCheckResourceAttr(ref, "maintenance_policies.#", "3")),
			},
			// Filter by a prefix in the whole account.
			{
				Config: accconfig.FromModels(t, model1, model2, model3, inAccount),
				Check:  resource.ComposeTestCheckFunc(resource.TestCheckResourceAttr(ref, "maintenance_policies.#", "3")),
			},
			// Filter by one schema.
			{
				Config: accconfig.FromModels(t, model1, model2, model3, inSchema),
				Check:  resource.ComposeTestCheckFunc(resource.TestCheckResourceAttr(ref, "maintenance_policies.#", "2")),
			},
			// Filter by STARTS WITH in the database.
			{
				Config: accconfig.FromModels(t, model1, model2, model3, startsWithInDatabase),
				Check:  resource.ComposeTestCheckFunc(resource.TestCheckResourceAttr(ref, "maintenance_policies.#", "3")),
			},
			// Limit the result to one row.
			{
				Config: accconfig.FromModels(t, model1, model2, model3, withLimit),
				Check:  resource.ComposeTestCheckFunc(resource.TestCheckResourceAttr(ref, "maintenance_policies.#", "1")),
			},
			// Snowflake ignores FROM in SHOW MAINTENANCE POLICIES, so the result starts at the first name; this step fails once Snowflake applies FROM.
			{
				Config: accconfig.FromModels(t, model1, model2, model3, withLimitFrom),
				Check: assertThat(
					t,
					assert.Check(resource.TestCheckResourceAttr(ref, "maintenance_policies.#", "1")),
					resourceshowoutputassert.MaintenancePoliciesDatasourceShowOutput(t, ref).
						HasName(firstName),
				),
			},
		},
	})
}

func TestAcc_MaintenancePolicies_emptyIn(t *testing.T) {
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.RequireAbove(tfversion.Version1_5_0),
		},
		CheckDestroy: nil,
		Steps: []resource.TestStep{
			// Reject an empty in block.
			{
				Config:      accconfig.FromModels(t, datasourcemodel.MaintenancePolicies("test").WithEmptyIn()),
				ExpectError: regexp.MustCompile("Invalid combination of arguments"),
			},
		},
	})
}

func TestAcc_MaintenancePolicies_EmptyResult(t *testing.T) {
	id := testClient().Ids.RandomSchemaObjectIdentifier()
	maintenancePoliciesModel := datasourcemodel.MaintenancePolicies("test").
		WithLike(id.Name()).
		WithInDatabase(id.DatabaseId())

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.RequireAbove(tfversion.Version1_5_0),
		},
		Steps: []resource.TestStep{
			// Return no policies for a name that does not exist.
			{
				Config: accconfig.FromModels(t, maintenancePoliciesModel),
				Check:  resource.ComposeTestCheckFunc(resource.TestCheckResourceAttr(maintenancePoliciesModel.DatasourceReference(), "maintenance_policies.#", "0")),
			},
		},
	})
}
