package resources

import (
	"context"
	"errors"
	"fmt"
	"strconv"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/helpers"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/collections"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/provider"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/provider/previewfeatures"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/provider/resources"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/schemas"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/customdiff"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
)

const (
	// ConfigOutputAttributeName holds the output of SYSTEM$GET_CATALOG_LINKED_DATABASE_CONFIG.
	ConfigOutputAttributeName = "config_output"

	// Server-side defaults that are restored when the attributes without an UNSET are removed from the configuration.
	catalogLinkedDatabaseDefaultSyncIntervalSeconds    = 30
	catalogLinkedDatabaseDefaultAllowedWriteOperations = sdk.CatalogLinkedDatabaseAllowedWriteOperationsAll
)

var catalogLinkedDatabaseConfigOutputSchema = map[string]*schema.Schema{
	"catalog_integration":         {Type: schema.TypeString, Computed: true, Description: "The catalog integration used by the database."},
	"catalog_name":                {Type: schema.TypeString, Computed: true, Description: "The catalog name."},
	"external_volume":             {Type: schema.TypeString, Computed: true, Description: "The external volume of the database."},
	"sync_interval_seconds":       {Type: schema.TypeInt, Computed: true, Description: "The sync interval in seconds."},
	"namespace_mode":              {Type: schema.TypeString, Computed: true, Description: "The namespace mode."},
	"namespace_flatten_delimiter": {Type: schema.TypeString, Computed: true, Description: "The namespace flatten delimiter."},
	"allowed_write_operations":    {Type: schema.TypeString, Computed: true, Description: "The allowed write operations."},
	"catalog_case_sensitivity":    {Type: schema.TypeString, Computed: true, Description: "The catalog case sensitivity."},
	"is_suspended":                {Type: schema.TypeBool, Computed: true, Description: "Whether the discovery is suspended."},
	"allowed_namespaces":          {Type: schema.TypeSet, Computed: true, Elem: &schema.Schema{Type: schema.TypeString}, Description: "The allowed namespaces."},
	"blocked_namespaces":          {Type: schema.TypeSet, Computed: true, Elem: &schema.Schema{Type: schema.TypeString}, Description: "The blocked namespaces."},
}

// suppressWhenUnset suppresses the diff for optional ForceNew attributes that are not configured,
// so that the value chosen by Snowflake does not cause a recreation.
func suppressWhenUnset(_, _, newValue string, _ *schema.ResourceData) bool {
	return newValue == ""
}

// suppressWhenUnsetAndDefault suppresses the diff for an unconfigured attribute that already has the default value.
func suppressWhenUnsetAndDefault(defaultValue string) schema.SchemaDiffSuppressFunc {
	return func(_, oldValue, newValue string, _ *schema.ResourceData) bool {
		return (newValue == "" || newValue == "0") && (oldValue == defaultValue || oldValue == "")
	}
}

