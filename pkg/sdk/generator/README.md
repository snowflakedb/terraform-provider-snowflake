> ⚠️ **Disclaimer**: The SDK generator started as PoC but was widely used to speed up the development of the SQL abstraction over Snowflake. SDK in its current state fully depends on this generation and no manual changes are needed. When adding the new SDK object, make sure the regeneration goes smoothly. Additionally, we are currently considering the move to REST API (check [this roadmap entry](https://github.com/snowflakedb/terraform-provider-snowflake/blob/main/ROADMAP.md#snowflake-rest-apis)), which may ultimately lead to deprecation of this generator as SQL abstraction may not be needed anymore.

## SDK generator

Generating full SDK object implementation based on object definition.

### How it works

Generated files (`*_gen.go`) are fully replaced on every run — **never edit them directly**. If something is wrong in a generated file, fix the definition. Manual additions belong in `*_ext.go` extension files (see DropSafely and ShowByID sections below for common use cases).

#### Adding a new object

1. Create `defs/<plural_snake_case>_def.go` (e.g., [sequences_def.go](defs/sequences_def.go)) with `package defs`. Declare one package-level variable (e.g., `var pipesDef = g.NewInterface(...)`). Base it on existing definitions or the [example directory](example).
2. Register the definition in alphabetical order in [0_init.go](defs/0_init.go).
3. Run generation scoped to your object — the plural name must match the first argument of `g.NewInterface(...)` exactly (e.g., `Sequences`):
   ```shell
   make generate-sdk SF_TF_GENERATOR_ARGS='--filter-object-names=<PluralName>'
   ```
4. Verify compilation and idempotency — re-running generation must produce no diff:
   ```shell
   go build ./pkg/sdk/...
   go vet ./pkg/sdk/...
   make generate-sdk SF_TF_GENERATOR_ARGS='--filter-object-names=<PluralName>'
   git diff --stat   # must be empty
   ```

#### Using the generated SDK (Request DTO builder pattern)

Always use the generated constructors; never initialise request structs as literals:

```go
// Correct
req := sdk.NewCreatePipeRequest(id).WithComment("...")

// Wrong — never do this
opts := sdk.CreatePipeRequest{Name: id}
```

For emptiness checks use `reflect.DeepEqual(set, sdk.NewXxxSetRequest())` rather than field-by-field comparisons.

##### Invoking generation

> **Important**: All the commands should be run from the main project directory.

The generator offers filtering by object name and by generation part. To list all available objects and generation parts run:
```shell
make generate-sdk SF_TF_GENERATOR_ARGS='--help'
```

Available generation parts (enabled by default):
- default
- dto
- dto_builders
- impl
- unit_tests (fully generated SDK unit tests, CI-diff-checked; see [Unit test generation](#unit-test-generation))
- validations

Generation parts can be registered as **optional** (disabled by default). Optional parts are only generated for objects that explicitly enable them via `WithEnabledGenerationParts(...)`. Use `WithOptionalGenerationPart(...)` on the generator to register such a part.

Generator is built on top of our common generator (read more in its [README](../../internal/genhelpers/README.md)). Experiment with the following commands:

```shell
# generate all objects and all files
make generate-sdk
```
```shell
# remove all generated files first; generate all objects and all files
make clean-generated-sdk generate-sdk
```
```shell
# generate all objects and chosen files only
make generate-sdk SF_TF_GENERATOR_ARGS='--filter-generation-part-names=default,dto,validations'
```
```shell
# generate chosen objects only and all files
make generate-sdk SF_TF_GENERATOR_ARGS='--filter-object-names=Sequences'
```
```shell
# generate chosen objects and chosen files only
make generate-sdk SF_TF_GENERATOR_ARGS='--filter-generation-part-names=default,impl --filter-object-names=Sequences'
```
```shell
# generate all objects except the given ones
make generate-sdk SF_TF_GENERATOR_ARGS='--exclude-object-names=Sequences'
```
```shell
# generate all files except unit tests (faster iteration while a def/ext file isn't ready yet)
make generate-sdk SF_TF_GENERATOR_ARGS='--exclude-generation-part-names=unit_tests'
```
```shell
# combine inclusion and exclusion filters
make generate-sdk SF_TF_GENERATOR_ARGS='--filter-object-names=Sequences,DatabaseRoles --exclude-object-names=Sequences'
```

##### Examples

There are example files ready for generation, e.g. [database_role_def.go](example/defs/database_role_def.go), which creates files:
- [database_role_gen.go](example/database_roles_gen.go) - SDK interface, options structs
- [database_role_dto_gen.go](example/database_roles_dto_gen.go) - SDK Request DTOs
- [database_role_dto_builders_gen.go](example/database_roles_dto_builders_gen.go) - SDK Request DTOs constructors and builder methods
- [database_role_validations_gen.go](example/database_roles_validations_gen.go) - options structs validations
- [database_role_impl_gen.go](example/database_roles_impl_gen.go) - SDK interface implementation

`unit_tests` is generated for this example generator too. The real `pkg/sdk` unit-test harness
(`0_sdk_unit_tests_test.go`) lives in `_test.go` files invisible outside `pkg/sdk`, so
[sdk_definitions.go](example/sdk_definitions.go) mirrors the small subset of it
(`sdkTestCtx`/`validationCase`/`sqlCase`/`testCaseName`) that generated code actually references,
as no-ops — this package only needs to prove the generated `*_gen_test.go` compiles, not that the
assertions are meaningful, so no `*_ext_test.go` companions are needed here.

Additional example definitions covering specific generator features:
- [sequences_def.go](example/defs/sequences_def.go) — full CRUD with `ShowOperationWithPairedStructs` and `DescribeOperationWithPairedStructs`, plus `WithDescribeDetailsFromIdentifier` for identifier columns DESCRIBE does not return (see [DESCRIBE that omits identifier columns](#describe-that-omits-identifier-columns))
- [paired_struct_def.go](example/defs/paired_struct_def.go) — all `PairedStructs` field methods and options (see [PairedStructs](#pairedstructs) below)
- [to_opts_optional_example_def.go](example/defs/to_opts_optional_example_def.go) — `ListQueryStructField` with slice-of-structs toOpts, optional nested fields
- [slice_validation_example_def.go](example/defs/slice_validation_example_def.go) — `validate()` for lists of objects: multiple `WithValidation`s on a slice, nested structs under a slice, N-deep nested `ListQueryStructField` (Items → SubItems → LeafItems)
- [drop_safely_example_def.go](example/defs/drop_safely_example_def.go) — `DropOperation` with `WithDropSafelyHook()`, `WithDropSafelyForce()`, and `WithDropSafelySuppressed()` options
- [instance_method_example_def.go](example/defs/instance_method_example_def.go) — `InstanceMethodOperation` and `InstanceMethodOperationScalar`
- [enum_example_def.go](example/defs/enum_examples_def.go) — enum definitions with `Enum` and `OptionalEnum`
- [property_list_example_def.go](example/defs/property_list_example_def.go) — a property-list `DESCRIBE`: raw rows, the details struct, the generated `Parse...Described` and `DescribeDetails` (see [Property-list DESCRIBE](#property-list-describe) below), with the hand-written hooks in [property_list_examples_ext.go](example/property_list_examples_ext.go)
- [show_projection_example_def.go](example/defs/show_projection_example_def.go) — `ShowProjection` and `ShowByIDProjection`
- [suspend_if_started_example_def.go](example/defs/suspend_if_started_example_def.go) — `SuspendIfStarted` (see [SuspendIfStarted](#suspendifstarted) below)

The commands follow the same format as the official SDK ones:

```shell
# generate all example objects and all files
make generate-sdk-examples
```
```shell
# remove all example generated files first; generate all example objects and all files
make clean-generated-sdk-examples generate-sdk-examples
```
```shell
# generate all example objects and chosen files only
make generate-sdk-examples SF_TF_GENERATOR_ARGS='--filter-generation-part-names=default,dto,validations'
```
```shell
# generate chosen example objects only and all files
make generate-sdk-examples SF_TF_GENERATOR_ARGS='--filter-object-names=Sequences'
```
```shell
# generate chosen example objects and chosen files only
make generate-sdk-examples SF_TF_GENERATOR_ARGS='--filter-generation-part-names=default,impl --filter-object-names=Sequences'
```
```shell
# generate all example objects except the given ones
make generate-sdk-examples SF_TF_GENERATOR_ARGS='--exclude-object-names=Sequences'
```
```shell
# generate all example files except the given generation parts
make generate-sdk-examples SF_TF_GENERATOR_ARGS='--exclude-generation-part-names=unit_tests'
```
```shell
# show usage
make generate-sdk-examples SF_TF_GENERATOR_ARGS='--help'
```

##### Known issues/limitations
- The generator was added after parts of the SDK were implemented manually. Some objects don't have the generator definitions which make it harder to keep the up-to-date. All of them should be gradually migrated to the definition-based generation implementation.
- The implementation of nested fields causes problems when reusing nested definitions (the same `[]Fields` slice is reused causing parent redefinition and incorrect mapping; the root cause being the lack of separation between the definition and model structs). It's currently validated programmatically and the panic is raised (`Field <field> already has a parent`). When it happens, create a function wrapper instead of directly creating a `var` with a definition.

##### Remaining TODOs

- Generate `ID()` methods for `Request` structs as already done for `Show` result structs.
- Generate `ID()` methods for `Describe`/`DescribeDetails` structs as already done for `Show` result structs.
- `PlainStruct`-only fields do not currently trigger the additionalConvert creation, as they are filtered out in the iteration

##### CI guard targets

- `make generate-sdk-check` — regenerates all parts, including `unit_tests`, and verifies no diff. Wired into `pre-push-check`.
- `make generate-sdk-examples-check` — regenerates examples and verifies no diff. Wired into `pre-push-check`.

##### Unit test generation

SDK unit tests are fully generated for every object (`unit_tests`, enabled by default like `dto`/`impl`/`validations`). The generated `*_gen_test.go` contains:
- Package-level id vars and per-operation test contexts (`*TestsContext` struct + var)
- Generated constants for every case name (compile-time safety: stale references in `*_ext_test.go` break the build)
- Derived default modifications for mechanically-derivable cases (e.g. zeroing an identifier field, priming a container struct)
- For slice validations: `NoneSet` / `MoreThanOneSet` / `ConflictingFields` `ExpectedErr` uses `[0]` on the validated slice; `OneValidOneInvalid` uses `[1]` (ext `{valid, invalid}` convention); `BothInvalid` (two failing elements) asserts both via `ExpectedErrs`
- `Test<Object>_<Op>` functions that delegate to the context's runners

The `*_ext_test.go` file (hand-written, never overwritten) supplies:
- `withDefaultOpts` — a fully valid default opts provider when the generated minimal one is insufficient
- `withModify` — overrides for cases whose modification the generator could not derive
- `withExpectedSqlf` — expected SQL strings for SQL cases that require no modification (e.g. `basic`, `Describe`)
- `withModifyAndExpectedSqlf` — registers both a modification and an expected SQL in a single call; the standard pattern for non-basic SQL cases
- `withAdditionalValidationCase` / `withAdditionalSqlCasef` — extra cases not emitted by the generator (e.g. from `additionalValidations()`)

See `pkg/sdk/compute_pools_ext_test.go` and `pkg/sdk/functions_ext_test.go` for examples.

---

### DropSafely options

`DropOperation` accepts optional functional options that configure how the generated `DropSafely` method behaves. The same flags are `SdkDropSafelyHook()` and `SdkDropSafelyForce()` on [`SdkDrop()`](../../internal/ssot/README.md#generators). When `SdkDrop()` is on, `DropOperationFromObject` builds the method from `Name`. `SdkDropCascadeRestrict()` adds optional `CASCADE` and `RESTRICT` and marks those fields as conflicting. When `SdkDrop()` is off, the call stays in the def.

- **`WithDropSafelyHook()`** — the generated `DropSafely` calls `v.dropSafelyHook(ctx, id)` before issuing the drop. Useful when a pre-drop side-effect is needed (e.g. revoking grants). The hook function must be implemented manually in a `_ext.go` file.

- **`WithDropSafelyForce()`** — the generated `DropSafely` appends `.WithForce(true)` to the Drop request, so dependent objects are also removed.

- **`WithDropSafelySuppressed()`** — no `DropSafely` is generated. Use it when the object cannot be dropped safely with `IF EXISTS` and the identifier alone (e.g. the drop is a procedure call that needs the whole request). Declare the replacement with `WithCustomInterfaceMethod("DropSafely", ...)` and implement it in a `_ext.go` file.

Example usage:
```go
// Calls v.dropSafelyHook(ctx, id) before dropping.
).DropOperation("https://...", dropStruct, g.WithDropSafelyHook())

// Appends .WithForce(true) to the Drop request.
).DropOperation("https://...", dropStruct, g.WithDropSafelyForce())

// Generates no DropSafely; the custom one is implemented in the _ext.go file.
).DropOperation("https://...", dropStruct, g.WithDropSafelySuppressed()).
	WithCustomInterfaceMethod("DropSafely", "", []*g.MethodParameter{g.NewMethodParameter("request", "*DropXxxRequest")}, "error")
```

See [drop_safely_example_def.go](example/defs/drop_safely_example_def.go) for complete examples.

---

### SuspendIfStarted

`SuspendIfStarted(config)` emits `SuspendIfStarted(ctx, id) (func(context.Context) error, error)` on the interface and its implementation. It is for an object that has to be suspended while it is altered. The method calls `ShowByID`; when the state is not started, it returns a no-op function. Otherwise it sends `Alter` with `WithSuspend(true)` and checks `ShowByID` five times, one second apart, until the state is suspended. The returned function sends `Alter` with `WithResume(true)`, plus `WithIfSuspended(true)` when `ResumeIfSuspended` is set. The function is never nil, and the caller has to call it on every path once the method returned, even with an error.

`SuspendIfStartedConfig` names the SHOW field with the state (`StateField`) and the enum constants for started and suspended (`StartedConstant`, `SuspendedConstant`). Generation panics when one of them is empty. Declare it after `Show`, so `ShowByID` exists, and with an `Alter` that has the `Suspend` and `Resume` (and `IfSuspended`) fields.

From ssot, `SdkSuspendIfStarted()` builds the config from [`Object.SuspendForAlter`](../../internal/ssot/README.md): the state column, its enum values, and `IF SUSPENDED` when the ALTER declares it.

```go
).ShowOperationWithPairedStructs("https://...", pairs, showStruct, g.ShowByIDLikeFiltering).
	SuspendIfStarted(g.SuspendIfStartedConfig{
		StateField:        "State",
		StartedConstant:   "XxxStateStarted",
		SuspendedConstant: "XxxStateSuspended",
		ResumeIfSuspended: true,
	})
```

See [suspend_if_started_example_def.go](example/defs/suspend_if_started_example_def.go).

---

### CREATE and ALTER

When `SdkCreate()` or `SdkAlter()` is passed to [`WithSdk()`](../../internal/ssot/README.md#generators), `CreateOperationFromObject` or `AlterOperationFromObject` builds that method from `Name`. An object with the setting off keeps the handwritten call. Clause shape is `CreateSql`, `SetSql`, and `UnsetSql` on [Attribute](../../internal/ssot/attribute.go). `Create` is a [`CreateSpec`](../../internal/ssot/object.go). `Create.Clauses`, `Set`, and `Unset` are the statement order inside those statements. `Alter.Clauses` is the ALTER order after the name. `Create.KeywordsBefore` is emitted after `OR REPLACE` and before the object words. [`Tags`](../../internal/ssot/attribute.go) is the optional `TAG` clause on `Create.Clauses`. [`Parameters`](../../internal/ssot/attribute.go) spreads the parameter catalog on a CREATE, SET, or UNSET list. CREATE and SET use `WithParameters`. UNSET uses `WithParametersUnset`. An identifier parameter gets `ValidIdentifierIfSet` on CREATE and SET. Comment stays an attribute clause beside that entry.

`SdkCreate()` includes `OR REPLACE` and `IF NOT EXISTS`. `OR REPLACE` comes before the object words. `SdkCreateWithoutOrReplace()` and `SdkCreateWithoutIfNotExists()` leave those clauses out. When both clauses are present they are marked conflicting. `SdkAlter()` includes `IF EXISTS` and the check that exactly one alter branch is set. The branches are `Alter.Clauses`, in that order: action keywords, `RenameTo`, `SwapWith`, `SET`, `UNSET`, `SET TAG`, and `UNSET TAG`. `RenameTo` and `SwapWith` use the object's identifier type and get `ValidIdentifierIfSet`. `SdkAlterWithoutIfExists()` and `SdkAlterWithoutExactlyOneValueSet()` leave those pieces out. `SdkAlterSetList()` makes `SET` a list with no parentheses. Without it, `SET` is a keyword. A `SET` attribute whose `SetSql` is `Required()` is a value in the `SET` struct, gets a set check, and is an argument of the request constructor. `SdkAlterSetAdditionalValidations()` marks the `SET` struct. `SdkCreateAdditionalValidations()` adds that validation call. `SdkShowAdditionalValidations()` marks the SHOW query struct the same way.

A list parameter writes its SQL text and then the values. `Reverse()` swaps that order, so the values come first: `ADD "db1" TO ALLOWED_DATABASES` and `REMOVE "db1" FROM ALLOWED_DATABASES`. The `sql` tag stays the clause text. The Go field name is still derived from it (`TO ALLOWED_DATABASES` becomes `ToAllowedDatabases`) unless `FieldName` sets another name. Failover groups use `ListAssignmentWithFieldName` and `ParameterOptions().Reverse()` so the field is `AllowedDatabases` while the SQL text stays `TO ALLOWED_DATABASES`. Replication groups use `Reverse()` on the SSOT list and keep the name taken from the SQL text. `reverse` is a ddl tag on a parameter. It is the way to print an identifier list before its keyword. When a list sets `FieldName`, the SQL prefix is the clause SQL text itself. An empty text omits the prefix. A list without `FieldName` still takes an empty text as the uppercase attribute name.

---

### PairedStructs

`PairedStructs` is a single-definition approach for declaring both the database row struct (`dbStruct`) and the plain SDK struct (`plainStruct`) in one field-by-field chain. It replaces the older pattern of calling `ShowOperation`/`DescribeOperation` with separate `DbStruct` and `PlainStruct` builders.

See [paired_struct_def.go](example/defs/paired_struct_def.go) for a handwritten chain covering the field methods and options below. The field chain can instead come from ssot [Columns](../../internal/ssot/README.md#show-and-describe) when `SdkShow()` or `SdkDescribe()` is passed to [`WithSdk()`](../../internal/ssot/README.md#generators). `ShowPairedStructs` uses the unexported plural plus `Row` as the db row name and the object name as the plain struct name. `DescribePairedStructs` uses the unexported object name plus `DescRow` as the db row name and the object name plus `Details` as the plain struct name. When the object sets `DescribeRows` (a property-list `DESCRIBE`, see [Property-list DESCRIBE](#property-list-describe)), the columns come from `DescribeRows` and the plain struct name is the object name plus `Property`. When that setting is on, `ShowOperationFromObject` or `DescribeOperationFromObject` builds the Show or Describe method from the `SdkShow()` or `SdkDescribe()` options, including the query struct, ShowByID filtering, and `DescriptionMappingKind`. When the setting is off, that call stays in the def. A bool whose db column is text uses `BoolFromText` and compares to `"Y"`. A bool without that mark is db `bool`. See [Attribute](../../internal/ssot/README.md#attribute).

#### Constructor

**`StructPair(dbName, plainName string)`** — creates a new `PairedStructs` builder. `dbName` is the Go name for the database row struct (used in SQL scanning); `plainName` is the plain SDK struct name (returned by `Show`/`Describe`).

#### Field methods

Each method accepts zero or more `PairedFieldOption`s (see below).

| Method | db struct type | plain struct type |
|---|---|---|
| `Text(col)` | `string` | `string` |
| `OptionalText(col)` | `sql.NullString` | `*string` |
| `Bool(col)` | `bool` | `bool` |
| `OptionalBool(col)` | `sql.NullBool` | `*bool` |
| `BoolFromText(col)` | `string` | `bool` (compared to `"Y"`) |
| `OptionalBoolFromText(col)` | `sql.NullString` | `*bool` |
| `Number(col)` | `int` | `int` |
| `OptionalNumber(col)` | `sql.NullInt64` | `*int` |
| `Time(col)` | `time.Time` | `time.Time` |
| `OptionalTime(col)` | `sql.NullTime` | `*time.Time` |
| `PlainField(col, plainKind)` | `string` | `<plainKind>` |
| `OptionalPlainField(col, plainKind)` | `sql.NullString` | `<plainKind>` |
| `DataType(col)` | `string` | `datatypes.DataType` (via `ParseDataType`) |
| `StringList(col)` | `string` | `[]string` |
| `AccountObjectIdentifier(col)` | `string` | `AccountObjectIdentifier` (plain defaults to `"Id"`) |
| `OptionalAccountObjectIdentifier(col)` | `sql.NullString` | `*AccountObjectIdentifier` |
| `OptionalExternalObjectIdentifier(col)` | `sql.NullString` | `*ExternalObjectIdentifier` |
| `DatabaseObjectIdentifier(col)` | `string` | `DatabaseObjectIdentifier` (plain defaults to `"Id"`) |
| `SchemaObjectIdentifier(col)` | `string` | `SchemaObjectIdentifier` (plain defaults to `"Id"`) |
| `OptionalSchemaObjectIdentifier(col)` | `sql.NullString` | `*SchemaObjectIdentifier` |
| `NullableSchemaObjectIdentifierArray(col)` | `sql.NullString` | `[]SchemaObjectIdentifier` |
| `AccountIdentifierArray(col)` | `string` | `[]AccountIdentifier` |
| `SchemaObjectIdentifierWithArguments(col)` | `string` | `SchemaObjectIdentifierWithArguments` |
| `OptionalSchemaObjectIdentifierWithArguments(col)` | `sql.NullString` | `*SchemaObjectIdentifierWithArguments` |
| `Enum(col, enumDef)` | `string` | `<enumType>` |
| `OptionalEnum(col, enumDef)` | `sql.NullString` | `*<enumType>` |
| `JsonField(col, kind)` | `string` | `<kind>` (via `json.Unmarshal`) |
| `Field(col, dbKind, plainKind)` | explicit | explicit |
| `PlainOnlyField(fieldName, plainKind)` | _(none)_ | `<plainKind>` (must be populated in `additionalConvert()`) |

#### PairedFieldOption options

- **`WithDbFieldName(name)`** — override the Go field name in the db row struct (default: derived from `col` via `ToSnakeCase` → `ToCamelCase`).
- **`WithPlainFieldName(name)`** — override the plain struct field name.
- **`WithRequiredInPlain()`** — strip the pointer from the plain kind (e.g. `sql.NullString` db → `string` plain instead of `*string`).
- **`WithCustomParser(funcName)`** — use a custom parse function `func(string) (T, error)` to convert the db value.
- **`WithValueAdjuster(funcName)`** — apply an adjustment function `func(T) T` to the converted value after assignment.
- **`WithBoolTrueValue(v)`** — override the truthy string for `BoolFromText`/`OptionalBoolFromText` (default `"Y"`).
- **`WithBoolParsed()`** — use `strconv.ParseBool` instead of a fixed string comparison for bool fields.
- **`WithRawFallback(rawFieldName)`** — add a plain `string` field holding the raw db value and parse with `parseDataTypeOrNil`, which logs a parse failure at debug level and leaves the parsed field unset instead of failing `convert()`. Only supported with `DataType(col)`, for columns that can return structured types `datatypes.ParseDataType` rejects.
- **`WithManualConvert()`** — skip this field in the generated `convert()` body; handle it manually in `additionalConvert()` in a `_ext.go` file.

#### PairedStructs modifiers

- **`WithoutConvertGeneration()`** — disable `convert()` body generation for this pair entirely.
- **`WithShowResultFilterHook()`** — enable row filtering; the generated code calls `excludeFromShow()` which must be implemented in a `_ext.go` file.

### Property-list DESCRIBE

Some objects return `DESCRIBE` as a list of `(property, value, ...)` rows that the SDK then parses into a details struct
(external volumes, the integrations, stages, file formats). Three calls on the interface cover it. See
[property_list_example_def.go](example/defs/property_list_example_def.go) for a complete definition.

- **Raw rows and the details struct.** `DescribeOperationWithPairedStructs` with `DescriptionMappingKindSlice` declares the
  rows (`Describe` returns `[]<Name>Property`). Pass a `g.PlainStruct("<Name>Details")` as the helper struct to generate the
  details struct. Start it with `AccountObjectIdentifier()` for the `Id` field.
- **`WithDescribeParse(g.DescribeParseConfig{...})`** generates `Parse<NameSingular>Described(rows []<RowsType>) (<DetailsType>, error)`.
  - `Properties` are exact property-name matches that copy the row value into a string field.
  - `Prefixes` are list fields filled from every row whose property name *contains* the prefix. Each row value goes through
    `ElementParser`, a hand-written `func(value string) (<ElementType>, error)`.
  - Exact matches are tried first, in order, then the prefixes, and any other property is an error:
    `Unrecognized <ErrorLabel> property: <name>`.
  - `ValidateFunc` is a hand-written `func(<DetailsType>) error` that runs last. It is required, so a definition with no
    checks still writes a function that returns `nil`.
  - `PropertyField` and `ValueField` name the row fields that hold the property name and value. They default to `Property`
    and `PropertyValue`, which is what the `property` and `property_value` columns produce without `WithPlainFieldName`.
- **`WithDescribeDetails(detailsType, parseFunc)`** declares `DescribeDetails(ctx, id) (*<detailsType>, error)` on the
  interface and generates its body: it calls `Describe`, parses the rows with `parseFunc`, and sets `Id` on the result.
  `parseFunc` is the function generated by `WithDescribeParse`, or a hand-written one with the same signature.

The ssot generator fills the same `DescribeParseConfig` from `SdkDescribeDetailsParse(...)`. See the ssot
[Generators](../../internal/ssot/README.md#generators).

Limitations:
- Only string properties are copied. A value that needs a conversion (bool, number, enum), a property that may repeat, or
  rows that need the `parent_property` column to decide where a value goes must be parsed by hand.
- The details struct always has an `Id` field and `DescribeDetails` always sets it, so the identifier is not a DESCRIBE column.
- A property that no entry matches is an error. There is no option to ignore unknown properties.
- `WithDescribeParse` names the function `Parse<NameSingular>Described`, and the validate hook and the element parsers are
  referenced by name. The generated code does not check that they exist: a missing one is a compile error in the package.
- The details struct, the row struct, and the element type are not linked to the config. A type name that does not match
  is a compile error, not a generator error.
- Mixing is possible: an object can use `WithDescribeParse` and a hand-written `DescribeDetails`, or the reverse.

### DESCRIBE that omits identifier columns

A columnar `DESCRIBE` returns one struct, and that row can omit the database or schema the identifier is built from.
`PlainOnlyField` adds those fields to the plain struct. `convert` skips them. `WithDescribeDetailsFromIdentifier(detailsType, fields)`
declares `DescribeDetails` and generates its body: it calls `Describe` and copies each field from the identifier.
`fields` is `DatabaseName` and `SchemaName` for a `SchemaObjectIdentifier`, or `DatabaseName` for a `DatabaseObjectIdentifier`.
The field name is the identifier method, so `DatabaseName` calls `id.DatabaseName()`.

See [sequences_def.go](example/defs/sequences_def.go). `sequenceDescribeFields` marks `DatabaseName` and `SchemaName` as
`PlainOnlyField`, and the interface calls `WithDescribeDetailsFromIdentifier("SequenceDetail", []string{"DatabaseName", "SchemaName"})`.
When that list covers every plain-only field, `convert` does not call `additionalConvert`. A plain-only field outside the list keeps the hook. When the details struct has the identifier parts, the generator emits `ID()`. A DESCRIBE plain struct that already has those columns as strings gets the same `ID()`.

This is separate from [property-list DESCRIBE](#property-list-describe). That path parses property rows and sets `Id`.

### SHOW projections

`ShowProjection(source, method, target)` emits a method on the source struct. The method returns nil for a nil receiver and copies each target field from the source. It does not emit the target struct. Generation panics when a target field is missing on the source. The receiver is the first letter of the source type, lowercased. Warehouse uses this for `AsRegular`, `AsAdaptive`, and `AsInteractive`.

`ShowByIDProjection(suffix)` emits `ShowByID` plus the suffix and `ShowByIDSafely` plus the suffix. `Mini` emits `ShowByIDMini` and `ShowByIDSafelyMini`. The body calls `ShowByID`, then `As` plus the suffix, and returns `ShowObjectName` plus the suffix. `ShowByIDSafelyMini` passes `ShowByIDMini` to `SafeShowById`. Call it after `Show`, so `ShowByID` and `ShowObjectName` already exist. Generation panics when the suffix or `ShowObjectName` is empty, or when the interface has no `ShowByID`.

From ssot, `DescribeOperationFromObject` emits one projection for `BaseVariant.ShowPlainName` and one for each `BaseVariant.ShowVariants` entry. The method is `As` plus the plain name with the object name removed. When `ShowByID` is already registered, the same suffix is passed to `ShowByIDProjection`. `Show()` still returns the union row.

See [show_projection_example_def.go](example/defs/show_projection_example_def.go).

### ShowByID suppression

By default, `ShowOperationWithPairedStructs` auto-generates `ShowByID` and `ShowByIDSafely` methods.
When an object requires a custom `ShowByID` signature (e.g. additional parameters), pass
`g.ShowByIDSuppressed` as the filtering argument to suppress auto-generation:

```go
.ShowOperationWithPairedStructs("https://...", pairs, queryStruct, g.ShowByIDSuppressed).
    WithCustomInterfaceMethod("ShowByID", "", []*g.MethodParameter{...}, "*Object", "error").
    WithCustomInterfaceMethod("ShowByIDSafely", "", []*g.MethodParameter{...}, "*Object", "error")
```

The custom methods must be implemented manually in a `_ext.go` file.

See [user_programmatic_access_tokens_def.go](defs/user_programmatic_access_tokens_def.go) for an example.

---

### Shared struct reuse across objects

When a `QueryStruct` is shared across multiple object definitions (e.g. `SecretsList` used by
Functions, Notebooks, and Procedures), use `WithSharedToOpts()` and `OptionalSharedQueryStructField`
to avoid duplicate struct declarations.

**In the originating object** (the one that "owns" the struct):
```go
var sharedStruct = g.NewQueryStruct("SecretsList").
    List("SecretsList", "SecretReference", g.ListOptions().Required().MustParentheses()).
    WithSharedToOpts()  // generates a standalone func (r *SecretsListRequest) toOpts() *SecretsList
```

**In reusing objects:**
```go
OptionalSharedQueryStructField("Secrets", sharedStruct, g.ParameterOptions().SQL("SECRETS").Parentheses())
```

**What happens:**
- The struct type (`SecretsList`), Request type (`SecretsListRequest`), and constructor (`NewSecretsListRequest`) are generated only once — in the originating object.
- The standalone `toOpts()` method is generated in the originating object's `_impl_gen.go`.
- In all objects (including the originator), the `toOpts` mapping calls `.toOpts()` instead of inlining the field mapping.
- Reusing objects skip struct/DTO/constructor generation for the shared field.

`SharedQueryStructField` and `ListSharedQueryStructField` do the same for a required field and for a list. The list mapping calls `.toOpts()` on each element.

See [functions_def.go](defs/functions_def.go) (originator) and [notebooks_def.go](defs/notebooks_def.go) (reuser).

For tables, the originator is the Table SSOT definition in [table_def.go](../internal/ssot/defs/table_def.go). It marks the clauses that produce shared structs (column masking/projection policies, inline and out-of-line constraints, rename/drop column actions, set/unset tags and policies) with `ssot.SharedToOpts()`, so `tables_gen.go` emits the structs and their standalone `toOpts()` methods. [iceberg_tables_def.go](defs/iceberg_tables_def.go) does not emit them. It references them with `OptionalSharedQueryStructField` / `ListSharedQueryStructField`, and its generated `toOpts` calls the Table methods.

### Instance method arguments

Class objects (e.g. `SNOWFLAKE.CORE.BUDGET`, `SNOWFLAKE.CORE.QUOTA`) are configured with instance methods called as
`CALL <name>!METHOD(args)`; see `InstanceMethodOperation` / `InstanceMethodOperationScalar` and
[instance_method_example_def.go](example/defs/instance_method_example_def.go). The argument structs support a few
list renderings on top of the usual ones:

```go
// ['a', 'b'] - MustBrackets renders an empty list as [], Brackets omits it
List("Users", "string", g.ListOptions().Required().MustBrackets().SingleQuotes())

// [[<element fields>, ...], ...] - each struct element is rendered as an array literal
ListQueryStructField("Tags", tagValue, g.ListOptions().Required().MustBrackets().ArrayElements())

// true / false
PredefinedQueryStructField("Enabled", "bool", g.ParameterOptions().NoEquals().Required())

// SYSTEM$REFERENCE('TAG', '<fqn>', 'SESSION', 'APPLYBUDGET') - the arguments after the object type are the reference scope and privileges
Identifier("Tag", g.KindOfT[sdkcommons.SchemaObjectIdentifier](), g.IdentifierOptions().Required().SystemReference("TAG", "SESSION", "APPLYBUDGET"))
```

Arguments are positional: an optional argument that is not set is omitted, so only trailing arguments can be optional.

### Potential Improvements

- handle more validation types
  - validating numbers in a given range constrained by another variable (e.g. `x <= y`, `x > y`, etc.)
  - validating number relations in a sequence (e.g. `x <= y <= z`, `x < y < z`),
  - validating inputs containing blocklisted characters, e.g. `$$`.
- remove name argument from QueryStruct in the Operation, because Opt structs in the Operation will have name from op name + interface field and not query struct itself
- Derive field name from QueryStruct, e.g. see network_policies_def where we can remove "Set" field, but we have to make a convention of creating nested struct with
  name pattern like <interface name><name> e.g. NetworkPoliciesSet or NetworkPolicySet, then we could automatically remove prefix and we'll name field with postfix, so "Set" in this case
- automatic names of nested `struct`s (e.g. `DatabaseRoleRename`)
- enforce user to use KindOf... functions with interface
  - example implementation - StringTyper implements Typer and all the KindOf... functions use StringTyper to return Typer easily - https://go.dev/play/p/TZZgSkkHw_M
- cleanup the design of builders in DSL (e.g. why transformer has to be always added?)
- struct_to_builder is not supporting templated-like values. See stages_def.go where in SQL there could be value, where 'n' can be replaced with any number
  - `SKIP_FILE_n` - this looks more like keyword without a space between SQL prefix and int
  - `SKIP_FILE_n%` (e.g. `SKIP_FILE_123%`) - this is more template-like behaviour, notice that 'n' is inside the value (we cannot reproduce that right now with struct_to_builder capabilities)
- fix builder generation
  - we can add `flatten` option in cases where some sql structs had to be nested to create correct sql representation
    - for example encryption options in `stages_def.go` (instead of calling `.WithEncryption(NewEncryptionRequest(encryption))` we could call `.WithEncryption(encryption)`)
  - operation names (or their sql struct names) should dictate more how constructors are made
- better handling of list of strings/identifiers
  - there should be no need to define custom types every time
  - more clear definition of lists that can be empty vs cannot be empty
- Handwritten field-subset projections that can use `ShowProjection`:
  - `StageDetails.AsCommon`, `StageDetails.AsAws`, and `StageDetails.AsAwsCompatible`
  - `ApiIntegrationGitHttpsApiDetails.AsToken`, `AsGithubApp`, `AsOauth2`, and `AsPrivateLink`
  - `ApiIntegrationExternalMcpDetails.AsOauth2` and `AsDynamicClient`
