package resources

import (
	"context"
	"fmt"
	"log"
	"strings"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/helpers"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/collections"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/provider"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/provider/experimentalfeatures"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// handleTwoLevelHierarchyRename handles the full 2-level hierarchy rename/move
// for a database-level object (database → object).
// OR is the return type of objectShowByIDFn.
func handleTwoLevelHierarchyRename[OR any](
	ctx context.Context,
	d *schema.ResourceData,
	client *sdk.Client,
	id *sdk.DatabaseObjectIdentifier,
	objectRenameFn func(sdk.DatabaseObjectIdentifier, sdk.DatabaseObjectIdentifier) func() error,
	objectShowByIDFn func(context.Context, sdk.DatabaseObjectIdentifier) (OR, error),
	encodeIdFn func(sdk.DatabaseObjectIdentifier) string,
	leafLevelName string,
) diag.Diagnostics {
	oldDatabaseNameRaw, newDatabaseNameRaw := d.GetChange("database")
	oldDatabaseName, newDatabaseName := oldDatabaseNameRaw.(string), newDatabaseNameRaw.(string)
	objectName := id.Name()

	oldDatabaseId := sdk.NewAccountObjectIdentifier(oldDatabaseName)
	newDatabaseId := sdk.NewAccountObjectIdentifier(newDatabaseName)
	oldObjectId := sdk.NewDatabaseObjectIdentifier(oldDatabaseName, objectName)
	newObjectId := sdk.NewDatabaseObjectIdentifier(newDatabaseName, objectName)

	renameObj := func(description string) {
		handleHierarchyRenameIdUpdate(d,
			func() string { return encodeIdFn(newObjectId) },
			description)
	}

	moveObj := func(currentId sdk.DatabaseObjectIdentifier, description string) diag.Diagnostics {
		return handleHierarchyMove(d,
			func() string { return encodeIdFn(newObjectId) },
			currentId, newObjectId,
			objectRenameFn,
			description)
	}

	if diags := handleOneParentChangeRename(ctx, d, client.Databases.ShowByID, objectShowByIDFn, newDatabaseId, oldDatabaseId, newObjectId, oldObjectId, *id, renameObj, moveObj, "database", leafLevelName, leafLevelName); diags != nil {
		return diags
	}

	*id = newObjectId
	return nil
}

// handleThreeLevelHierarchyRenameIfEnabled runs handleThreeLevelHierarchyRename when the HIERARCHY_RENAMES
// experiment is enabled and database or schema changed; otherwise it does nothing.
// OR is the return type of objectShowByIDFn.
func handleThreeLevelHierarchyRenameIfEnabled[OR any](
	ctx context.Context,
	d *schema.ResourceData,
	meta any,
	id *sdk.SchemaObjectIdentifier,
	objectRenameFn func(currentId, targetId sdk.SchemaObjectIdentifier) error,
	objectShowByIDFn func(context.Context, sdk.SchemaObjectIdentifier) (OR, error),
	objectType sdk.ObjectType,
) diag.Diagnostics {
	return handleThreeLevelHierarchyRenameIfEnabledWithEncoding(
		ctx, d, meta, id,
		objectRenameFn,
		objectShowByIDFn,
		helpers.EncodeResourceIdentifier[sdk.SchemaObjectIdentifier],
		objectType,
	)
}

// handleThreeLevelHierarchyRenameIfEnabledWithEncoding is handleThreeLevelHierarchyRenameIfEnabled for an object
// that stores its resource id in another format than helpers.EncodeResourceIdentifier.
func handleThreeLevelHierarchyRenameIfEnabledWithEncoding[OR any](
	ctx context.Context,
	d *schema.ResourceData,
	meta any,
	id *sdk.SchemaObjectIdentifier,
	objectRenameFn func(currentId, targetId sdk.SchemaObjectIdentifier) error,
	objectShowByIDFn func(context.Context, sdk.SchemaObjectIdentifier) (OR, error),
	encodeIdFn func(...sdk.SchemaObjectIdentifier) string,
	objectType sdk.ObjectType,
) diag.Diagnostics {
	providerCtx := meta.(*provider.Context)
	if !providerCtx.Experiments.IsEnabled(experimentalfeatures.HierarchyRenames) || (!d.HasChange("database") && !d.HasChange("schema")) {
		return nil
	}
	return handleThreeLevelHierarchyRename(
		ctx, d, providerCtx.Client, id,
		func(currentId, targetId sdk.SchemaObjectIdentifier) func() error {
			return func() error { return objectRenameFn(currentId, targetId) }
		},
		objectShowByIDFn,
		encodeIdFn,
		objectType,
	)
}

// handleThreeLevelHierarchyRename handles the full 3-level hierarchy rename/move
// for a schema-level object (database → schema → object).
// OR is the return type of objectShowByIDFn.
func handleThreeLevelHierarchyRename[OR any](
	ctx context.Context,
	d *schema.ResourceData,
	client *sdk.Client,
	id *sdk.SchemaObjectIdentifier,
	objectRenameFn func(sdk.SchemaObjectIdentifier, sdk.SchemaObjectIdentifier) func() error,
	objectShowByIDFn func(context.Context, sdk.SchemaObjectIdentifier) (OR, error),
	encodeIdFn func(...sdk.SchemaObjectIdentifier) string,
	objectType sdk.ObjectType,
) diag.Diagnostics {
	oldDatabaseNameRaw, newDatabaseNameRaw := d.GetChange("database")
	oldDatabaseName, newDatabaseName := oldDatabaseNameRaw.(string), newDatabaseNameRaw.(string)
	oldSchemaNameRaw, newSchemaNameRaw := d.GetChange("schema")
	oldSchemaName, newSchemaName := oldSchemaNameRaw.(string), newSchemaNameRaw.(string)
	objectName := id.Name()

	databaseChanged := d.HasChange("database")
	schemaChanged := d.HasChange("schema")
	leafLevelName := strings.ToLower(string(objectType))

	oldDatabaseId := sdk.NewAccountObjectIdentifier(oldDatabaseName)
	newDatabaseId := sdk.NewAccountObjectIdentifier(newDatabaseName)
	oldSchemaId := sdk.NewDatabaseObjectIdentifierInDatabase(oldDatabaseId, oldSchemaName)
	newSchemaId := sdk.NewDatabaseObjectIdentifierInDatabase(newDatabaseId, newSchemaName)
	oldObjectId := sdk.NewSchemaObjectIdentifierInSchema(oldSchemaId, objectName)
	newObjectId := sdk.NewSchemaObjectIdentifierInSchema(newSchemaId, objectName)

	renameObj := func(description string) {
		handleHierarchyRenameIdUpdate(d,
			func() string { return encodeIdFn(newObjectId) },
			description)
	}

	moveObj := func(currentId sdk.SchemaObjectIdentifier, description string) diag.Diagnostics {
		return handleHierarchyMove(d,
			func() string { return encodeIdFn(newObjectId) },
			currentId, newObjectId,
			objectRenameFn,
			description)
	}

	switch {
	case databaseChanged && !schemaChanged:
		if diags := handleOneParentChangeRename(ctx, d, client.Databases.ShowByID, client.Schemas.ShowByID, newDatabaseId, oldDatabaseId, newSchemaId, oldSchemaId, *id, renameObj, moveObj, "database", "schema", leafLevelName); diags != nil {
			return diags
		}

	case !databaseChanged && schemaChanged:
		if diags := handleOneParentChangeRename(ctx, d, client.Schemas.ShowByID, objectShowByIDFn, newSchemaId, oldSchemaId, newObjectId, oldObjectId, *id, renameObj, moveObj, "schema", leafLevelName, leafLevelName); diags != nil {
			return diags
		}

	default:
		if diags := handleBothParentsChangeRename(ctx, d, client, newDatabaseId, oldDatabaseId, oldSchemaName, newSchemaName, objectName, renameObj, moveObj, objectType); diags != nil {
			return diags
		}
	}

	*id = newObjectId
	return nil
}

// handleOneParentChangeRename handles the complete single-level rename/move detection.
// P is the parent identifier type, O is the probed object identifier type, M is the moved object type.
// PR and OR are the return types of the ShowByID functions.
func handleOneParentChangeRename[P, O, M sdk.ObjectIdentifier, PR, OR any](
	ctx context.Context,
	d *schema.ResourceData,
	parentShowByIDFn func(context.Context, P) (PR, error),
	objectShowByIDFn func(context.Context, O) (OR, error),
	newParentId, oldParentId P,
	targetObjectId, currentObjectId O,
	movedObjectId M,
	renameFn func(string),
	moveFn func(M, string) diag.Diagnostics,
	parentLevelName string,
	childLevelName string,
	leafLevelName string,
) diag.Diagnostics {
	_, errNewParent := parentShowByIDFn(ctx, newParentId)
	newParentExists := errNewParent == nil
	_, errOldParent := parentShowByIDFn(ctx, oldParentId)
	oldParentExists := errOldParent == nil
	_, errTargetObject := objectShowByIDFn(ctx, targetObjectId)
	objectAtTargetExists := errTargetObject == nil
	_, errCurrentObject := objectShowByIDFn(ctx, currentObjectId)
	objectAtSourceExists := errCurrentObject == nil

	capitalize := func(s string) string {
		if len(s) == 0 {
			return s
		}
		return strings.ToUpper(s[:1]) + s[1:]
	}

	isRenameOfTheGivenLevelInTheHierarchy := func(newParentExists, oldParentExists, objectAtTargetLocationExists bool) bool {
		return newParentExists && !oldParentExists && objectAtTargetLocationExists
	}

	isMoveToADifferentObjectOnTheGivenLevelInTheHierarchy := func(newParentExists, oldParentExists, objectAtSourceLocationExists bool) bool {
		return newParentExists && oldParentExists && objectAtSourceLocationExists
	}

	switch {
	case isRenameOfTheGivenLevelInTheHierarchy(newParentExists, oldParentExists, objectAtTargetExists):
		renameFn(fmt.Sprintf("%s was renamed for %s", capitalize(parentLevelName), leafLevelName))
		return nil
	case isMoveToADifferentObjectOnTheGivenLevelInTheHierarchy(newParentExists, oldParentExists, objectAtSourceExists):
		return moveFn(movedObjectId, fmt.Sprintf("Moving %s to different %s", leafLevelName, parentLevelName))
	default:
		d.Partial(true)
		return diag.FromErr(fmt.Errorf(
			"unknown rename use case: old %s %s (exists: %t), new %s %s (exists: %t), old %s %s (exists: %t), new %s %s (exists: %t). See https://registry.terraform.io/providers/snowflakedb/snowflake/latest/docs/guides/object_renaming_guide",
			parentLevelName, oldParentId.FullyQualifiedName(), oldParentExists,
			parentLevelName, newParentId.FullyQualifiedName(), newParentExists,
			childLevelName, currentObjectId.FullyQualifiedName(), objectAtSourceExists,
			childLevelName, targetObjectId.FullyQualifiedName(), objectAtTargetExists,
		))
	}
}

// handleBothParentsChangeRename handles the case where both database AND schema change
// for a schema-level object. It determines whether the database/schema were renamed
// or moved and acts accordingly.
func handleBothParentsChangeRename(
	ctx context.Context,
	d *schema.ResourceData,
	client *sdk.Client,
	newDatabaseId, oldDatabaseId sdk.AccountObjectIdentifier,
	oldSchemaName, newSchemaName string,
	objectName string,
	renameFn func(string),
	moveFn func(sdk.SchemaObjectIdentifier, string) diag.Diagnostics,
	objectType sdk.ObjectType,
) diag.Diagnostics {
	leafLevelName := strings.ToLower(string(objectType))
	oldDatabaseName := oldDatabaseId.Name()
	newDatabaseName := newDatabaseId.Name()

	// Probe databases
	_, errNewDb := client.Databases.ShowByID(ctx, newDatabaseId)
	newDatabaseExists := errNewDb == nil
	_, errOldDb := client.Databases.ShowByID(ctx, oldDatabaseId)
	oldDatabaseExists := errOldDb == nil

	// Probe schemas (4 combinations)
	newDbOldSchemaId := sdk.NewDatabaseObjectIdentifier(newDatabaseName, oldSchemaName)
	newDbNewSchemaId := sdk.NewDatabaseObjectIdentifier(newDatabaseName, newSchemaName)
	oldDbOldSchemaId := sdk.NewDatabaseObjectIdentifier(oldDatabaseName, oldSchemaName)
	oldDbNewSchemaId := sdk.NewDatabaseObjectIdentifier(oldDatabaseName, newSchemaName)

	_, errNewDbOldSchema := client.Schemas.ShowByID(ctx, newDbOldSchemaId)
	newDbOldSchemaExists := errNewDbOldSchema == nil
	_, errNewDbNewSchema := client.Schemas.ShowByID(ctx, newDbNewSchemaId)
	newDbNewSchemaExists := errNewDbNewSchema == nil
	_, errOldDbOldSchemaId := client.Schemas.ShowByID(ctx, oldDbOldSchemaId)
	oldDbOldSchemaExists := errOldDbOldSchemaId == nil
	_, errOldDbNewSchemaId := client.Schemas.ShowByID(ctx, oldDbNewSchemaId)
	oldDbNewSchemaExists := errOldDbNewSchemaId == nil

	switch {
	// Scenario 1: DB rename + Schema rename → just update ID
	case !oldDatabaseExists && newDatabaseExists && !newDbOldSchemaExists && newDbNewSchemaExists:
		renameFn(fmt.Sprintf("Database and schema were both renamed for %s", leafLevelName))
		return nil
	// Scenario 2: DB rename + Schema move → object is at (newDb, oldSchema)
	case !oldDatabaseExists && newDatabaseExists && newDbOldSchemaExists:
		currentId := sdk.NewSchemaObjectIdentifier(newDatabaseName, oldSchemaName, objectName)
		return moveFn(currentId, fmt.Sprintf("Database was renamed, moving %s to different schema", leafLevelName))
	// Scenario 3: DB move + Schema rename → object is at (oldDb, newSchema)
	case oldDatabaseExists && newDatabaseExists && !oldDbOldSchemaExists && oldDbNewSchemaExists:
		currentId := sdk.NewSchemaObjectIdentifier(oldDatabaseName, newSchemaName, objectName)
		return moveFn(currentId, fmt.Sprintf("Schema was renamed, moving %s to different database", leafLevelName))
	// Scenario 4: DB move + Schema move → object is at (oldDb, oldSchema)
	case oldDatabaseExists && newDatabaseExists && oldDbOldSchemaExists:
		currentId := sdk.NewSchemaObjectIdentifier(oldDatabaseName, oldSchemaName, objectName)
		return moveFn(currentId, fmt.Sprintf("Moving %s to different database and schema", leafLevelName))
	default:
		d.Partial(true)
		return diag.FromErr(fmt.Errorf(
			"unknown rename use case: old database %s (exists: %t), new database %s (exists: %t), schema %s (exists: %t), schema %s (exists: %t), schema %s (exists: %t), schema %s (exists: %t). See https://registry.terraform.io/providers/snowflakedb/snowflake/latest/docs/guides/object_renaming_guide",
			oldDatabaseId.FullyQualifiedName(), oldDatabaseExists,
			newDatabaseId.FullyQualifiedName(), newDatabaseExists,
			newDbOldSchemaId.FullyQualifiedName(), newDbOldSchemaExists,
			newDbNewSchemaId.FullyQualifiedName(), newDbNewSchemaExists,
			oldDbOldSchemaId.FullyQualifiedName(), oldDbOldSchemaExists,
			oldDbNewSchemaId.FullyQualifiedName(), oldDbNewSchemaExists,
		))
	}
}

// handleHierarchyRenameIdUpdate handles the "rename" case: a parent was renamed,
// so only the Terraform state ID needs updating (no Snowflake ALTER needed).
func handleHierarchyRenameIdUpdate(d *schema.ResourceData, encodeIdFn func() string, caseDescription string) {
	log.Printf("[DEBUG] %s - no Snowflake modification needed, updating the id...", caseDescription)
	d.SetId(encodeIdFn())
}

// handleHierarchyMove handles the "move" case: performs the ALTER to move the object
// to its new location and updates the Terraform state ID.
func handleHierarchyMove[T sdk.ObjectIdentifier](d *schema.ResourceData, encodeIdFn func() string, currentId, targetId T, renameFn func(T, T) func() error, caseDescription string) diag.Diagnostics {
	log.Printf("[DEBUG] %s - executing ALTER RENAME TO from %s to %s...", caseDescription, currentId.FullyQualifiedName(), targetId.FullyQualifiedName())
	if err := renameFn(currentId, targetId)(); err != nil {
		d.Partial(true)
		return diag.FromErr(fmt.Errorf("failed to move from %s to %s: %w", currentId.FullyQualifiedName(), targetId.FullyQualifiedName(), err))
	}
	d.SetId(encodeIdFn())
	return nil
}

// handleThreeLevelHierarchyRenameWithArgumentsIfEnabled is handleThreeLevelHierarchyRenameIfEnabled for an object that is
// identified by its name and the types of its arguments, such as a procedure. The arguments never change with the
// hierarchy, so the identifiers of the rename are built from the name and the parents, and keep the argument types of id.
func handleThreeLevelHierarchyRenameWithArgumentsIfEnabled[OR any](
	ctx context.Context,
	d *schema.ResourceData,
	meta any,
	id *sdk.SchemaObjectIdentifierWithArguments,
	objectRenameFn func(currentId, targetId sdk.SchemaObjectIdentifierWithArguments) error,
	objectShowByIDFn func(context.Context, sdk.SchemaObjectIdentifierWithArguments) (OR, error),
	objectType sdk.ObjectType,
) diag.Diagnostics {
	argumentDataTypes := id.ArgumentDataTypes()
	withArguments := func(objectId sdk.SchemaObjectIdentifier) sdk.SchemaObjectIdentifierWithArguments {
		return sdk.NewSchemaObjectIdentifierWithArgumentsInSchema(objectId.SchemaId(), objectId.Name(), argumentDataTypes...)
	}
	objectId := id.SchemaObjectId()
	diags := handleThreeLevelHierarchyRenameIfEnabledWithEncoding(
		ctx, d, meta, &objectId,
		func(currentId, targetId sdk.SchemaObjectIdentifier) error {
			return objectRenameFn(withArguments(currentId), withArguments(targetId))
		},
		func(ctx context.Context, objectId sdk.SchemaObjectIdentifier) (OR, error) {
			return objectShowByIDFn(ctx, withArguments(objectId))
		},
		func(objectIds ...sdk.SchemaObjectIdentifier) string {
			return helpers.EncodeResourceIdentifier(collections.Map(objectIds, withArguments)...)
		},
		objectType,
	)
	if diags == nil {
		*id = withArguments(objectId)
	}
	return diags
}