var catalogLinkedDatabaseSchema = map[string]*schema.Schema{
	"name": {
		Type:             schema.TypeString,
		Required:         true,
		Description:      blocklistedCharactersFieldDescription("Specifies the identifier for the database; must be unique for your account."),
		DiffSuppressFunc: suppressIdentifierQuoting,
	},
	"linked_catalog": {
		Type:        schema.TypeList,
		Required:    true,
		MaxItems:    1,
		Description: "Specifies how the database is linked to a remote catalog.",
		Elem: &schema.Resource{
			Schema: map[string]*schema.Schema{
				"catalog": {
					Type:             schema.TypeString,
					Required:         true,
					ForceNew:         true,
					ValidateDiagFunc: IsValidIdentifier[sdk.AccountObjectIdentifier](),
					DiffSuppressFunc: suppressIdentifierQuoting,
					Description:      "Specifies the catalog integration used to connect to the remote catalog. Changing this value recreates the database.",
				},
				"allowed_namespaces": {
					Type:        schema.TypeSet,
					Optional:    true,
					Elem:        &schema.Schema{Type: schema.TypeString},
					Description: "Specifies the namespaces from the remote catalog allowed to be synced into the database. If both `allowed_namespaces` and `blocked_namespaces` are specified, `blocked_namespaces` takes precedence.",
				},
				"blocked_namespaces": {
					Type:        schema.TypeSet,
					Optional:    true,
					Elem:        &schema.Schema{Type: schema.TypeString},
					Description: "Specifies the namespaces from the remote catalog blocked from being synced into the database. If both `allowed_namespaces` and `blocked_namespaces` are specified, `blocked_namespaces` takes precedence.",
				},
				"allowed_write_operations": {
					Type:             schema.TypeString,
					Optional:         true,
					ValidateDiagFunc: sdkValidation(sdk.ToCatalogLinkedDatabaseAllowedWriteOperations),
					DiffSuppressFunc: SuppressIfAny(NormalizeAndCompare(sdk.ToCatalogLinkedDatabaseAllowedWriteOperations), suppressWhenUnsetAndDefault(string(catalogLinkedDatabaseDefaultAllowedWriteOperations))),
					Description:      fmt.Sprintf("Specifies the write operations allowed on the tables in the database. Valid values are (case-insensitive): %s. When removed from the configuration, the value is set back to `%s`.", possibleValuesListed(sdk.AllCatalogLinkedDatabaseAllowedWriteOperations), catalogLinkedDatabaseDefaultAllowedWriteOperations),
				},
				"namespace_mode": {
					Type:             schema.TypeString,
					Optional:         true,
					ForceNew:         true,
					ValidateDiagFunc: sdkValidation(sdk.ToCatalogLinkedDatabaseNamespaceMode),
					DiffSuppressFunc: SuppressIfAny(NormalizeAndCompare(sdk.ToCatalogLinkedDatabaseNamespaceMode), suppressWhenUnset),
					Description:      fmt.Sprintf("Specifies how nested namespaces in the remote catalog are handled. Valid values are (case-insensitive): %s. Changing this value recreates the database.", possibleValuesListed(sdk.AllCatalogLinkedDatabaseNamespaceModes)),
				},
				"namespace_flatten_delimiter": {
					Type:        schema.TypeString,
					Optional:    true,
					ForceNew:    true,
					Description: "Specifies the delimiter used to flatten nested namespaces. Only applicable when `namespace_mode` is `FLATTEN_NESTED_NAMESPACE`. Changing this value recreates the database.",
				},
				"sync_interval_seconds": {
					Type:     schema.TypeInt,
					Optional: true,
					// Server-side limits can change, so no upper bound is validated here.
					ValidateDiagFunc: validation.ToDiagFunc(validation.IntAtLeast(1)),
					DiffSuppressFunc: suppressWhenUnsetAndDefault(strconv.Itoa(catalogLinkedDatabaseDefaultSyncIntervalSeconds)),
					Description:      fmt.Sprintf("Specifies how often, in seconds, the database is synced with the remote catalog. For the supported values, check the Snowflake documentation linked in the resource description. When removed from the configuration, the value is set back to `%d`.", catalogLinkedDatabaseDefaultSyncIntervalSeconds),
				},
			},
		},
	},
	"external_volume": {
		Type:             schema.TypeString,
		Optional:         true,
		ForceNew:         true,
		ValidateDiagFunc: IsValidIdentifier[sdk.AccountObjectIdentifier](),
		DiffSuppressFunc: SuppressIfAny(suppressIdentifierQuoting, suppressWhenUnset),
		Description:      relatedResourceDescription("Specifies the external volume where the data of the linked tables is stored. Required unless the catalog vends credentials. Changing this value recreates the database; removing it from the configuration keeps the current value.", resources.ExternalVolume),
	},
	"catalog_case_sensitivity": {
		Type:             schema.TypeString,
		Optional:         true,
		ForceNew:         true,
		ValidateDiagFunc: sdkValidation(sdk.ToDatabaseCatalogCaseSensitivity),
		DiffSuppressFunc: SuppressIfAny(NormalizeAndCompare(sdk.ToDatabaseCatalogCaseSensitivity), suppressWhenUnset),
		Description:      fmt.Sprintf("Specifies how the case of the identifiers from the remote catalog is handled. Valid values are (case-insensitive): %s. Changing this value recreates the database.", possibleValuesListed(sdk.AllDatabaseCatalogCaseSensitivities)),
	},
	"comment": {
		Type:        schema.TypeString,
		Optional:    true,
		Description: "Specifies a comment for the database.",
	},
	"kind": {
		Type:        schema.TypeString,
		Computed:    true,
		Description: "Holds the kind of the database from `SHOW DATABASES`. If the database is changed externally to a different kind, the resource is recreated.",
	},
	ConfigOutputAttributeName: {
		Type:        schema.TypeList,
		Computed:    true,
		Description: "Outputs the result of `SYSTEM$GET_CATALOG_LINKED_DATABASE_CONFIG` for this database.",
		Elem: &schema.Resource{
			Schema: catalogLinkedDatabaseConfigOutputSchema,
		},
	},
	ShowOutputAttributeName: {
		Type:        schema.TypeList,
		Computed:    true,
		Description: "Outputs the result of `SHOW DATABASES` for this database.",
		Elem: &schema.Resource{
			Schema: schemas.ShowDatabaseSchema,
		},
	},
	FullyQualifiedNameAttributeName: schemas.FullyQualifiedNameSchema,
}

