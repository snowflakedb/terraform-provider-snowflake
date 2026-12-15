package resources

import (
	"context"
	"fmt"
	"strings"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/helpers"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/collections"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/provider"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/provider/previewfeatures"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/provider/resources"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/schemas/parameterschemas"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/customdiff"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
)

var icebergTableFromFilesSchema = collections.MergeMaps(
	icebergTableCommonSchema(),
	map[string]*schema.Schema{
		"metadata_file_path": {
			Type:         schema.TypeString,
			Required:     true,
			ForceNew:     true,
			ValidateFunc: validation.StringIsNotEmpty,
			// A leading slash is not significant, so it should not cause a recreation.
			DiffSuppressFunc: func(_, oldValue, newValue string, _ *schema.ResourceData) bool {
				return strings.TrimPrefix(oldValue, "/") == strings.TrimPrefix(newValue, "/")
			},
			Description: "Specifies the relative path of the Iceberg metadata file in the external volume. Cannot be changed after creation, so changing it (also outside Terraform, for example by refreshing the table with another metadata file) recreates the table. The value is read from `SYSTEM$GET_ICEBERG_TABLE_INFORMATION` by removing the storage location of the external volume from the metadata location, so reading it requires the role to be able to describe the external volume (`DESCRIBE EXTERNAL VOLUME`). When that is not possible, the value is not read back and external changes are not detected.",
		},
		ParametersAttributeName: {
			Type:        schema.TypeList,
			Computed:    true,
			Description: "Outputs the result of `SHOW PARAMETERS IN ICEBERG TABLE` for the given Iceberg table.",
			Elem:        &schema.Resource{Schema: parameterschemas.ShowIcebergTableExternallyManagedParametersSchema},
		},
	},
	icebergTableExternalManagedParametersSchema(),
)

func IcebergTableFromFiles() *schema.Resource {
	return &schema.Resource{
		CreateContext: PreviewFeatureCreateContextWrapper(string(previewfeatures.IcebergTableFromFilesResource), TrackingCreateWrapper(resources.IcebergTableFromFiles, CreateIcebergTableFromFiles)),
		ReadContext:   PreviewFeatureReadContextWrapper(string(previewfeatures.IcebergTableFromFilesResource), TrackingReadWrapper(resources.IcebergTableFromFiles, ReadIcebergTableFromFiles)),
		UpdateContext: PreviewFeatureUpdateContextWrapper(string(previewfeatures.IcebergTableFromFilesResource), TrackingUpdateWrapper(resources.IcebergTableFromFiles, UpdateIcebergTableFromFiles)),
		DeleteContext: PreviewFeatureDeleteContextWrapper(string(previewfeatures.IcebergTableFromFilesResource), TrackingDeleteWrapper(resources.IcebergTableFromFiles, icebergTableDeleteFunc())),

		Description: "Resource used to manage an Iceberg table whose metadata is created from an existing Apache Iceberg metadata file in an external volume. For more information, check [the official documentation](https://docs.snowflake.com/en/sql-reference/sql/create-iceberg-table-iceberg-files).",

		Schema: icebergTableFromFilesSchema,
		Importer: &schema.ResourceImporter{
			StateContext: TrackingImportWrapper(resources.IcebergTableFromFiles, importIcebergTable),
		},
		Timeouts: defaultTimeouts,
		CustomizeDiff: customdiff.All(
			ComputedIfAnyAttributeChanged(icebergTableFromFilesSchema, ShowOutputAttributeName, "comment"),
			ComputedIfAnyAttributeChanged(icebergTableFromFilesSchema, ParametersAttributeName, "external_volume", "catalog", "replace_invalid_characters"),
			icebergTableExternalManagedParametersCustomDiff,
		),
	}
}

func CreateIcebergTableFromFiles(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	client := meta.(*provider.Context).Client
	databaseName := d.Get("database").(string)
	schemaName := d.Get("schema").(string)
	name := d.Get("name").(string)
	metadataFilePath := d.Get("metadata_file_path").(string)

	id := sdk.NewSchemaObjectIdentifier(databaseName, schemaName, name)
	req := sdk.NewCreateFromIcebergFilesIcebergTableRequest(id, metadataFilePath)

	if err := stringAttributeCreate(d, "comment", &req.Comment); err != nil {
		return diag.FromErr(err)
	}
	if diags := handleIcebergTableExternalManagedParametersCreate(d, &req.ExternalVolume, &req.Catalog, &req.ReplaceInvalidCharacters); diags.HasError() {
		return diags
	}

	if err := client.IcebergTables.CreateFromIcebergFiles(ctx, req); err != nil {
		return diag.FromErr(fmt.Errorf("error creating Iceberg table from files (%s), err = %w", id.FullyQualifiedName(), err))
	}

	d.SetId(helpers.EncodeResourceIdentifier(id))
	return ReadIcebergTableFromFiles(ctx, d, meta)
}

func ReadIcebergTableFromFiles(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	client := meta.(*provider.Context).Client
	// `metadata_file_path` is not exposed by SHOW or DESCRIBE (SNOW-3663247), so it is derived from SYSTEM$GET_ICEBERG_TABLE_INFORMATION.
	return readIcebergTable(ctx, d, meta, func(d *schema.ResourceData, table *sdk.IcebergTable, _ []sdk.IcebergTableDetails) error {
		id := sdk.NewSchemaObjectIdentifier(table.DatabaseName, table.SchemaName, table.Name)
		if path, ok := readIcebergTableMetadataFilePath(ctx, client, id, table); ok {
			return d.Set("metadata_file_path", path)
		}
		return nil
	})
}

func UpdateIcebergTableFromFiles(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	client := meta.(*provider.Context).Client
	id, err := sdk.ParseSchemaObjectIdentifier(d.Id())
	if err != nil {
		return diag.FromErr(err)
	}

	set := sdk.NewIcebergTableSetPropertiesRequest()
	unset := sdk.NewIcebergTableUnsetPropertiesRequest()
	if diags := handleIcebergTableCommonUpdate(d, set, unset); diags.HasError() {
		return diags
	}

	if err := applyIcebergTableAlter(ctx, client, id, set, unset); err != nil {
		return diag.FromErr(err)
	}

	return ReadIcebergTableFromFiles(ctx, d, meta)
}
