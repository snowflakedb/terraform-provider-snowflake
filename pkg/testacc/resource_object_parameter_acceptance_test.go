//go:build non_account_level_tests

package testacc

import (
	"fmt"
	"regexp"
	"testing"

	accconfig "github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/config"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/assert"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/assert/objectparametersassert"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/config/model"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/config/providermodel"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/helpers"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/provider/previewfeatures"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/resources"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/hashicorp/terraform-plugin-testing/tfversion"
)

func TestAcc_ObjectParameter(t *testing.T) {
	database, databaseCleanup := testClient().Database.CreateDatabaseWithParametersSet(t)
	t.Cleanup(databaseCleanup)

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.RequireAbove(tfversion.Version1_5_0),
		},
		CheckDestroy: nil,
		Steps: []resource.TestStep{
			{
				Config: objectParameterConfigBasic(database.ID(), sdk.DatabaseParameterUserTaskTimeoutMs, "1000"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("snowflake_object_parameter.p", "key", string(sdk.DatabaseParameterUserTaskTimeoutMs)),
					resource.TestCheckResourceAttr("snowflake_object_parameter.p", "value", "1000"),
					resource.TestCheckResourceAttr("snowflake_object_parameter.p", "on_account", "false"),
				),
			},
		},
	})
}

func objectParameterConfigBasic(databaseId sdk.AccountObjectIdentifier, key sdk.DatabaseParameter, value string) string {
	return fmt.Sprintf(`
resource "snowflake_object_parameter" "p" {
	key = "%[2]s"
	value = "%[3]s"
	object_type = "DATABASE"
	object_identifier {
		name = "%[1]s"
	}
}
`, databaseId.Name(), key, value)
}

func TestAcc_ObjectParameterAccount(t *testing.T) {
	// TODO [SNOW-1348325]: Unskip during resource stabilization.
	t.Skip("Skipping temporarily as it messes with the account level setting. The current cleanup is incorrect, so we shouldn't run it even on the account level tests.")

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.RequireAbove(tfversion.Version1_5_0),
		},
		CheckDestroy: nil,
		Steps: []resource.TestStep{
			{
				Config: objectParameterConfigOnAccount(sdk.AccountParameterDataRetentionTimeInDays, "5"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("snowflake_object_parameter.p", "key", string(sdk.AccountParameterDataRetentionTimeInDays)),
					resource.TestCheckResourceAttr("snowflake_object_parameter.p", "value", "5"),
					resource.TestCheckResourceAttr("snowflake_object_parameter.p", "on_account", "true"),
				),
			},
		},
	})
}

func objectParameterConfigOnAccount(key sdk.AccountParameter, value string) string {
	return fmt.Sprintf(`
resource "snowflake_object_parameter" "p" {
	key = "%[1]s"
	value = "%[2]s"
	on_account = true
}
`, key, value)
}

func TestAcc_UserParameter(t *testing.T) {
	user, userCleanup := testClient().User.CreateUser(t)
	t.Cleanup(userCleanup)

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.RequireAbove(tfversion.Version1_5_0),
		},
		CheckDestroy: nil,
		Steps: []resource.TestStep{
			{
				Config: userParameterConfigBasic(user.ID(), sdk.UserParameterEnableUnredactedQuerySyntaxError, "true"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("snowflake_object_parameter.p", "key", string(sdk.UserParameterEnableUnredactedQuerySyntaxError)),
					resource.TestCheckResourceAttr("snowflake_object_parameter.p", "value", "true"),
					resource.TestCheckResourceAttr("snowflake_object_parameter.p", "on_account", "false"),
				),
			},
		},
	})
}

func userParameterConfigBasic(userId sdk.AccountObjectIdentifier, key sdk.UserParameter, value string) string {
	return fmt.Sprintf(`
resource "snowflake_object_parameter" "p" {
	key = "%[2]s"
	value = "%[3]s"
	object_type = "USER"
	object_identifier {
		name = "%[1]s"
	}
}
`, userId.Name(), key, value)
}

func TestAcc_ObjectParameter_ReplicableWithFailoverGroups(t *testing.T) {
	schema, schemaCleanup := testClient().Schema.CreateSchema(t)
	t.Cleanup(schemaCleanup)

	providerModel := providermodel.SnowflakeProvider().
		WithPreviewFeaturesEnabled(string(previewfeatures.ObjectParameterResource))

	resource.Test(t, resource.TestCase{
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.RequireAbove(tfversion.Version1_5_0),
		},
		CheckDestroy: checkSchemaObjectParameterValue(t, schema.ID(), "YES"),
		Steps: []resource.TestStep{
			{
				ExternalProviders: ExternalProviderWithExactVersion("2.7.0"),
				Config:            accconfig.FromModels(t, providerModel) + schemaReplicableWithFailoverGroupsConfig(schema.ID(), "NO"),
				Check: assertThat(
					t,
					assert.Check(resource.TestCheckResourceAttr("snowflake_object_parameter.p", "key", string(resources.ReplicableWithFailoverGroups))),
					assert.Check(resource.TestCheckResourceAttr("snowflake_object_parameter.p", "value", "NO")),
					objectparametersassert.SchemaParameters(t, schema.ID()).HasStringParameterValue(resources.ReplicableWithFailoverGroups, "NO"),
				),
			},
			{
				ExternalProviders: ExternalProviderWithExactVersion("2.7.0"),
				Config:            accconfig.FromModels(t, providerModel) + schemaReplicableWithFailoverGroupsConfig(schema.ID(), "NO"),
				Destroy:           true,
				ExpectError:       regexp.MustCompile(`invalid value \[UNSET] for parameter 'REPLICABLE_WITH_FAILOVER_GROUPS'`),
			},
			{
				ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
				Config:                   schemaReplicableWithFailoverGroupsConfig(schema.ID(), "NO"),
				// destroy done at the end of the test and CheckDestroy verifies the value of the parameter
			},
		},
	})
}