func CatalogLinkedDatabase() *schema.Resource {
	deleteFunc := ResourceDeleteContextFunc(
		sdk.ParseAccountObjectIdentifier,
		func(client *sdk.Client) DropSafelyFunc[sdk.AccountObjectIdentifier] {
			return client.Databases.DropSafely
		},
	)

	return &schema.Resource{
		CreateContext: PreviewFeatureCreateContextWrapper(string(previewfeatures.CatalogLinkedDatabaseResource), TrackingCreateWrapper(resources.CatalogLinkedDatabase, CreateCatalogLinkedDatabase)),
		ReadContext:   PreviewFeatureReadContextWrapper(string(previewfeatures.CatalogLinkedDatabaseResource), TrackingReadWrapper(resources.CatalogLinkedDatabase, ReadCatalogLinkedDatabase)),
		UpdateContext: PreviewFeatureUpdateContextWrapper(string(previewfeatures.CatalogLinkedDatabaseResource), TrackingUpdateWrapper(resources.CatalogLinkedDatabase, UpdateCatalogLinkedDatabase)),
		DeleteContext: PreviewFeatureDeleteContextWrapper(string(previewfeatures.CatalogLinkedDatabaseResource), TrackingDeleteWrapper(resources.CatalogLinkedDatabase, deleteFunc)),
		Description:   "Resource used to manage catalog-linked databases, i.e. databases synced with an external Iceberg REST catalog. For more information, check [CREATE DATABASE (catalog-linked) documentation](https://docs.snowflake.com/en/sql-reference/sql/create-database-catalog-linked). Note that a reachable external Iceberg REST catalog and a corresponding catalog integration are required.",

		Schema: catalogLinkedDatabaseSchema,
		Importer: &schema.ResourceImporter{
			StateContext: TrackingImportWrapper(resources.CatalogLinkedDatabase, ImportName[sdk.AccountObjectIdentifier]),
		},
		Timeouts: defaultTimeouts,
		CustomizeDiff: TrackingCustomDiffWrapper(resources.CatalogLinkedDatabase, customdiff.All(
			validateNamespaceFlattenDelimiterUsage,
			RecreateWhenResourceTypeChangedExternally("kind", sdk.DatabaseKindCatalogLinkedDatabase, sdk.ToDatabaseKind),
			ComputedIfAnyAttributeChanged(catalogLinkedDatabaseSchema, ShowOutputAttributeName, "name", "comment"),
			ComputedIfAnyAttributeChanged(catalogLinkedDatabaseSchema, ConfigOutputAttributeName,
				"linked_catalog.0.allowed_namespaces",
				"linked_catalog.0.blocked_namespaces",
				"linked_catalog.0.allowed_write_operations",
				"linked_catalog.0.sync_interval_seconds",
			),
			ComputedIfAnyAttributeChanged(catalogLinkedDatabaseSchema, FullyQualifiedNameAttributeName, "name"),
		)),
	}
}

