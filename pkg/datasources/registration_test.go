package datasources

import (
	"testing"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/registration"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/stretchr/testify/require"
)

func Test_registerDataSource(t *testing.T) {
	const name = "snowflake_registration_test_data_source"
	t.Cleanup(func() { dataSourceRegistry.Forget(name) })

	registerDataSource(registration.Production, name, func() *schema.Resource {
		return &schema.Resource{Description: name}
	})

	require.Equal(t, name, RegisteredProductionDataSources()[name].Description)
	require.NotContains(t, RegisteredAcceptanceDataSources(), name)
}
