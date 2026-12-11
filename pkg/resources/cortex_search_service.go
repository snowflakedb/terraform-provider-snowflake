package resources

import (
	"context"
	"errors"
	"fmt"
	"log"
	"time"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/helpers"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/provider"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/provider/previewfeatures"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/provider/resources"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/schemas"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
)

var cortexSearchServiceSchema = map[string]*schema.Schema{
	"name": {
		Type:        schema.TypeString,
		Required:    true,
		ForceNew:    true,
		Description: "Specifies the name of the Cortex search service. The name must be unique for the schema in which the service is created.",
	},
	"database": {
		Type:        schema.TypeString,
		Required:    true,
		Description: "The database in which to create the Cortex search service.",
		ForceNew:    true,
	},
	"schema": {
		Type:        schema.TypeString,
		Required:    true,
		Description: "The schema in which to create the Cortex search service.",
		ForceNew:    true,
	},
	"on": {
		Type:        schema.TypeString,
		Required:    true,
		Description: "Specifies the column to use as the search column for the Cortex search service; must be a text value.",
		ForceNew:    true,
	},
	"primary_key": {
		Type:        schema.TypeSet,
		Optional:    true,
		Elem:        &schema.Schema{Type: schema.TypeString},
		Description: "Specifies the column(s) in the base table that uniquely identify each row, used to enable optimized (incremental) refreshes when the underlying data changes. All primary key columns must use the TEXT data type.",
	},
	"attributes": {
		Type:        schema.TypeSet,
		Optional:    true,
		Elem:        &schema.Schema{Type: schema.TypeString},
		Description: "Specifies the list of columns in the base table to enable filtering on when issuing queries to the service.",
	},
	"warehouse": {
		Type:             schema.TypeString,
		Required:         true,
		Description:      "The warehouse in which to create the Cortex search service.",
		ValidateDiagFunc: IsValidIdentifier[sdk.AccountObjectIdentifier](),
	},
	"target_lag": {
		Type:        schema.TypeString,
		Required:    true,
		Description: "Specifies the maximum target lag time for the Cortex search service.",
	},
	"embedding_model": {
		Type:             schema.TypeString,
		Optional:         true,
		ForceNew:         true,
		DiffSuppressFunc: IgnoreChangeToCurrentSnowflakeValueInDescribe("embedding_model"),
		Description:      "Specifies the embedding model to use for the Cortex search service.",
	},
	"comment": {
		Type:        schema.TypeString,
		Optional:    true,
		Description: "Specifies a comment for the Cortex search service.",
	},
	"auto_suspend": {
		Type:             schema.TypeInt,
		Optional:         true,
		ValidateDiagFunc: validation.ToDiagFunc(validation.IntAtLeast(1)),
		Description:      externalChangesNotDetectedFieldDescription("Specifies the number of seconds of inactivity after which the Cortex search service automatically suspends its serving compute, releasing the resources. Snowflake requires a minimum of 1800 (30 minutes). If unset, Snowflake defaults to no automatic suspension."),
	},
	"request_logging": {
		Type:             schema.TypeString,
		Optional:         true,
		ValidateDiagFunc: validateBooleanString,
		Description:      externalChangesNotDetectedFieldDescription(booleanStringFieldDescription("Specifies whether the Cortex search service records information about search requests, which can be queried for monitoring and analysis.")),
		Default:          BooleanDefault,
	},
	"query": {
		Type:             schema.TypeString,
		Required:         true,
		ForceNew:         true,
		Description:      "Specifies the query to use to populate the Cortex search service.",
		DiffSuppressFunc: DiffSuppressStatement,
	},
	"created_on": {
		Type:        schema.TypeString,
		Computed:    true,
		Description: "Creation date for the given Cortex search service.",
	},
	DescribeOutputAttributeName: {
		Type:        schema.TypeList,
		Computed:    true,
		Description: "Outputs the result of `DESCRIBE CORTEX SEARCH SERVICE` for the given cortex search service.",
		Elem: &schema.Resource{
			Schema: schemas.DescribeCortexSearchServiceDetailsSchema,
		},
	},
	FullyQualifiedNameAttributeName: schemas.FullyQualifiedNameSchema,
}