// Outside FLATTEN_NESTED_NAMESPACE mode Snowflake reports the delimiter as null, which would
// permanently diff this ForceNew field. HasChange is needed because diff.Get falls back to the
// state value for Computed attributes absent from the configuration.
func validateNamespaceFlattenDelimiterUsage(_ context.Context, diff *schema.ResourceDiff, _ any) error {
	if !diff.HasChange("linked_catalog.0.namespace_flatten_delimiter") {
		return nil
	}
	if diff.Get("linked_catalog.0.namespace_flatten_delimiter").(string) == "" {
		return nil
	}
	namespaceMode, err := sdk.ToCatalogLinkedDatabaseNamespaceMode(diff.Get("linked_catalog.0.namespace_mode").(string))
	if err != nil || namespaceMode != sdk.CatalogLinkedDatabaseNamespaceModeFlattenNestedNamespace {
		return fmt.Errorf("namespace_flatten_delimiter can only be set when namespace_mode is %s", sdk.CatalogLinkedDatabaseNamespaceModeFlattenNestedNamespace)
	}
	return nil
}

func CreateCatalogLinkedDatabase(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	client := meta.(*provider.Context).Client

	id, err := sdk.ParseAccountObjectIdentifier(d.Get("name").(string))
	if err != nil {
		return diag.FromErr(err)
	}

	linkedCatalogRequest, err := buildLinkedCatalogRequest(d)
	if err != nil {
		return diag.FromErr(err)
	}
	request := sdk.NewCreateCatalogLinkedDatabaseRequest(id).WithLinkedCatalog(*linkedCatalogRequest)

	errs := errors.Join(
		attributeMappedValueCreateBuilder(d, "external_volume", request.WithExternalVolume, sdk.ParseAccountObjectIdentifier),
		attributeMappedValueCreateBuilder(d, "catalog_case_sensitivity", request.WithCatalogCaseSensitivity, sdk.ToDatabaseCatalogCaseSensitivity),
		stringAttributeCreateBuilder(d, "comment", request.WithComment),
	)
	if errs != nil {
		return diag.FromErr(errs)
	}

	if err := client.Databases.CreateCatalogLinked(ctx, request); err != nil {
		return diag.FromErr(fmt.Errorf("error creating catalog-linked database %v, err = %w", id.FullyQualifiedName(), err))
	}

	d.SetId(helpers.EncodeResourceIdentifier(id))
	return ReadCatalogLinkedDatabase(ctx, d, meta)
}

func buildLinkedCatalogRequest(d *schema.ResourceData) (*sdk.LinkedCatalogRequest, error) {
	linkedCatalog := d.Get("linked_catalog").([]any)[0].(map[string]any)

	catalogId, err := sdk.ParseAccountObjectIdentifier(linkedCatalog["catalog"].(string))
	if err != nil {
		return nil, err
	}
	request := sdk.NewLinkedCatalogRequest().WithCatalog(catalogId)

	if v := linkedCatalog["allowed_namespaces"].(*schema.Set); v.Len() > 0 {
		request.WithAllowedNamespaces(expandStringList(v.List()))
	}
	if v := linkedCatalog["blocked_namespaces"].(*schema.Set); v.Len() > 0 {
		request.WithBlockedNamespaces(expandStringList(v.List()))
	}
	if v := linkedCatalog["allowed_write_operations"].(string); v != "" {
		allowedWriteOperations, err := sdk.ToCatalogLinkedDatabaseAllowedWriteOperations(v)
		if err != nil {
			return nil, err
		}
		request.WithAllowedWriteOperations(allowedWriteOperations)
	}
	if v := linkedCatalog["namespace_mode"].(string); v != "" {
		namespaceMode, err := sdk.ToCatalogLinkedDatabaseNamespaceMode(v)
		if err != nil {
			return nil, err
		}
		request.WithNamespaceMode(namespaceMode)
	}
	if v := linkedCatalog["namespace_flatten_delimiter"].(string); v != "" {
		request.WithNamespaceFlattenDelimiter(v)
	}
	if v := linkedCatalog["sync_interval_seconds"].(int); v != 0 {
		request.WithSyncIntervalSeconds(v)
	}
	return request, nil
}

