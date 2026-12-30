# Single Source of Truth (ssot)

Single source of truth for Snowflake object definitions. You describe an object once (its fields, SQL clauses, SHOW and
DESCRIBE columns, parameters), and the code generators produce the SDK, the Terraform resource and data source, the
`show_output` / `describe_output` schemas, and the test helpers from that one description.

## How it works

- Types live in this package. Object definitions live in [defs](defs) and are registered in [`defs.All()`](defs/all.go).
- A definition says what the object *is*. It mirrors neither the SDK nor Terraform, so each generator translates it
  into its own world.
- Generators are opt-in per object. An object lists the generators it uses, so objects can be moved to ssot one
  generator at a time. You can enable additional generators in subsequent steps.
- Generated files (`*_gen.go`) are never edited by hand. Custom behavior goes into the matching `*_ext.go` files, through
  hooks that a definition switches between generated code, an ext function, or nothing.
- This package must not import `pkg/sdk` or any package with real logic. Generators import ssot, not the other way
  around.

## Usage

1. Add `defs/<plural_snake_case>_def.go` and register the object in `All()`. Registration validates the definition.
2. Turn on one generator at a time (SDK, schemas, resource, test helpers, data source) and run its
   `make generate-<target>`.
3. Write the `*_ext.go` code the generated files call.

