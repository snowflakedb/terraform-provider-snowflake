package resources

import (
	"context"
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/internal/tracking"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/provider"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/telemetry"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/provider/previewfeatures"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/provider/resources"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"

	"github.com/hashicorp/go-cty/cty"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

const (
	FullyQualifiedNameAttributeName = "fully_qualified_name"
	AtAttributeName                 = "at"
	BeforeAttributeName             = "before"
)

// DiffSuppressStatement will suppress diffs between statements if they differ in only case or in
// runs of whitespace (\s+ = \s). This is needed because the snowflake api does not faithfully
// round-trip queries, so we cannot do a simple character-wise comparison to detect changes.
//
// Warnings: We will have false positives in cases where a change in case or run of whitespace is
// semantically significant.
//
// If we can find a sql parser that can handle the snowflake dialect then we should switch to parsing
// queries and either comparing ASTs or emitting a canonical serialization for comparison. I couldn't
// find such a library.
var DiffSuppressStatement = NormalizeAndCompare(normalizeStatement)

// normalizeStatement is the normalization behind DiffSuppressStatement: it ignores case and runs of whitespace.
func normalizeStatement(statement string) (string, error) {
	return strings.ToLower(normalizeQuery(statement)), nil
}

var space = regexp.MustCompile(`\s+`)

func normalizeQuery(str string) string {
	return strings.TrimSpace(space.ReplaceAllString(str, " "))
}

// TODO [SNOW-1325214]: address during stage resource rework
func suppressQuoting(_, oldValue, newValue string, _ *schema.ResourceData) bool {
	if oldValue == "" || newValue == "" {
		return false
	} else {
		oldWithoutQuotes := strings.ReplaceAll(oldValue, "'", "")
		newWithoutQuotes := strings.ReplaceAll(newValue, "'", "")
		return oldWithoutQuotes == newWithoutQuotes
	}
}

// ctyGoPrimitive constrains ctyValueToGo to the Go types that map to the cty
// kinds we read from Terraform config
type ctyGoPrimitive interface {
	string | int | bool
}

// ctyValueToGo converts a non-null cty.Value to the requested Go type.
func ctyValueToGo[T ctyGoPrimitive](v cty.Value) (T, error) {
	var zero T
	switch any(zero).(type) {
	case string:
		s := v.AsString()
		return any(s).(T), nil
	case int:
		bf := v.AsBigFloat()
		i, _ := bf.Int64()
		return any(int(i)).(T), nil
	case bool:
		return any(v.True()).(T), nil
	default:
		return zero, fmt.Errorf("ctyValueToGo: unsupported type %T", zero)
	}
}

func ctyValToSliceString(valueElems []cty.Value) []string {
	elems := make([]string, len(valueElems))
	for i, v := range valueElems {
		elems[i] = v.AsString()
	}
	return elems
}

// ImportName parses the resource ID into the appropriate identifier type and sets the matching schema fields.
// context.Context is unused but required to satisfy schema.StateContextFunc from the Terraform SDK.
func ImportName[T sdk.AccountObjectIdentifier | sdk.DatabaseObjectIdentifier | sdk.SchemaObjectIdentifier | sdk.AccountIdentifier](_ context.Context, d *schema.ResourceData, meta any) ([]*schema.ResourceData, error) {
	switch any(new(T)).(type) {
	case *sdk.AccountObjectIdentifier:
		id, err := sdk.ParseAccountObjectIdentifier(d.Id())
		if err != nil {
			return nil, err
		}

		if err := d.Set("name", id.Name()); err != nil {
			return nil, err
		}
	case *sdk.DatabaseObjectIdentifier:
		id, err := sdk.ParseDatabaseObjectIdentifier(d.Id())
		if err != nil {
			return nil, err
		}

		if err := d.Set("name", id.Name()); err != nil {
			return nil, err
		}

		if err := d.Set("database", id.DatabaseName()); err != nil {
			return nil, err
		}
	case *sdk.SchemaObjectIdentifier:
		id, err := sdk.ParseSchemaObjectIdentifier(d.Id())
		if err != nil {
			return nil, err
		}

		if err := d.Set("name", id.Name()); err != nil {
			return nil, err
		}

		if err := d.Set("database", id.DatabaseName()); err != nil {
			return nil, err
		}

		if err := d.Set("schema", id.SchemaName()); err != nil {
			return nil, err
		}
	case *sdk.AccountIdentifier:
		id, err := sdk.ParseAccountIdentifier(d.Id())
		if err != nil {
			return nil, err
		}

		if err := d.Set("name", id.AccountName()); err != nil {
			return nil, err
		}
	}

	return []*schema.ResourceData{d}, nil
}

func TrackingImportWrapper(resourceName resources.Resource, importImplementation schema.StateContextFunc) schema.StateContextFunc {
	return func(ctx context.Context, d *schema.ResourceData, meta any) (result []*schema.ResourceData, err error) {
		// Import still has its own wrapper because it returns an error instead of diagnostics.
		ctx, finish := trackResourceOp(ctx, resourceName, tracking.ImportOperation)
		defer func() {
			var diags diag.Diagnostics
			if err != nil {
				diags = diag.FromErr(err)
			}
			finish(meta, diags, recover())
		}()
		// The import ID is captured before the implementation runs, as it may overwrite it.
		importId := d.Id()
		result, err = importImplementation(ctx, d, meta)
		if err != nil {
			// Terraform does not attach the resource address to import errors, so we add the resource name and ID here.
			err = fmt.Errorf("failed to import %s with id %q: %w", resourceName, importId, err)
		}
		return result, err
	}
}

func TrackingCreateWrapper(resourceName resources.Resource, createImplementation schema.CreateContextFunc) schema.CreateContextFunc {
	return trackingDiagWrapper(resourceName, tracking.CreateOperation, createImplementation)
}

func TrackingReadWrapper(resourceName resources.Resource, readImplementation schema.ReadContextFunc) schema.ReadContextFunc {
	return trackingDiagWrapper(resourceName, tracking.ReadOperation, readImplementation)
}

func TrackingUpdateWrapper(resourceName resources.Resource, updateImplementation schema.UpdateContextFunc) schema.UpdateContextFunc {
	return trackingDiagWrapper(resourceName, tracking.UpdateOperation, updateImplementation)
}

func TrackingDeleteWrapper(resourceName resources.Resource, deleteImplementation schema.DeleteContextFunc) schema.DeleteContextFunc {
	return trackingDiagWrapper(resourceName, tracking.DeleteOperation, deleteImplementation)
}

// trackingDiagWrapper wraps a resource operation with tracking and diagnostics.
func trackingDiagWrapper(resourceName resources.Resource, operation tracking.Operation, impl func(context.Context, *schema.ResourceData, any) diag.Diagnostics) func(context.Context, *schema.ResourceData, any) diag.Diagnostics {
	return func(ctx context.Context, d *schema.ResourceData, meta any) (diags diag.Diagnostics) {
		ctx, finish := trackResourceOp(ctx, resourceName, operation)
		defer func() {
			finish(meta, diags, recover())
		}()
		diags = impl(ctx, d, meta)
		return diags
	}
}

func trackResourceOp(ctx context.Context, resourceName resources.Resource, operation tracking.Operation) (context.Context, func(any, diag.Diagnostics, any)) {
	start := time.Now()
	ctx = tracking.NewContext(ctx, tracking.NewVersionedResourceMetadata(resourceName, operation))
	return ctx, func(meta any, diags diag.Diagnostics, recovered any) {
		telemetry.EmitResourceOp(ctx, meta, resourceName, operation, time.Since(start), diags, recovered)
		// Tracking does not change the provider behavior, so we can still panic if the implementation panics.
		if recovered != nil {
			panic(recovered)
		}
	}
}

func TrackingCustomDiffWrapper(resourceName resources.Resource, customdiffImplementation schema.CustomizeDiffFunc) schema.CustomizeDiffFunc {
	return func(ctx context.Context, diff *schema.ResourceDiff, meta any) error {
		ctx = tracking.NewContext(ctx, tracking.NewVersionedResourceMetadata(resourceName, tracking.CustomDiffOperation))
		return customdiffImplementation(ctx, diff, meta)
	}
}

func ensureResourceIsEnabled(featureRaw string, meta any) error {
	enabled := meta.(*provider.Context).EnabledFeatures
	feature, err := previewfeatures.StringToFeature(featureRaw)
	if err != nil {
		return err
	}
	if err := previewfeatures.EnsurePreviewFeatureEnabled(feature, enabled); err != nil {
		return err
	}
	return nil
}

func PreviewFeatureCreateContextWrapper(featureRaw string, createFunc schema.CreateContextFunc) schema.CreateContextFunc {
	return func(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
		if err := ensureResourceIsEnabled(featureRaw, meta); err != nil {
			return diag.FromErr(err)
		}
		return createFunc(ctx, d, meta)
	}
}

func PreviewFeatureReadContextWrapper(featureRaw string, readFunc schema.ReadContextFunc) schema.ReadContextFunc {
	return func(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
		if err := ensureResourceIsEnabled(featureRaw, meta); err != nil {
			return diag.FromErr(err)
		}
		return readFunc(ctx, d, meta)
	}
}

func PreviewFeatureUpdateContextWrapper(featureRaw string, updateFunc schema.UpdateContextFunc) schema.UpdateContextFunc {
	return func(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
		if err := ensureResourceIsEnabled(featureRaw, meta); err != nil {
			return diag.FromErr(err)
		}
		return updateFunc(ctx, d, meta)
	}
}

func PreviewFeatureDeleteContextWrapper(featureRaw string, deleteFunc schema.DeleteContextFunc) schema.DeleteContextFunc {
	return func(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
		if err := ensureResourceIsEnabled(featureRaw, meta); err != nil {
			return diag.FromErr(err)
		}
		return deleteFunc(ctx, d, meta)
	}
}

const (
	defaultCreateTimeout = 20 * time.Minute
	defaultReadTimeout   = 20 * time.Minute
	defaultUpdateTimeout = 20 * time.Minute
	defaultDeleteTimeout = 20 * time.Minute
)

var defaultTimeouts = &schema.ResourceTimeout{
	Create: schema.DefaultTimeout(defaultCreateTimeout),
	Read:   schema.DefaultTimeout(defaultReadTimeout),
	Update: schema.DefaultTimeout(defaultUpdateTimeout),
	Delete: schema.DefaultTimeout(defaultDeleteTimeout),
}