func CortexSearchService() *schema.Resource {
	deleteFunc := ResourceDeleteContextFunc(
		helpers.DecodeSnowflakeIDErrLegacy[sdk.SchemaObjectIdentifier],
		func(client *sdk.Client) DropSafelyFunc[sdk.SchemaObjectIdentifier] {
			return client.CortexSearchServices.DropSafely
		},
	)

	return &schema.Resource{
		CreateContext: PreviewFeatureCreateContextWrapper(string(previewfeatures.CortexSearchServiceResource), TrackingCreateWrapper(resources.CortexSearchService, CreateCortexSearchService)),
		ReadContext:   PreviewFeatureReadContextWrapper(string(previewfeatures.CortexSearchServiceResource), TrackingReadWrapper(resources.CortexSearchService, ReadCortexSearchService)),
		UpdateContext: PreviewFeatureUpdateContextWrapper(string(previewfeatures.CortexSearchServiceResource), TrackingUpdateWrapper(resources.CortexSearchService, UpdateCortexSearchService)),
		DeleteContext: PreviewFeatureDeleteContextWrapper(string(previewfeatures.CortexSearchServiceResource), TrackingDeleteWrapper(resources.CortexSearchService, deleteFunc)),

		CustomizeDiff: TrackingCustomDiffWrapper(
			resources.CortexSearchService,
			ComputedIfAnyAttributeChanged(cortexSearchServiceSchema, DescribeOutputAttributeName, "embedding_model", "primary_key", "attributes"),
		),

		Schema: cortexSearchServiceSchema,
		Importer: &schema.ResourceImporter{
			StateContext: ImportCortexSearchService,
		},
		Timeouts: &schema.ResourceTimeout{
			Create: schema.DefaultTimeout(60 * time.Minute),
			Delete: schema.DefaultTimeout(defaultDeleteTimeout),
			Update: schema.DefaultTimeout(60 * time.Minute),
			Read:   schema.DefaultTimeout(defaultReadTimeout),
		},
	}
}

func ImportCortexSearchService(ctx context.Context, d *schema.ResourceData, meta any) ([]*schema.ResourceData, error) {
	client := meta.(*provider.Context).Client
	id := helpers.DecodeSnowflakeIDLegacy(d.Id()).(sdk.SchemaObjectIdentifier)

	cortexSearchServiceDetails, err := client.CortexSearchServices.Describe(ctx, id)
	if err != nil {
		return nil, err
	}

	if cortexSearchServiceDetails.EmbeddingModel != nil {
		if err := d.Set("embedding_model", *cortexSearchServiceDetails.EmbeddingModel); err != nil {
			return nil, err
		}
	}

	if len(cortexSearchServiceDetails.PrimaryKeyColumns) > 0 {
		if err := d.Set("primary_key", cortexSearchServiceDetails.PrimaryKeyColumns); err != nil {
			return nil, err
		}
	}

	errs := errors.Join(
		d.Set("name", cortexSearchServiceDetails.Name),
		d.Set("schema", cortexSearchServiceDetails.SchemaName),
		d.Set("database", cortexSearchServiceDetails.DatabaseName),
	)
	if errs != nil {
		return nil, errs
	}
	return []*schema.ResourceData{d}, nil
}