The step order and what each step needs are in [Adding a new entity](#adding-a-new-entity). The most common settings of
a definition are in the [Reference](#reference) below. For examples, look at an existing definition in [defs](defs) of a
similar object.

## TODO

- Make every generator default to ssot and `All()` once the definitions cover all objects. Today each generator still
  has its own input for objects that are not in ssot.
- Move parameters into `Attributes`. They are still joined from the parameter catalog.
- Generate the remaining resource hooks (`BeforeCreate`, `BeforeAlter`, `AfterAlter`) instead of leaving them as ext
  calls.
- Generate more DESCRIBE column parsers (list of enums, single enum, empty-string-as-null) that are hand-written now.
- Reduce the custom code in the ext files.

## Limitations

- The SDK and the resource never use `CREATE OR ALTER`, and resources never use `IF NOT EXISTS`.
- Paired struct field names cannot be overridden, so a migrated object may get slightly different SDK field names.
- Nested blocks are skipped by the generated update unless an update mapping handles them as one value.
- Set and list columns are left out of the `show_output` recompute, so such a value can be stale until the next refresh.

## Reference

The most common settings of a definition and what they do. For the full list, read the types and their comments:
[object.go](object.go), [attribute.go](attribute.go), [sql_clause.go](sql_clause.go), [generators.go](generators.go),
[resource_hooks.go](resource_hooks.go), [datasource_hooks.go](datasource_hooks.go), [validation.go](validation.go).

### Shape of a definition

A definition is one `ssot.Object` in [defs](defs), registered in [`All()`](defs/all.go). Fields are usually declared once
as `<Object>Attrs` and then referenced from `Attributes`, `Create`, `Alter`, `Show`, and `Describe`, so a field is
written in one place.

```go
var Alert = ssot.Object{
    Name:       "Alert",
    NamePlural: "Alerts",
    IdType:     "SchemaObjectIdentifier",
    Attributes: []ssot.Attribute{AlertAttrs.Comment, AlertAttrs.Warehouse /* ... */},
    Create:     ssot.CreateSpec{Clauses: []*ssot.Attribute{&AlertAttrs.Warehouse, &AlertAttrs.Comment /* ... */}},
    Alter: ssot.AlterSpec{Clauses: []ssot.AlterClause{
        ssot.AlterSet(&AlertAttrs.Warehouse, &AlertAttrs.Comment),
        ssot.AlterUnset(&AlertAttrs.Warehouse, &AlertAttrs.Comment),
    }},
    Show: ssot.OutputSpec{Columns: []*ssot.Attribute{&AlertAttrs.Name, &AlertAttrs.Comment /* ... */}},
    Generators: []ssot.GeneratorOption{
        ssot.WithAllGenerators(),
        ssot.WithSdk(ssot.SdkDefineFromSsot(), ssot.SdkCreate(), ssot.SdkShow()),
    },
}
```

Registering the object in `All()` runs `ValidateObject`, which panics on an invalid definition.

### Object

| Field | What it does |
|---|---|
| `Name`, `NamePlural` | The object name (`Alert`) and its plural (`Alerts`). |
| `IdType` | The identifier type without the `sdk.` prefix: `AccountObjectIdentifier`, `DatabaseObjectIdentifier`, `SchemaObjectIdentifier`, or `SchemaObjectIdentifierWithArguments` for an overloadable object (procedures, functions). It decides the identity fields of the resource. With `SchemaObjectIdentifierWithArguments`, ALTER, DROP, DESCRIBE, and ShowByID take the id with its argument types, while the CREATE name and `RENAME TO` take a `SchemaObjectIdentifier` (`Object.NameIdType()`): CREATE lists the arguments in its own clauses, and a rename keeps them. The resource and test-helper generators do not support it yet. |
| `Attributes` | The settable fields, in CREATE/ALTER order. This is also the resource schema. |
| `ComputedAttributes` | Read-only resource fields, such as a SHOW column exposed on the resource. They are not part of CREATE or ALTER. |
| `Create` | The CREATE statement: `KeywordsBefore` (words after `OR REPLACE`) and `Clauses` (the SQL fields in order). |
| `Alter` | The ALTER statement: `AlterSet`, `AlterUnset`, `AlterRenameTo`, `AlterSwapWith`, and keyword clauses, in order. |
| `Show`, `Describe` | The output columns in Snowflake order. Membership in `Columns` is the only definition of what SHOW and DESCRIBE return. |
| `DescribeRows` | Raw row shape for property-list DESCRIBE (`property`, `property_type`, …); `Describe.Columns` models the parsed `<Name>Details` struct. |
| `Validations` | Rules over optional top-level attributes: `ExactlyOneOf`, `AtLeastOneOf`, `Conflicting`. |
| `Generators` | Which generators run for this object. See [Generators](#generators). |
| `ResourceHooks`, `DataSourceHooks` | Per-step overrides of the generated resource and data source. See [Resource hooks](#resource-hooks) and [Data source generator](#data-source-generator). |
| `ImportPermissiveModeInExt` | The import ext writes attributes that depend on `IMPORT_PERMISSIVE_MODE` (sets, blocks, derived values), so the resource supports the experiment although the generated import writes none. A resource is listed as supporting it when its generated import writes an attribute with a Snowflake default, or when this flag is set. `make generate-docs-additional-files` builds the list in the experiment documentation from this. |
| `SupportsRenameTo` | The object can be renamed, including a move to another database or schema. Without it, `name`, `database`, and `schema` are ForceNew together. Set it when the ALTER has `AlterRenameTo()`. |
| `DerivedAttributes` | Resource attributes that SHOW does not return by name, each computed from one SHOW column by a function of package resources (`Mapping`, `func(column string) <bool or string>`). An attribute with a Snowflake default (a bool) gets the generated import, the external changes and the show diff suppressor from it. An attribute without one, including a fixed one such as `notification_provider`, is written by `SetConfigFields` on every read. A SHOW column of the object must exist: an object without modelled SHOW columns, or an attribute built from several columns, keeps its ext. |
| `SuspendForAlter` | Suspends the object during ALTER and resumes it afterward. Pairs with `SdkSuspendIfStarted()` and `WithSuspendForAlter(Generated())`. |
| `CustomOperations`, `CustomInterfaceMethods` | Extra SDK SQL operations (beyond CREATE/ALTER) and hand-written interface methods. Enabled by `SdkCustomOperations()` and `SdkCustomInterfaceMethods()`. |
| `PreviewFeature` | Marks a preview resource and data source. |
| `Constructor` (a resource hook) | `Generated()` emits the resource constructor values (description and the create, read, update, delete, and import contexts) that otherwise live in the object's `*_ext.go`. See [Resource hooks](#resource-hooks). |
| `Variant`, `BaseVariant` | One object with several roles, each with its own CREATE or ALTER (warehouses are the reference). Each role is its own `ssot.Object` that points to the base. |

### Attribute

An `Attribute` is one field. The most common settings:

| Field | What it does |
|---|---|
| `Name` | The snake_case Terraform and SQL field name. |
| `Type` | Type of this attribute (`Attr*` constants in [attribute.go](attribute.go)). |
| `Description` | The schema description. |
| `Required`, `ForceNew`, `Sensitive`, `Deprecated` | The matching Terraform schema settings. `Deprecated` is the message. |
| `CreateOnly` | Settable on CREATE only, so it is left out of update. |
| `Computed` | Computed-only in the schema, without `Optional`. |
| `FixedValue` | The constant the resource always sends, such as `ADAPTIVE` for `warehouse_type`. The schema field is computed, it is never copied from the configuration, and a different value in SHOW recreates the resource. A fixed attribute that SHOW reports is written by the generated `SetConfigFields`; one that only DESCRIBE reports is written by the generated describe step. The generated import rejects an object of another type with a guard on it (see [Import and external changes](#import-and-external-changes)), unless the attribute has an `UpdateMapping`: the resource converts other types in place, as the adaptive warehouse does. |
| `HasSnowflakeDefault` | An optional attribute for which Snowflake reports a value when the configuration omits it. It decides how the attribute is read: with it, Read copies the value from the configuration, compares it with SHOW or DESCRIBE as an external change, and ignores a change to the current Snowflake value; the generated import writes it. Without it, Read writes the value straight from SHOW (or DESCRIBE), so an unset string is stored as `""`. Leave it unset when the omitted value is empty. A `Required` attribute cannot set it. |
| `Min`, `Max` | Inclusive bounds. An int bounds its value, a list or set bounds its number of items. |
| `Enum`, `IdentifierType` | The enum type of an `AttrEnum` and the identifier type of an `AttrIdentifier`. |
| `NativeBool` | Keeps an optional bool as a Terraform bool. Without it, an optional bool is a boolean string (`"true"`, `"false"`, `"default"`). |
| `Elem` | The element of a list or set. |
| `Children` | The fields of an `AttrObject`, which is one nested block. |
| `SdkString` | `AttrObject` that is a single nested block in Terraform and one string in SQL, SHOW, and DESCRIBE (ext code converts between them). A `Required` one is a create constructor argument and needs `CreateMapping: ssot.AttributeMappedValueCreate(mapper)`, where `mapper(blocks []any) (string, error)` builds the string. Model builders take its Go type from `ssot.ModelRequestType`. |
| `CreateSql`, `SetSql`, `UnsetSql` | The SQL clause for CREATE, ALTER SET, and ALTER UNSET. See [SQL clauses](#sql-clauses). |
| `SetSql` with `Required()` | Snowflake rejects a SET without the attribute, such as `ACTIVE` of the multi-queue notification integration. A string only, in the main group of the only SET group. The SDK SET struct holds it as a value and its request constructor takes it. The generated update sends it with every SET, and sends the SET when it changed. |
| `SqlOnly` | The attribute is only in the SQL, not in the schema, resource, model, or assertions. |
| `SkipCreate`, `SkipUpdate` | Leave the field out of the generated create or update. Ext code handles it. |
| `CreateMapping`, `UpdateMapping` | Override the helper that the generator deduces to send the value on create or update. Leave unset unless the deduced one is wrong. A list or set of enums needs no mapper: the generated code passes `enumFromAny(sdk.To<Enum>)`. |
| `ShowValueAdjusted` | The SHOW value is adjusted before it is stored in state, such as the allowed accounts of a failover group, where Snowflake adds the source account, or `read_only`, where NULL is stored as false. The generated `SetConfigFields` leaves the attribute out and the `AfterSetConfigFields` ext writes it, so the object needs that hook. The attribute must be a SHOW column without `HasSnowflakeDefault`. |
| `DiffSuppress` | Explicit diff suppression on top of the inferred one. An attribute with `HasSnowflakeDefault` gets the suppressor that ignores a change to the current value in `show_output` (or in `describe_output` for a describe-only attribute) without it. |
| `Readonly` | A SHOW or DESCRIBE column that is not writable. It must not be in `Attributes`. |
| `ShowName`, `OutputSchemaKey` | `ShowName` sets the SHOW/DESCRIBE column name when it differs from `Name`. `OutputSchemaKey` overrides the `show_output`/`describe_output` key when it differs from the snake_case Go field name (e.g. `is_nullable` for `null?`). |
| `ShowString`, `DescribeString`, `ShowEnum`, `DescribeEnum` | Override the SHOW or DESCRIBE column type/enum while keeping `Type` and `Enum` on the resource. |
| `OptionalInShow` | The SHOW/DESCRIBE field in the SDK is a pointer. |
| `OptionalInDb` | The database row is nullable (`sql.NullString`, ...). |
| `StoredAsText` | A bool that the database returns as text (`Y`/`N`). Use `BoolTrueValue` for the true text. |
| `SkipInSchema` | Leave the SHOW/DESCRIBE column out of the generated `show_output` / `describe_output` schema. |

Leave a field unset when omitting it already gives the same result (a zero `CreateSql` uses the type default, `ShowName`
equal to `Name`, and so on). `Test_DefinitionsOmitDefaultAttributeValues` fails when a definition restates a default.

#### Lists and nested objects

- **List or set of scalars:** `Type: AttrList` or `AttrSet`, with `Elem` set to the element attribute. By default the
  SDK field is a slice of the element type in parentheses: `[]string` or `[]<Enum>` with each item in single quotes, or
  a slice of the identifier type. There is no per-item wrapper struct. For an unquoted list of enums, pass
  `ssot.ListParameter(<Enum>.Name, ssot.NoQuotes())` or another explicit clause.
- **Single nested block:** `Type: AttrObject` with `Children`. Terraform sees a list of at most one object.
- **List or set of objects:** `Type: AttrList` or `AttrSet`, with `Elem: ssot.ObjectElem(children)`.
- **Wrapped string:** A string whose SQL has fixed text around the value uses `ssot.WrapString(ssot.SQLBefore(field, sql), ssot.SQLAfter(field, sql))` (a keyword only in front stays `ssot.PlainParameter`).

`Required`, `Min`, `Max`, and `Description` stay on the list attribute. `Elem` carries the fields of each element.
[external_volume_def.go](defs/external_volume_def.go) is the reference for a list of objects with variants and nested
structs.

#### Validations

`ssot.ExactlyOneOf(...)`, `ssot.AtLeastOneOf(...)`, and `ssot.Conflicting(...)` state which optional fields may or must
be set together. Put them on `Object.Validations` for top-level attributes, or on `Attribute.Validations` for the
children of an object. Each one becomes both an SDK validation and the matching Terraform `ExactlyOneOf`,
`AtLeastOneOf`, or `ConflictsWith`.

### SQL clauses

`CreateSql`, `SetSql`, and `UnsetSql` describe how an attribute is written in a statement. A zero value uses the default
for the attribute type (and a bool keyword for `UnsetSql`), so most attributes set none of them. When the SQL differs
from the default, pass options to `ssot.Clause(...)` (which overlays the type default, e.g.
`ssot.Clause(ssot.Sql("TEXT"))`) or use an explicit constructor:

**Constructors** (produce a `SqlClause`):

| Constructor | What it builds |
|---|---|
| `ssot.Clause(opts...)` | The attribute's type default with options overlaid. |
| `ssot.StringParameter(opts...)`, `ssot.PlainParameter(opts...)`, `ssot.BoolKeyword(opts...)` | Parameter or bare-keyword clauses overriding the type default. `ssot.StringParameter(ssot.Sql("AS"), ssot.NoEquals(), ssot.DoubleDollarQuotes())` writes `AS $$value$$`, with no space after the opening `$$`. |
| `ssot.IdentifierKeyword(idType, opts...)` | An identifier value. |
| `ssot.StaticSQL(field, sql)` | Fixed SQL text, such as `WAREHOUSE_TYPE = 'ADAPTIVE'`, used with `SqlOnly`. |
| `ssot.ObjectParameter(opts...)`, `ssot.ListOfObjects(opts...)` | A nested struct (such as `REST_CONFIG = (...)`) or a list of nested structs. |
| `ssot.WrapString(opts...)` | A string wrapped in `SQLBefore` / `SQLAfter` static SQL. |

**Options** (passed to `ssot.Clause(...)` or a constructor):

| Option | What it changes |
|---|---|
| `ssot.Sql("TEXT")` | The SQL keyword before the value (empty defaults to uppercase `Name`, or omits the prefix when `FieldName` is set on a value keyword / list). |
| `ssot.Equals()`, `ssot.NoEquals()` | Adds or removes `=` between the keyword and the value. |
| `ssot.Parentheses()` | Wraps the value in parentheses. |
| `ssot.Required()` | Marks the SDK field required. |
| `ssot.FieldName("Name")` | Overrides the Go field name on the SDK request. |
| `ssot.Reverse()` | Prints a list parameter's values before its SQL text (e.g. `ADD id TO ALLOWED_DATABASES`). |

### ALTER

`Alter.Clauses` lists the ALTER pieces in order. The ones used most:

- `ssot.AlterSet(attrs...)` and `ssot.AlterUnset(attrs...)` take the attributes of the SET and UNSET blocks, plus
  `ssot.Parameters` to spread the object's parameters.
- When Snowflake rejects some attributes in one statement, enclose every attribute of the block in
  `ssot.AlterGroup(name, attrs...)` (do not mix bare attributes and groups in one call). Each group is sent as its own
  statement, and the SDK rejects two groups set in one request. `ssot.MainAlterGroup` is the main group (its ext
  request fields are `set` / `unset`, and it also receives parameters); a named group `<Name>` gets `set<Name>` /
  `unset<Name>`.
- `ssot.AlterKeywordFor(&attr, true, "RESUME")` links a `NativeBool` attribute to the ALTER keyword that applies it
  (used for suspend and resume).
- `ssot.AlterEnum(field, sql, enum)` is an enum value after the SQL text, unquoted and without equals, such as
  `EXECUTE AS OWNER`. The SDK field has the enum type. `ssot.AlterPlainText` is the same for a plain string.

An attribute updated in place must be in a SET block, and in the UNSET block when Snowflake can unset it. An attribute
that is only in SET is only ever set. A variant without its own `Alter` is updated through its base's `Alter`, so its
attributes can carry the `SetSql` and `UnsetSql` that the base sends.

### SHOW and DESCRIBE

`Show.Columns` and `Describe.Columns` list the output columns in Snowflake order. They are separate from `Attributes`
because outputs have more columns than settable fields, include CREATE-only values, and rename fields.

- Reuse the attribute that is also writable, so its description lives in one place.
- A base that is not a resource (`BaseVariant.NotResource`, such as `Procedure`) does not list the attributes that its
  SHOW and DESCRIBE columns reuse in `Attributes`: it has no resource fields to match them to.
- A column that is not writable is `Readonly` and is not in `Attributes`.
- Use `OptionalInShow` and `OptionalInDb` for columns that can be null.
- For a **property-list DESCRIBE** (rows of `property`, `property_type`, `property_value`, …), put the raw `Readonly`
  row columns in `DescribeRows` (which emits `<Name>Property`) and the typed fields in `Describe.Columns` (which emits
  `<Name>Details` when `SdkDescribeDetails(...)` is enabled, with `SdkDescribeDetailsParse(DescribeProperty*...)` and
  `SdkDescribeDetailsMethod()`).
- When SHOW does not return the identifier columns (SHOW DATABASE ROLES has no database column), add each as a
  `SdkShowPlainOnly` column and turn on `SdkShowByIDFromIdentifier()`. The generated `ShowByID` then copies them from
  the id onto the row it found, as `SdkDescribeDetailsFromIdentifier()` does for DESCRIBE. It needs an IN filter on
  `ShowByID`.
- Enabling `SdkShow()` or `SdkDescribe()` without columns panics (non-SDK generators skip objects without columns via
  selectors).
- Take the columns from the public documentation page. When the page does not list them, check the real output of the
  command and record the difference.

### Parameters

Object-level parameters come from the catalog in [defs/parameters.go](defs/parameters.go), selected by the object's
parameter level. `ssot.Parameters` in `Create` or `Alter` spreads them on that statement. `ResourceParameters` limits
which of them become resource attributes. The parameter assertion generators automatically skip objects with no catalog
entries at `ParameterLevel()`, so `WithAllGenerators()` is safe for objects without parameters; when enabling generators
individually, only add `WithObjectParametersAssert()` / `WithResourceParametersAssert()` for objects that have
parameters. A base object and its variants share one `SHOW PARAMETERS`, so `ShowParametersDetails` also takes the parameter
level of each variant.

### Generators

Each generator is a `With...()` option in `Object.Generators`. SHOW and DESCRIBE are settings of the same entry.

| Option | Generates | Make target |
|---|---|---|
| `WithSdk(...)` | SDK CREATE, ALTER, DROP, SHOW, DESCRIBE, and the paired structs | `generate-sdk` |
| `WithSchema(SchemaShow(), SchemaDescribe())` | `show_output` and `describe_output` schemas with mappers | `generate-show-output-schemas` |
| `WithResource()` | Resource lifecycle, schema, and parameters | `generate-resource` |
| `WithDataSource()` | Data source | `generate-datasource` |
| `WithModel()` | Resource config model builders | `generate-resource-model-builders` |
| `WithDataSourceModel()` | Data source config model builders | `generate-datasource-model-builders` |
| `WithResourceAssert()` | Resource assertions | `generate-resource-assertions` |
| `WithShowOutputAssert(...)` | `show_output` / `describe_output` assertions | `generate-resource-show-output-assertions` |
| `WithObjectAssert(...)` | Snowflake object assertions | `generate-snowflake-object-assertions` |
| `WithObjectParametersAssert()` | Snowflake object parameters assertions | `generate-snowflake-object-parameters-assertions` |
| `WithResourceParametersAssert()` | Resource parameters assertions | `generate-resource-parameters-assertions` |
| `WithParametersSchema()` | Schema of the `parameters` block and its mapper, in `pkg/schemas/parameterschemas` | `generate-parameter-schemas` |

- `WithAllGenerators(overrides...)` turns on every generator except `WithSdk`, then applies the overrides. A generator
  without input for the object (no parameters, no columns) is skipped automatically by its selector. `WithoutX()`
  options turn a generator off, for example `WithoutResource()` or `WithoutDataSource()` while migrating an object.
- `ResourceInAcceptanceProvider()` and `ResourceInProductionProvider()` on `WithResource`, and `DataSourceInAcceptanceProvider()` and
  `DataSourceInProductionProvider()` on `WithDataSource`, register the generated constructor. The lifecycle file
  (`pkg/resources/<snake>_gen.go`) and the data source file (`pkg/datasources/<plural_snake>_gen.go`) call
  `registerResource` or `registerDataSource` from `init`. The production provider merges the production maps into
  `getResources` and `getDataSources`. The acceptance provider merges the acceptance maps. Leaving the option unset
  generates the constructor and registers it in neither provider. `ValidateObject` rejects setting both targets.
  Every object that already generates a resource or a data source uses the production option, and `getResources` /
  `getDataSources` no longer list it. A variant base that is not a resource registers only its data source. A variant
  does not register a data source of its own. A resource or data source that is not generated is still registered by hand.
- Common `WithSdk` settings: `SdkCreate()`, `SdkAlter()`, `SdkDrop()`, `SdkShow()`, `SdkDescribe()` build the operation
  from the definition instead of the hand-written SDK definition. `SdkDefineFromSsot()` builds the whole interface from
  ssot and is only for a new object. An existing object replaces one operation at a time with the matching
  `FromObject` call.
- Regenerate one object with `SF_TF_GENERATOR_ARGS`:
  `make generate-<target> SF_TF_GENERATOR_ARGS='--filter-object-names=<Name>'`. Pass `SF_TF_GENERATOR_ARGS='-h'` to any
  generator target to see which name it filters on.

### Resource hooks

`Object.ResourceHooks` controls each step of the generated resource (create, show, describe, alter, drop, diff, and so
on) with `ssot.With<Step>(state)`. A hook has one of three states:

| State | Meaning |
|---|---|
| `ssot.Generated()` | The step comes from the template. |
| `ssot.ExtCall()` | The generated code calls a function that the object's `*_ext.go` defines. |
| `ssot.Omitted()` | The step is dropped. |

Each hook has its own default in `DefaultResourceExtHooks` ([resource_hooks.go](resource_hooks.go)): schema and
output-set hooks default to `Generated()`, optional lifecycle and parameter hooks default to `Omitted()`, and most
remaining CRUD hooks default to `ExtCall()`. Common hooks: `WithCreateInSdk`, `WithShowByIdSafelyInSdk`,
`WithDescribeInSdk`, `WithApplyCreateOptionals`, `WithApplySetUnset`, `WithAlterSetInSdk`, `WithAlterUnsetInSdk`,
`WithDropSafelyInSdk`, `WithSetConfigFields`, `WithHandleExternalChanges`, `WithCustomizeDiff`, and the import and drift hooks below. `SchemaStateUpgraders`
lists the state upgrade functions in version order, and `AdditionalCustomizeDiffs` appends custom diff functions after
the generated ones.

Two defaults follow the spec. `AlterUnsetInSdk` starts as `Omitted()` when the ALTER spec has no UNSET block, and
`HandleExternalChanges` starts as `Omitted()` when no SHOW column is compared with the config. An explicit option on the
object overrides both, so an object with a hand-written `…Ext` function sets `ExtCall()`.

`Constructor` defaults to `ExtCall()`, which keeps the description and the contexts in the `*_ext.go`. With
`Generated()`, the constructor emits them, wraps them with the preview wrappers when `PreviewFeature` is set, and turns
on `DropSafelyInSdk`. It needs `IdType`; when `ShowByIdInSdk` and `SetFieldsNotSetByRead` are `Omitted()`, the importer
uses `ImportName[sdk.<IdType>]` instead of generating `Import<Name>`. `ResourceDescription` replaces the generated
description text and is allowed only with `Generated()`.

#### Import and external changes

The generated import (`Import<Name>`) runs when `ShowByIdInSdk` and `SetFieldsNotSetByRead` are not `Omitted()`. `ShowByIdInSdk` is generated (`Client.<Plural>.ShowByID`) or an ext that returns the SHOW row. The steps, in order:

1. **SHOW.** Skipped when the import needs only the DESCRIBE details, so a missing object or one of another kind fails with the error of DESCRIBE.
2. **SHOW guards.** A fixed attribute that SHOW reports must equal its `FixedValue`, or the import fails with `invalid <attribute>, expected <value>, got <value>` before DESCRIBE runs, because DESCRIBE of another kind of object can fail with its own error.
3. **DESCRIBE** (`Client.<Plural>.<Describe>`), when a DESCRIBE guard or a DESCRIBE-sourced attribute needs it, and the **DESCRIBE guards** of a fixed attribute that only DESCRIBE reports.
4. **`SetFieldsNotSetByRead`** (generated): the identity (`name`, `database`, `schema`), then one `importXAttribute` call for every simple attribute with `HasSnowflakeDefault` (string, enum, int, boolean string, and their optional forms), read from the SHOW row or, when SHOW has no such column, from the DESCRIBE details. It panics at generation for a set, a block, or an identifier with the flag.
5. **`AfterSetFieldsNotSetByRead`** (ext, optional): `<prefix>AfterSetFieldsNotSetByReadExt(ctx, d, meta, id, row, importPermissiveMode)` writes the rest: sets, blocks, derived values, and checks that are not a fixed attribute. `row` is the SHOW row, or the DESCRIBE details when the import describes. It requires the generated `SetFieldsNotSetByRead`.

Read has three generated parts for the values SHOW and DESCRIBE report:

- **`SetConfigFields`** writes every SHOW column of a resource attribute that is not copied from the configuration: required attributes, fixed attributes, attributes without `HasSnowflakeDefault`, lists, and sets of strings, enums, identifiers or ints without a default. A list or a set of identifiers is written as their names (`collections.Map(obj.<Column>, sdk.<Identifier>.Name)`, or `.FullyQualifiedName` for an identifier that is not an account object). An attribute is matched to its column by name, or by `ShowName` when no column has its name (`snowflake_share.accounts` is the `to` column). An attribute with `ShowValueAdjusted` is left to `AfterSetConfigFields` (ext).
- **`HandleExternalChanges`** compares the previous `show_output` with the fresh SHOW row for the attributes that Read copies from the configuration (those with `HasSnowflakeDefault`), and sets the configured attribute to the new value when it changed. It skips a list column, which `SetConfigFields` writes on every read. It panics for a set or a nested block unless `AfterHandleExternalChanges` (ext: `<prefix>AfterHandleExternalChangesExt(d, row, withExternalChangesMarking)`) handles them. The hook requires the generated `HandleExternalChanges`.
- **DESCRIBE.** `HandleExternalChangesInDescribe` writes an optional DESCRIBE-only attribute without `HasSnowflakeDefault` (string, enum, int, set of strings) on every read, and compares the attributes with `HasSnowflakeDefault`. `SetDescribeOutput` writes the required DESCRIBE-only attributes (string or enum) and needs `DescribeFailRead`. `AfterHandleExternalChangesInDescribe` (ext: `<prefix>AfterHandleExternalChangesInDescribeExt(ctx, d, meta, details, withExternalChangesMarking)`) handles the rest and requires the generated `HandleExternalChangesInDescribe`.

An attribute that SetConfigFields or the describe step writes directly is not in the list of attributes that Read copies from the configuration. A fixed attribute is never copied.

### Data source generator

`WithDataSource(...)` generates `pkg/datasources/<plural_snake>_gen.go` (`make generate-datasource`). Hand-written
overrides go in `pkg/datasources/<plural_snake>_ext.go`.

- Filters (`like`, `in`, `starts_with`, `limit`, `on`), `with_describe`, and `with_parameters` are derived from
  `SdkShow`, `SdkDescribe`, and `SdkShowParameters`.
- `terse` and `history` are off by default; opt in with `DataSourceWithTerse()` or `DataSourceWithHistory()`. Use
  `DataSourceWithoutFilters(...)` to drop filters that Snowflake ignores, and `DataSourceDescribeMethod(kind)` when
  DESCRIBE calls a custom operation.
- Unlike resource hooks, data source hooks (`Object.DataSourceHooks`) default to `Generated()` in
  `EffectiveDataSourceHooks` ([datasource_hooks.go](datasource_hooks.go)) and automatically omit DESCRIBE or parameters
  steps when the object does not have them, so a definition only lists exceptions.
- The show output, describe output, and parameters assertion generators emit `<Plural>Datasource*` constructors for an object
  with a generated data source, named after `NamePlural`.
- Setting `PreviewFeature` switches the generated read wrapper from `TrackingReadWrapper` to
  `PreviewFeatureReadWrapper` and adds the preview feature mark to the description.
- `DataSourceInAcceptanceProvider()` and `DataSourceInProductionProvider()` register the constructor. See
  [Generators](#generators).

### Data source model generator

`WithDataSourceModel()` generates `pkg/acceptance/bettertestspoc/config/datasourcemodel/<plural_snake>_model_gen.go`
(`make generate-datasource-model-builders`). It needs `WithDataSource()` with generated filters and switches schemas and no
additional schema; `ValidateObject` rejects the rest. The data source generator and the model builder read the same
`DataSourceTopLevelAttributes()`: the filters from the SDK SHOW options, the switches `with_describe` and `with_parameters`
from what the SDK offers (a DESCRIBE with columns, SHOW PARAMETERS) unless the `DescribeInSdk` or `ShowParametersInSdk` step
is omitted, and the results list. `ValidateObject` rejects such a step without the SDK output behind it.
The model builder also generates the setters of the block filters (`in`, `on`, `limit`) that the same SDK SHOW options
offer; see `FilterHelpersFor` in `datasourcemodel/gen`. An object's `_model_ext.go` keeps only what is specific to it.
A data source that is not ssot-defined yet stays in `allDatasourcesSchemaDefs` and is reflected from its schema; remove that
entry when the object enables `WithDataSourceModel()` or `WithAllGenerators()`, because the generator fails while both exist.

### Parameters schema generator

`WithParametersSchema()` generates `pkg/schemas/parameterschemas/<snake>_gen.go` (`make generate-parameter-schemas`): the
schema of the `parameters` block, `Show<Name>ParametersSchema`, and the mapper that fills it from SHOW PARAMETERS,
`<Name>ParametersToSchema`, both for the parameters of the object's catalog level. A base whose variants add parameters
(`Warehouse`) also gets `ShowAll<Name>ParametersSchema()` and `All<Name>ParametersToSchema`, the union that its data source
reports. Generated and hand-written resources and data sources call them from `parameterschemas`.

An object that is not ssot-defined yet is listed in the legacy definitions,
[legacy_defs.go](../../schemas/parameterschemas/gen/legacy_defs.go), with its parameters from the catalog. It gets the same
generated schema. When the object moves to ssot and enables `WithAllGenerators()` or `WithParametersSchema()`, remove its legacy
entry; the generator fails while both exist.

### Adding a new entity

A new object is one definition in [defs](defs). Generator flags stay off until a step turns one on, so each step is a
small, reviewable change. Do one step at a time:

1. **Definition.** Add `defs/<snake_case>_def.go` and register it in `All()`. Fill `Attributes`, `Create`, `Alter`,
   `Show`, and `Describe`. No generators yet. A comment on the definition states facts only, with no dates and no status.
2. **SDK.** Turn on `SdkCreate()`, `SdkShow()`, `SdkDrop()`, `SdkAlter()`, then `SdkDescribe()`, with
   `SdkDefineFromSsot()` for a new object. Run `make generate-sdk` and write the SDK ext code and its unit tests. An object
   with parameters then enables `SdkShowParameters()` and `SdkShowParametersDetails()` as separate steps, together with the
   `ParameterLevel<Name>` constant and the `<Name>Parameter` enum in `pkg/sdk/generator/defs/parameters_def.go`.
3. **Object assertions.** `WithObjectAssert(ObjectAssertShow())`, then `ObjectAssertDescribe()` when DESCRIBE has
   columns, and `WithObjectParametersAssert()` when the object has parameters.
4. **SDK integration tests.** Cover each operation the SDK has, using the generated assertions.
5. **Schemas.** `WithSchema(SchemaShow())`, then `SchemaDescribe()`. An object with parameters then enables
   `WithParametersSchema()`, because the generated resource and data source call `Show<Name>ParametersSchema` and
   `<Name>ParametersToSchema` from `parameterschemas`. An object that is not ssot-defined yet is listed in the legacy
   definitions of that generator instead.
6. **Resource.** `WithResource()` and the hooks it needs.
7. **Resource helpers.** `WithModel()`, `WithResourceAssert()`, `WithShowOutputAssert(...)`, and
   `WithResourceParametersAssert()` when the object has parameters.
8. **Acceptance test.** One basic use case test. Register the resource with `WithResource(ResourceInAcceptanceProvider())`
   and regenerate. A resource that is not generated is registered by hand in `acceptanceTestsProvider()`.
9. **Data source.** `WithDataSource(DataSourceInAcceptanceProvider())`. A data source that is not generated is
   registered by hand on the acceptance provider.
10. **Provider registration and docs.** Switch the resource to `WithResource(ResourceInProductionProvider())` and the data
    source to `WithDataSource(DataSourceInProductionProvider())`, set `PreviewFeature`, add the preview feature
    constants (a custom `templates/resources/<name>.md.tmpl` has to split the `<preview_feature>` mark off the
    description), docs templates (only when custom text is needed beyond the defaults), examples, and a migration
    guide entry. Once every applicable generator is on, replace individual non-SDK generator options with
    `WithAllGenerators(...)`. Keep the registration options inside that call, for example
    `WithAllGenerators(WithResource(ResourceInProductionProvider()), WithDataSource(DataSourceInProductionProvider()))`.

Rules that apply to every step:

- Implement only what the public Snowflake documentation shows, and record what was left out. When a documented command
  omits its columns or ALTER/DROP clauses, determine them with a temporary, uncommitted probe test (not kept in the
  repo) and record the gap.
- When public pages give one object a dedicated CREATE and ALTER per role (e.g. primary/secondary replication groups,
  warehouse variants), model each role as a separate `ssot.Object` in `All()` with `Variant.Of` pointing to the base
  and enable `SdkCreateForVariants()` / `SdkAlterForVariants()` on the base instead of unioning the clauses.
- Never edit `*_gen.go`. Put custom code in `*_ext.go`.
- Do not use `CREATE OR ALTER`, and do not use `IF NOT EXISTS` or `OR REPLACE` in a resource.
- An object that already has a hand-written SDK definition does not set `SdkDefineFromSsot()`. It replaces one operation
  at a time with the matching `FromObject` call and diffs the generated files.

## See also

- [Generator commons (`genhelpers`)](../genhelpers/README.md)
- [SDK generator](../../sdk/generator/README.md)
- [Schemas generator](../../schemas/gen/README.md)
- [Test helpers generator](../../acceptance/bettertestspoc/README.md)