func ReadCatalogLinkedDatabase(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	client := meta.(*provider.Context).Client
	id, err := sdk.ParseAccountObjectIdentifier(d.Id())
	if err != nil {
		return diag.FromErr(err)
	}

	database, err := client.Databases.ShowByIDSafely(ctx, id)
	if err != nil {
		if errors.Is(err, sdk.ErrObjectNotFound) {
			d.SetId("")
			return diag.Diagnostics{
				diag.Diagnostic{
					Severity: diag.Warning,
					Summary:  "Failed to query catalog-linked database. Marking the resource as removed.",
					Detail:   fmt.Sprintf("Catalog-linked database id: %s, Err: %s", id.FullyQualifiedName(), err),
				},
			}
		}
		return diag.FromErr(err)
	}

	var kind string
	if database.Kind != nil {
		kind = string(*database.Kind)
	}

	if database.Kind == nil || *database.Kind != sdk.DatabaseKindCatalogLinkedDatabase {
		// Nothing is managed yet (e.g. during import) or the kind is unknown, so refuse to continue.
		if _, ok := d.GetOk("linked_catalog"); !ok || database.Kind == nil {
			return diag.FromErr(fmt.Errorf("database %s is not a catalog-linked database; use the snowflake_database resource (or the matching variant) to manage it", id.FullyQualifiedName()))
		}
		// The database was replaced externally by a different kind. Only the kind is stored, so that the resource is recreated in the plan.
		return diag.FromErr(d.Set("kind", kind))
	}

	config, err := client.SystemFunctions.GetCatalogLinkedDatabaseConfig(ctx, sdk.NewGetCatalogLinkedDatabaseConfigRequest(*sdk.NewGetCatalogLinkedDatabaseConfigArgumentsRequest(id)))
	if err != nil {
		return diag.FromErr(err)
	}

	linkedCatalog := map[string]any{
		"catalog":            config.CatalogIntegration.Name(),
		"allowed_namespaces": config.AllowedNamespaces,
		"blocked_namespaces": config.BlockedNamespaces,
	}
	if config.AllowedWriteOperations != nil {
		linkedCatalog["allowed_write_operations"] = string(*config.AllowedWriteOperations)
	}
	if config.NamespaceMode != nil {
		linkedCatalog["namespace_mode"] = string(*config.NamespaceMode)
	}
	if config.NamespaceFlattenDelimiter != nil {
		linkedCatalog["namespace_flatten_delimiter"] = *config.NamespaceFlattenDelimiter
	}
	if config.SyncIntervalSeconds != nil {
		linkedCatalog["sync_interval_seconds"] = *config.SyncIntervalSeconds
	}

	errs := errors.Join(
		d.Set(FullyQualifiedNameAttributeName, id.FullyQualifiedName()),
		d.Set("name", database.Name),
		d.Set("kind", kind),
		d.Set("linked_catalog", []any{linkedCatalog}),
		setOptionalValueWithMapping(d, "external_volume", config.ExternalVolume, func(v *sdk.AccountObjectIdentifier) string { return v.Name() }),
		setOptionalValueWithMapping(d, "catalog_case_sensitivity", config.CatalogCaseSensitivity, func(v *sdk.DatabaseCatalogCaseSensitivity) string { return string(*v) }),
		d.Set("comment", database.Comment),
		d.Set(ConfigOutputAttributeName, []map[string]any{catalogLinkedDatabaseConfigToSchema(config)}),
		d.Set(ShowOutputAttributeName, []map[string]any{schemas.DatabaseToSchema(database)}),
	)

	return diag.FromErr(errs)
}