func GetReadCortexSearchServiceFunc(withExternalChangesMarking bool) schema.ReadContextFunc {
	return func(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
		client := meta.(*provider.Context).Client

		id := helpers.DecodeSnowflakeIDLegacy(d.Id()).(sdk.SchemaObjectIdentifier)
		cortexSearchService, err := client.CortexSearchServices.ShowByIDSafely(ctx, id)
		if err != nil {
			if errors.Is(err, sdk.ErrObjectNotFound) {
				log.Printf("[DEBUG] cortex search service (%s) not found", d.Id())
				d.SetId("")
				return diag.Diagnostics{
					diag.Diagnostic{
						Severity: diag.Warning,
						Summary:  "Failed to query cortex search service. Marking the resource as removed.",
						Detail:   fmt.Sprintf("Cortex search service id: %s, Err: %s", id.FullyQualifiedName(), err),
					},
				}
			}
			return diag.FromErr(err)
		}

		if err := d.Set("name", cortexSearchService.Name); err != nil {
			return diag.FromErr(err)
		}
		if err := d.Set("database", cortexSearchService.DatabaseName); err != nil {
			return diag.FromErr(err)
		}
		if err := d.Set("schema", cortexSearchService.SchemaName); err != nil {
			return diag.FromErr(err)
		}
		if err := d.Set("comment", cortexSearchService.Comment); err != nil {
			return diag.FromErr(err)
		}
		if err := d.Set("created_on", cortexSearchService.CreatedOn.String()); err != nil {
			return diag.FromErr(err)
		}

		cortexSearchServiceDetails, err := client.CortexSearchServices.Describe(ctx, id)
		if err != nil {
			return diag.FromErr(err)
		}

		if withExternalChangesMarking {
			var embeddingModel string
			if cortexSearchServiceDetails.EmbeddingModel != nil {
				embeddingModel = *cortexSearchServiceDetails.EmbeddingModel
			}
			normalizeStringList := func(v any) any {
				if list, ok := v.([]any); ok {
					return expandStringList(list)
				}
				return v
			}
			primaryKeyColumns := cortexSearchServiceDetails.PrimaryKeyColumns
			if primaryKeyColumns == nil {
				primaryKeyColumns = []string{}
			}
			if err = handleExternalChangesToObjectInFlatDescribeDeepEqual(
				d,
				outputMapping{"embedding_model", "embedding_model", embeddingModel, embeddingModel, nil},
				outputMapping{"primary_key_columns", "primary_key", primaryKeyColumns, primaryKeyColumns, normalizeStringList},
			); err != nil {
				return diag.FromErr(err)
			}
		}

		if err = setStateToValuesFromConfig(d, cortexSearchServiceSchema, []string{
			"embedding_model",
			"primary_key",
		}); err != nil {
			return diag.FromErr(err)
		}

		errs := errors.Join(
			d.Set(DescribeOutputAttributeName, []map[string]any{schemas.CortexSearchServiceDetailsToSchema(cortexSearchServiceDetails)}),
			d.Set(FullyQualifiedNameAttributeName, id.FullyQualifiedName()),
		)
		if errs != nil {
			return diag.FromErr(errs)
		}

		return nil
	}
}

// ReadCortexSearchService implements schema.ReadFunc.
func ReadCortexSearchService(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	return GetReadCortexSearchServiceFunc(true)(ctx, d, meta)
}

// CreateCortexSearchService implements schema.CreateFunc.
func CreateCortexSearchService(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	client := meta.(*provider.Context).Client

	databaseName := d.Get("database").(string)
	schemaName := d.Get("schema").(string)
	name := d.Get("name").(string)
	on := d.Get("on").(string)
	id := sdk.NewSchemaObjectIdentifier(databaseName, schemaName, name)

	warehouse := sdk.NewAccountObjectIdentifier(d.Get("warehouse").(string))
	target_lag := d.Get("target_lag").(string)
	query := d.Get("query").(string)

	request := sdk.NewCreateCortexSearchServiceRequest(id, on, warehouse, target_lag, query)
	if v, ok := d.GetOk("comment"); ok {
		request.WithComment(v.(string))
	}
	if v, ok := d.GetOk("embedding_model"); ok {
		request.WithEmbeddingModel(v.(string))
	}
	if v, ok := d.GetOk("primary_key"); ok && len(v.(*schema.Set).List()) > 0 {
		request.WithPrimaryKey(expandStringList(v.(*schema.Set).List()))
	}
	if v, ok := d.GetOk("attributes"); ok && len(v.(*schema.Set).List()) > 0 {
		attributes := sdk.AttributesRequest{
			Columns: expandStringList(v.(*schema.Set).List()),
		}
		request.WithAttributes(attributes)
	}
	if v, ok := d.GetOk("auto_suspend"); ok {
		request.WithAutoSuspend(v.(int))
	}
	if err := booleanStringAttributeCreate(d, "request_logging", &request.RequestLogging); err != nil {
		return diag.FromErr(err)
	}
	var diags diag.Diagnostics
	if err := client.CortexSearchServices.Create(ctx, request); err != nil {
		diags = append(diags, diag.FromErr(err)...)
	}
	d.SetId(helpers.EncodeSnowflakeIDLegacy(id))

	return append(diags, GetReadCortexSearchServiceFunc(false)(ctx, d, meta)...)
}

