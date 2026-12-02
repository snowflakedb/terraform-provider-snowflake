package invokeactionassert

import (
	"errors"
	"fmt"
	"reflect"
	"strings"
	"testing"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/assert"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/helpers"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

// tableConstraintsCheck compares the primary, unique, and foreign keys of a table in Snowflake.
type tableConstraintsCheck struct {
	tableId  sdk.SchemaObjectIdentifier
	expected []sdk.TableConstraint
}

// TableHasConstraints checks the primary, unique, and foreign keys of a table. An expected constraint with no name
// matches a name Snowflake generated.
func TableHasConstraints(t *testing.T, tableId sdk.SchemaObjectIdentifier, expected []sdk.TableConstraint) assert.TestCheckFuncProvider {
	t.Helper()
	return &tableConstraintsCheck{tableId: tableId, expected: expected}
}

// ToTerraformTestCheckFunc reads the constraints of the table and compares them with the expected ones.
func (c *tableConstraintsCheck) ToTerraformTestCheckFunc(t *testing.T, testClient *helpers.TestClient) resource.TestCheckFunc {
	t.Helper()
	return func(_ *terraform.State) error {
		if testClient == nil {
			return errors.New("testClient must not be nil")
		}
		actual := testClient.Table.GetConstraints(t, c.tableId)
		for i := range actual {
			if i < len(c.expected) && c.expected[i].Name == "" && strings.HasPrefix(actual[i].Name, "SYS_CONSTRAINT_") {
				actual[i].Name = ""
			}
		}
		if len(c.expected) == 0 && len(actual) == 0 {
			return nil
		}
		if !reflect.DeepEqual(c.expected, actual) {
			return fmt.Errorf("expected constraints %+v, got %+v", c.expected, actual)
		}
		return nil
	}
}