func UpdateCatalogLinkedDatabase(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	client := meta.(*provider.Context).Client
	id, err := sdk.ParseAccountObjectIdentifier(d.Id())
	if err != nil {
		return diag.FromErr(err)
	}

	if d.HasChange("name") {
		newId, err := sdk.ParseAccountObjectIdentifier(d.Get("name").(string))
		if err != nil {
			return diag.FromErr(err)
		}

		if err := client.Databases.Alter(ctx, sdk.NewAlterDatabaseRequest(id).WithRenameTo(newId)); err != nil {
			return diag.FromErr(err)
		}

		d.SetId(helpers.EncodeResourceIdentifier(newId))
		id = newId
	}

	if diags := updateCatalogLinkedDatabaseNamespaces(ctx, client, d, id, "linked_catalog.0.allowed_namespaces",
		func(request *sdk.AlterCatalogLinkedDatabaseRequest, namespaces []string) {
			request.WithAddToAllowedNamespaces(*sdk.NewAddToAllowedNamespacesRequest(namespaces))
		},
		func(request *sdk.AlterCatalogLinkedDatabaseRequest, namespaces []string) {
			request.WithRemoveFromAllowedNamespaces(*sdk.NewRemoveFromAllowedNamespacesRequest(namespaces))
		},
		func(request *sdk.AlterCatalogLinkedDatabaseRequest) {
			request.WithUnsetAllowedNamespaces(true)
		},
	); diags != nil {
		return diags
	}

	if diags := updateCatalogLinkedDatabaseNamespaces(ctx, client, d, id, "linked_catalog.0.blocked_namespaces",
		func(request *sdk.AlterCatalogLinkedDatabaseRequest, namespaces []string) {
			request.WithAddToBlockedNamespaces(*sdk.NewAddToBlockedNamespacesRequest(namespaces))
		},
		func(request *sdk.AlterCatalogLinkedDatabaseRequest, namespaces []string) {
			request.WithRemoveFromBlockedNamespaces(*sdk.NewRemoveFromBlockedNamespacesRequest(namespaces))
		},
		func(request *sdk.AlterCatalogLinkedDatabaseRequest) {
			request.WithUnsetBlockedNamespaces(true)
		},
	); diags != nil {
		return diags
	}

	setRequest := sdk.NewCatalogLinkedDatabaseSetRequest()
	if errs := errors.Join(
		intAttributeUnsetFallbackUpdateWithZeroDefault(d, "linked_catalog.0.sync_interval_seconds", &setRequest.SyncIntervalSeconds, catalogLinkedDatabaseDefaultSyncIntervalSeconds),
		attributeMappedValueUpdateSetOnlyFallback(d, "linked_catalog.0.allowed_write_operations", &setRequest.AllowedWriteOperations, sdk.ToCatalogLinkedDatabaseAllowedWriteOperations, catalogLinkedDatabaseDefaultAllowedWriteOperations),
	); errs != nil {
		return diag.FromErr(errs)
	}
	if (*setRequest != sdk.CatalogLinkedDatabaseSetRequest{}) {
		if err := client.Databases.AlterCatalogLinked(ctx, sdk.NewAlterCatalogLinkedDatabaseRequest(id).WithSet(*setRequest)); err != nil {
			return diag.FromErr(fmt.Errorf("error setting linked catalog properties for catalog-linked database %v, err = %w", id.FullyQualifiedName(), err))
		}
	}

	if d.HasChange("comment") {
		comment := d.Get("comment").(string)
		if len(comment) > 0 {
			err = client.Databases.Alter(ctx, sdk.NewAlterDatabaseRequest(id).WithSet(*sdk.NewDatabaseSetRequest().WithComment(comment)))
		} else {
			err = client.Databases.Alter(ctx, sdk.NewAlterDatabaseRequest(id).WithUnset(*sdk.NewDatabaseUnsetRequest().WithComment(true)))
		}
		if err != nil {
			return diag.FromErr(err)
		}
	}

	return ReadCatalogLinkedDatabase(ctx, d, meta)
}