func schemaReplicableWithFailoverGroupsConfig(schemaId sdk.DatabaseObjectIdentifier, value string) string {
	return fmt.Sprintf(`
resource "snowflake_object_parameter" "p" {
	key = "REPLICABLE_WITH_FAILOVER_GROUPS"
	value = "%[3]s"
	object_type = "SCHEMA"
	object_identifier {
		database = "%[1]s"
		name = "%[2]s"
	}
}
`, schemaId.DatabaseName(), schemaId.Name(), value)
}

func TestAcc_ObjectParameter_EmptyDefaultUnsetOnDestroy(t *testing.T) {
	task, taskCleanup := testClient().Task.Create(t)
	t.Cleanup(taskCleanup)

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.RequireAbove(tfversion.Version1_5_0),
		},
		// QUERY_TAG defaults to an empty string, so destroy has to UNSET it instead of SET to the default.
		CheckDestroy: checkTaskObjectParameterUnset(t, task.ID(), sdk.TaskParameterQueryTag),
		Steps: []resource.TestStep{
			{
				Config: taskQueryTagConfig(task.ID(), "SOME_TAG"),
				Check: assertThat(
					t,
					assert.Check(resource.TestCheckResourceAttr("snowflake_object_parameter.p", "key", string(sdk.TaskParameterQueryTag))),
					assert.Check(resource.TestCheckResourceAttr("snowflake_object_parameter.p", "value", "SOME_TAG")),
					objectparametersassert.TaskParameters(t, task.ID()).
						HasQueryTag("SOME_TAG").
						HasQueryTagLevel(sdk.ParameterTypeTask),
				),
			},
		},
	})
}

func taskQueryTagConfig(taskId sdk.SchemaObjectIdentifier, value string) string {
	return fmt.Sprintf(`
resource "snowflake_object_parameter" "p" {
	key = "QUERY_TAG"
	value = "%[4]s"
	object_type = "TASK"
	object_identifier {
		database = "%[1]s"
		schema = "%[2]s"
		name = "%[3]s"
	}
}
`, taskId.DatabaseName(), taskId.SchemaName(), taskId.Name(), value)
}

func checkTaskObjectParameterUnset(t *testing.T, taskId sdk.SchemaObjectIdentifier, parameter sdk.TaskParameter) func(state *terraform.State) error {
	t.Helper()

	return func(s *terraform.State) error {
		parameters := testClient().Parameter.ShowTaskParameters(t, taskId)
		param := helpers.FindParameter(t, parameters, parameter)
		if param == nil {
			return fmt.Errorf("no %s parameter found", parameter)
		}
		if param.Level == sdk.ParameterTypeTask {
			return fmt.Errorf("expected %s to be unset on task, got value %q on level %s", parameter, param.Value, param.Level)
		}
		if param.Value != param.Default {
			return fmt.Errorf("expected %s to have default value %q, got %q", parameter, param.Default, param.Value)
		}
		return nil
	}
}

// TODO [SNOW-1501905]: add more generic checks to check destroy (more easy Snowflake state checks)
func checkSchemaObjectParameterValue(t *testing.T, schemaId sdk.DatabaseObjectIdentifier, value string) func(state *terraform.State) error {
	t.Helper()

	return func(s *terraform.State) error {
		parameters := testClient().Parameter.ShowSchemaParameters(t, schemaId)
		param := helpers.FindParameter(t, parameters, resources.ReplicableWithFailoverGroups)
		if param == nil {
			return fmt.Errorf("no %s parameter found", resources.ReplicableWithFailoverGroups)
		}
		if param.Value != value {
			return fmt.Errorf("expected %s to be %s, got %s", resources.ReplicableWithFailoverGroups, value, param.Value)
		}
		return nil
	}
}

// The key and the object type are sent to Snowflake as unquoted keywords, so only the allowed characters are accepted.
// The validation fails at the plan time, so no object is needed in Snowflake.
func TestAcc_ObjectParameter_AllowlistValidation(t *testing.T) {
	objectIdentifier := sdk.NewAccountObjectIdentifier("some_object")
	injectedKey := model.ObjectParameter("p", "SOME_PARAMETER = 1; DROP DATABASE x; --", "1").WithObject(sdk.ObjectTypeDatabase, objectIdentifier)
	injectedObjectType := model.ObjectParameter("p", "SOME_PARAMETER", "1").WithObject(sdk.ObjectType("DATABASE; DROP DATABASE x; --"), objectIdentifier)

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.RequireAbove(tfversion.Version1_5_0),
		},
		Steps: []resource.TestStep{
			{
				Config:      accconfig.FromModels(t, injectedKey),
				PlanOnly:    true,
				ExpectError: regexp.MustCompile(`invalid parameter name`),
			},
			{
				Config:      accconfig.FromModels(t, injectedObjectType),
				PlanOnly:    true,
				ExpectError: regexp.MustCompile(`invalid object type`),
			},
		},
	})
}