// UpdateCortexSearchService implements schema.UpdateFunc.
func UpdateCortexSearchService(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	client := meta.(*provider.Context).Client
	id := helpers.DecodeSnowflakeIDLegacy(d.Id()).(sdk.SchemaObjectIdentifier)
	request := sdk.NewAlterCortexSearchServiceRequest(id)

	set := sdk.NewCortexSearchServiceSetRequest()
	if d.HasChange("target_lag") {
		tl := d.Get("target_lag").(string)
		set.WithTargetLag(tl)
	}

	if d.HasChange("warehouse") {
		warehouseName := d.Get("warehouse").(string)
		set.WithWarehouse(sdk.NewAccountObjectIdentifier(warehouseName))
	}

	if d.HasChange("comment") {
		comment := d.Get("comment").(string)
		set.WithComment(comment)
	}

	// REQUEST_LOGGING has no UNSET or NULL form, so removing it from the config sets the Snowflake default (FALSE) explicitly.
	// An empty old value means the field was never managed (state from before the field existed, or right after import);
	// the fallback is skipped then, because the current value can't be read and resetting it would silently disable logging.
	if old, _ := d.GetChange("request_logging"); old.(string) != "" || d.Get("request_logging").(string) != BooleanDefault {
		if err := booleanStringAttributeUnsetFallbackUpdate(d, "request_logging", &set.RequestLogging, false); err != nil {
			return diag.FromErr(err)
		}
	}

	setDefaults := sdk.NewCortexSearchServiceSetDefaultsRequest()
	if err := intAttributeUpdate(d, "auto_suspend", &set.AutoSuspend, &setDefaults.AutoSuspend); err != nil {
		return diag.FromErr(err)
	}

	var diags diag.Diagnostics
	if *set != *sdk.NewCortexSearchServiceSetRequest() {
		request.WithSet(*set)
		if err := client.CortexSearchServices.Alter(ctx, request); err != nil {
			diags = append(diags, diag.FromErr(err)...)
		}
	}

	// AUTO_SUSPEND cannot be reset with a generic UNSET; Snowflake requires a dedicated
	// SET AUTO_SUSPEND = NULL statement, which is mutually exclusive with the SET clause above.
	if setDefaults.AutoSuspend != nil {
		resetRequest := sdk.NewAlterCortexSearchServiceRequest(id).WithSetDefaults(*setDefaults)
		if err := client.CortexSearchServices.Alter(ctx, resetRequest); err != nil {
			diags = append(diags, diag.FromErr(err)...)
		}
	}

	// PRIMARY KEY has dedicated SET and UNSET clauses, both mutually exclusive with the SET clause above.
	if d.HasChange("primary_key") {
		primaryKeyRequest := sdk.NewAlterCortexSearchServiceRequest(id)
		if v, ok := d.GetOk("primary_key"); ok && v.(*schema.Set).Len() > 0 {
			setPrimaryKey := sdk.NewCortexSearchServiceSetPrimaryKeyRequest().WithPrimaryKey(expandStringList(v.(*schema.Set).List()))
			primaryKeyRequest.WithSetPrimaryKey(*setPrimaryKey)
		} else {
			primaryKeyRequest.WithUnsetPrimaryKey(true)
		}
		if err := client.CortexSearchServices.Alter(ctx, primaryKeyRequest); err != nil {
			diags = append(diags, diag.FromErr(err)...)
		}
	}

	if d.HasChange("attributes") {
		attributesRequest := sdk.NewAlterCortexSearchServiceRequest(id)
		if v, ok := d.GetOk("attributes"); ok && v.(*schema.Set).Len() > 0 {
			setAttributes := sdk.NewCortexSearchServiceSetAttributesRequest().WithColumns(expandStringList(v.(*schema.Set).List()))
			attributesRequest.WithSetAttributes(*setAttributes)
		} else {
			attributesRequest.WithUnsetAttributes(true)
		}
		if err := client.CortexSearchServices.Alter(ctx, attributesRequest); err != nil {
			diags = append(diags, diag.FromErr(err)...)
		}
	}

	return append(diags, GetReadCortexSearchServiceFunc(false)(ctx, d, meta)...)
}