func updateCatalogLinkedDatabaseNamespaces(
	ctx context.Context,
	client *sdk.Client,
	d *schema.ResourceData,
	id sdk.AccountObjectIdentifier,
	attributePath string,
	withAdd func(*sdk.AlterCatalogLinkedDatabaseRequest, []string),
	withRemove func(*sdk.AlterCatalogLinkedDatabaseRequest, []string),
	withUnset func(*sdk.AlterCatalogLinkedDatabaseRequest),
) diag.Diagnostics {
	if !d.HasChange(attributePath) {
		return nil
	}

	oldValue, newValue := d.GetChange(attributePath)
	oldNamespaces, newNamespaces := oldValue.(*schema.Set), newValue.(*schema.Set)

	if newNamespaces.Len() == 0 {
		request := sdk.NewAlterCatalogLinkedDatabaseRequest(id)
		withUnset(request)
		if err := client.Databases.AlterCatalogLinked(ctx, request); err != nil {
			return diag.FromErr(fmt.Errorf("error unsetting namespaces for catalog-linked database %v, err = %w", id.FullyQualifiedName(), err))
		}
		return nil
	}

	// Each ALTER accepts exactly one action.
	if added := newNamespaces.Difference(oldNamespaces); added.Len() > 0 {
		request := sdk.NewAlterCatalogLinkedDatabaseRequest(id)
		withAdd(request, expandStringList(added.List()))
		if err := client.Databases.AlterCatalogLinked(ctx, request); err != nil {
			return diag.FromErr(fmt.Errorf("error adding namespaces for catalog-linked database %v, err = %w", id.FullyQualifiedName(), err))
		}
	}
	if removed := oldNamespaces.Difference(newNamespaces); removed.Len() > 0 {
		request := sdk.NewAlterCatalogLinkedDatabaseRequest(id)
		withRemove(request, expandStringList(removed.List()))
		if err := client.Databases.AlterCatalogLinked(ctx, request); err != nil {
			return diag.FromErr(fmt.Errorf("error removing namespaces for catalog-linked database %v, err = %w", id.FullyQualifiedName(), err))
		}
	}
	return nil
}

func catalogLinkedDatabaseConfigToSchema(config *sdk.CatalogLinkedDatabaseConfig) map[string]any {
	result := map[string]any{
		"catalog_integration": config.CatalogIntegration.Name(),
		"allowed_namespaces":  collections.ToAnySlice(config.AllowedNamespaces),
		"blocked_namespaces":  collections.ToAnySlice(config.BlockedNamespaces),
	}
	if config.CatalogName != nil {
		result["catalog_name"] = *config.CatalogName
	}
	if config.ExternalVolume != nil {
		result["external_volume"] = config.ExternalVolume.Name()
	}
	if config.SyncIntervalSeconds != nil {
		result["sync_interval_seconds"] = *config.SyncIntervalSeconds
	}
	if config.NamespaceMode != nil {
		result["namespace_mode"] = string(*config.NamespaceMode)
	}
	if config.NamespaceFlattenDelimiter != nil {
		result["namespace_flatten_delimiter"] = *config.NamespaceFlattenDelimiter
	}
	if config.AllowedWriteOperations != nil {
		result["allowed_write_operations"] = string(*config.AllowedWriteOperations)
	}
	if config.CatalogCaseSensitivity != nil {
		result["catalog_case_sensitivity"] = string(*config.CatalogCaseSensitivity)
	}
	if config.IsSuspended != nil {
		result["is_suspended"] = *config.IsSuspended
	}
	return result
}
