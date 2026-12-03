## ssot

Shared object definitions for generators. Types live in this package; instances in [defs](defs). This package must not
import `pkg/sdk` or any meaningful logic package.

Generators consume ssot; they do not all consume `defs.All()` the same way. Resource generation, SHOW/DESCRIBE schema generation, resource config model builders, resource assertions, resource show output
assertions, Snowflake object assertions, object and resource parameters assertions, and SDK paired structs are opt-in per object ([Generators](#generators)). More
generators will follow. Ultimately, all the generators should default to using ssot and `defs.All()`.

### A generic definition

SSOT describes a Snowflake object. It mirrors neither the SDK nor Terraform. Each generator translates the same
definition into its own world, so a field is named and shaped by what it means for the object, not by the SDK struct
or the Terraform schema it ends up in. Keep this in mind when adding a feature:

- Name a field after its meaning. `Max: new(1)` bounds an int by value and a list by item count, and Terraform gets
  `MaxItems` from it.
- Prefer one field over one field per generator. Reach for a generator-specific setting only when the generators
  genuinely disagree, and then declare it in that generator's options, not on `Attribute`.
- Do not copy SDK or Terraform terms into a new field name when a neutral word says the same.

### Object

`Object` is the written intent for one Snowflake object:

- `Attributes` - CREATE/ALTER sequence (resource schema)
- `ComputedAttributes` - read-only resource state used by resource assertions and, for SHOW columns, the resource schema; excluded from CREATE/ALTER and config models
- `Show` / `Describe` - output columns ([SHOW and DESCRIBE](#show-and-describe))
- `Generators` - which generators may consume those lists ([Generators](#generators))
- `ResourceHooks` - resource lifecycle/schema overrides (resource generator)
- `ResourceParameters` - the subset of the object's parameter catalog that is a resource attribute. Empty uses the full `ParameterLevel()` catalog. A non-empty list is still emitted in catalog order. `ValidateObject` panics when an entry is missing `SqlName`, is duplicated, or is not in that catalog.
- `SdkCreateRequestObjectName` - SDK CREATE request type-name stem when it differs from `Name`. A variant sets `Variant.RequestObjectName` instead
- `Variant` - one role of a base object. `Of` is the base. `Name` starts with the base `Name`, and `NamePlural` matches the base, so they share one SDK interface. The variant also shares the base object's SDK parameter details, SET/UNSET requests, and `ParameterType` names. Parameter catalog membership still comes from the variant's own `Name`. `CreateName` and `AlterName` are the SQL object words when they differ from the base type words (`WarehouseAdaptive` emits `WAREHOUSE`; interactive CREATE sets `INTERACTIVE WAREHOUSE`). `RequestObjectName` is the CREATE and ALTER query-struct stem when it differs from `Name`. `SchemaShowFromBase`, `ObjectAssertShowRowFromBase`, and `ShowOutputShowRowFromBase` reuse the base SHOW schema, object assertion, and show-output assertion. `ObjectAssertShowFromBase` is the SHOW fetch method on the base client, such as `ShowByIDAdaptive`. The matching `SchemaShow`, `ObjectAssertShow`, or `ShowOutputShow` stays on
- `BaseVariant` - settings of an object that is the base of variants. `ShowPlainName` is the plain struct name of the base SHOW, because the union SHOW uses `Name`. `ShowVariants` are the plain structs emitted with DESCRIBE. `NotResource` says the base is not a Terraform resource itself (catalog integration: each source type is its own resource). The base owns what the variants share, such as the SDK interface. The resource generators skip it
- `Validations` - rules over optional top-level attributes, such as `ssot.ExactlyOneOf(attrs.Oauth, attrs.Bearer)`. See
  [Validations](#validations).
- `Alter.Clauses` SET and UNSET blocks - `ssot.AlterSet(...)` and `ssot.AlterUnset(...)` take the attributes of the block, or
  `ssot.AlterGroup(...)` values when Snowflake needs several ALTER statements. See [ALTER statements](#alter-statements).
- `AdditionalEnums` - SDK enums that no attribute, column, or clause refers to, such as the accepted values of a field the
  resource validates but the SQL does not send. They are emitted with the enums the object refers to, which
  `SdkDefineFromSsot()` needs so the hand-written SDK definition has nothing left to list
- `SchemaStateUpgraders` - ordered upgrade function names ([Resource generator](#resource-generator))

Identity (`Name`, `IdType`, ...) is separate from `Attributes`. The generated Create encodes the resource id with
`helpers.EncodeResourceIdentifier`. The identity schema is the same for every object: `name`, and `database` and `schema`
when the `IdType` has them, use `blocklistedCharactersFieldDescription` and `suppressIdentifierQuoting`.
`WithParseId(Generated())` emits a named parser used by Import, Read, and Update. It calls `sdk.Parse<IdType>`.
The default `ExtCall` keeps the handwritten parser. `PreviewFeature` marks a preview resource. Generated `Delete`
wraps `DeleteContext` with `PreviewFeatureDeleteContextWrapper` and `previewfeatures.<Name>Resource`. With
`Constructor` set to `Generated`, the create, read, update, and delete contexts and the description are wrapped and marked the
same way, see [Resource generator](#resource-generator).

`Variant.Of` keeps SDK parameter naming simple because variants are expected to share their base object's SDK
parameter types and usually the same parameter set. Different sets can already use a variant-specific catalog level
derived from `Name`, as interactive warehouses do. If a variant needs a catalog level other than the one derived from
its `Name`, extend SSOT with an explicit parameter-level override.

### Attribute

`Attribute` is one field. Current types are in [attribute.go](attribute.go).

The fields of `Attribute` are grouped by where they come from: Snowflake (its constraints, SQL, and SHOW and DESCRIBE
output) or the provider (Terraform, the SDK, and code generation). [attribute.go](attribute.go) lists them in the same
order, under the same headings. The Go struct stays flat, so a literal sets any field directly. The list below describes
each field.

| Group | Fields |
|---|---|
| Identity and type | `Name`, `Type`, `IdentifierType`, `Enum`, `ShowEnum`, `Elem`, `Children`, `Deprecated` |
| Snowflake constraints | `Required`, `ForceNew`, `CreateOnly`, `Sensitive`, `Min`, `Max`, `ServerDefault`, `Validations` |
| Snowflake SQL | `CreateSql`, `SetSql`, `UnsetSql`, `SqlOnly` |
| Snowflake SHOW and DESCRIBE | `Readonly`, `ShowName`, `OptionalInShow`, `ShowString`, `DescribeString`, `DescribeEnum`, `StoredAsText`, `BoolTrueValue` |
| Terraform | `Computed`, `NativeBool`, `DiffSuppress`, `OutputSchemaKey`, `SkipInSchema` |
| Docs | `Description`, `AdditionalDescription`, `RawDescription`, `IncludeAliasedInTheDescription`, `RelatedResource` |
| Provider SDK mapping | `OptionalInDb`, `SdkString`, `CustomParser`, `ManualConvert`, `PlainOnlyKind`, `PairedPlainKind` |
| Provider generation | `SkipCreate`, `SkipUpdate`, `SetAfterCreate`, `CreateMapping`, `UpdateMapping` |

Add a new field to the group that matches its purpose, and to this table.

- `Min` / `Max` - inclusive bounds. An int bounds its value. A list or set bounds its number of items (non-negative; a
  list of objects with `Max: new(1)` is rejected — use `AttrObject` instead; a required `AttrList` deduces
  `MinItems: 1` when `Min` is nil and rejects `Min` of 0 or 1). Other types reject them.
- `Readonly` - non-writable output column. Must not sit on `Attributes`. CREATE-only fields are writable and absent from
  `Show` / `Describe` `Columns`.
- `SqlOnly` - the attribute stays on a SQL sequence and is left out of schema, resource, model, and assertion generation.
  [`ResourceAttributes`](object.go) is that filtered list. A fixed CREATE value uses [`StaticSQL`](sql_clause.go): the
  field is the unexported Go name and the SQL is the ddl text, such as `WAREHOUSE_TYPE = 'ADAPTIVE'`.
- `ShowName` - SHOW/DESCRIBE key when it differs from the resource name (`for_application` → `application`): a SHOW or
  columnar DESCRIBE column, or the property of a property-list DESCRIBE row (`mfa_enrollment`).
  `Name` stays the resource attribute and the CREATE field. `EffectiveShowName()` is `ShowName` or `Name`.
  Leave `ShowName` unset when it equals `Name`.
  `FieldName` on a clause renames the SDK request field. It is not how the output column is named.
- `OutputSchemaKey` - the key a SHOW or DESCRIBE column has in `show_output` or `describe_output` when it differs from the snake_case of the Go field (`null?` is published as
  `is_nullable`). Empty keeps that snake_case. Leave `OutputSchemaKey` unset when it equals that snake_case. It does not change the Go field, the `db` tag, or `EffectiveShowName()`.
- `ShowEnum` - the SHOW and CREATE/SET enum when it differs from `Enum`. Empty uses `Enum`. Resource schema and model builders keep `Enum`. DESCRIBE uses `DescribeEnum` or `Enum`. Leave `ShowEnum` unset when it is `Enum`.
- `ShowString` - the SHOW column is a string. The resource, CREATE, and SET keep `Type`. Leave it unset when `Type` is already a string. `OptionalInDb` still belongs to that SHOW column, as on table `cluster_by`.
- `DescribeString` - the DESCRIBE column is a string. The resource, CREATE, SET, and SHOW keep `Type`. Leave it unset when `Type` is already a string. External volume `allow_writes` and alert `state` use it.
- `DescribeEnum` - the DESCRIBE enum when it differs from `Enum`. Empty uses `Enum`. SHOW and CREATE/SET keep `ShowEnum` or `Enum`. The resource schema keeps `Enum`. Leave it unset when it is `Enum`. It is not combined with `DescribeString`. Authentication policy `mfa_enrollment` uses it for `MfaEnrollmentReadOption`.
- `CreateMapping` - overrides the create helper a generated `ApplyCreateOptionals` deduces for the attribute. Leave it
  nil, including on nested fields, unless the deduced call does not match the SDK request. [`Test_DefinitionsOmitDefaultAttributeValues`](defs/explicit_defaults_test.go) fails when an explicit mapping equals that call, including `sdk.To<Enum>` and `to<Object><Field>`. The helpers are in
  `pkg/resources/resource_helpers_create.go`. Without a mapping, an optional field is deduced from its type and the
  schema default: a string, an int, a `NativeBool` (`boolAttributeCreateBuilder`), a boolean-string when the default is `BooleanDefault`, an enum (`attributeMappedValueCreateBuilder` with `sdk.To<Enum>`), or
  `AccountObjectIdentifier` (by its own `IdentifierType`) uses its builder. A list with `Elem` calls `listValueCreate`,
  and a set, of scalars or of objects, calls `setMappedValueCreateBuilder`. Both take a hand-written per-element mapper
  in package resources named `to<Stem><Field>`, where the stem is the object name plus any enclosing block names:
  `toComputePoolBackupInstanceFamilies`, `toAuthenticationPolicyMfaPolicyAllowedMethods`. A required field with no
  mapping is a constructor argument (string, int, bool, enum, or an identifier other than an account object identifier, which is parsed with `sdk.Parse<IdentifierType>`). `SkipCreate` leaves the field out of that deduction and out of constructor arguments. To override, use a `HelperMapping` constant
  (`StringAttributeCreateBuilder`, ...), `ListValueCreate("<mapperFunc>")`, or
  `AttributeMappedValueCreate("<mapperFunc>")` when the SDK setter takes the whole value. A generated
  `ApplyCreateOptionals` covers only `Attributes`, so a resource field that is not an attribute keeps the
  ext call. The resource identifier is not an attribute. A generated `ParseIdFromConfig` builds it from `IdType`:
  `name` for an account object, `database` and `name` for a database object, and `database`, `schema`, and `name` for
  a schema object.
- `SkipCreate` - leaves the attribute out of generated create, including a list block whose fields could be mapped and a scalar that type deduction would otherwise emit. There is no constructor argument, no `ApplyCreateOptionals` call, and no parse function. Ext create code builds the value when CREATE still needs it. The update helper stays.
- `UpdateMapping` - the update helper from `pkg/resources/resource_helpers_update.go` used by a generated
  `ApplySetUnset`. Leave it nil whenever the helper can be deduced, as create does: a string, an int, or a boolean string uses the
  matching `...Builder` helper, a native bool (required, or `NativeBool`) uses `BooleanAttributeUpdateSetOnlyBuilder`, an enum uses `AttributeMappedValueUpdate("sdk.To<Enum>")`, an `AccountObjectIdentifier` uses
  `AccountObjectIdentifierAttributeUpdate`, and a list of enums or account object identifiers uses `ListValueUpdate` with the mapper
  `to<Object><Field>`. An attribute that is in the SET block and not in the UNSET block is only ever set. An int, a native bool, a
  boolean string, a string, and a list of enums or account object identifiers get the set-only helper (`IntAttributeUpdateSetOnlyBuilder`,
  `BooleanAttributeUpdateSetOnlyBuilder`, `BooleanStringAttributeUpdateSetOnly`, `StringAttributeUpdateSetOnlyNotEmpty`,
  `ListValueUpdateSetOnly`). A set-only enum or `AccountObjectIdentifier` has no deduced helper, so generation fails until it gets an
  `UpdateMapping`: an enum has two set-only
  helpers that treat a removed value differently (`attributeMappedValueUpdateSetOnly`, `attributeMappedValueUpdateSetOnlyAlways`), and
  an identifier has none. Declare an `UpdateMapping` only where the behaviour differs from
  that: a `SetOnlyMapping` constant, a `SetUnsetMapping` constant, a `SetUnsetFieldsMapping` constant for a helper that takes the
  request fields instead of the setter methods, `ListValueUpdate("<mapperFunc>")`, `ListValueUpdateSetOnly("<mapperFunc>")`, or
  `AttributeMappedValueUpdate("<mapperFunc>")`, which maps the Terraform value to the SDK value and unsets the attribute when it is removed.
  A string that the object cannot unset gets `StringAttributeUpdateSetOnlyNotEmpty`, with the request field of its `SetSql` (`SetBody`). Declare `BooleanStringAttributeUnsetFallbackUpdate(<fallback>)` for a boolean string that is set to the fallback when the value is removed, because the object has no UNSET for it.
  `AttributeMappedValueUpdateSetOnlyAlways("<mapperFunc>")` and `IntAttributeWithSpecialDefaultUnsetFallbackUpdate("<fallback>")` set a value and never unset it.
  `IntAttributeUnsetFallbackUpdateWithZeroDefault(<fallback>)` sets an int to the fallback when it is removed. `StringAttributeUpdateSetOnly` sets a string that may be empty, with the request field.
  A `CustomUpdate` fills a SET attribute from a field of a nested block that cannot be updated itself, such as the OAuth client secret. When the ALTER has no UNSET block it gets the SET request only: `function(d, set)`.
  `SetValueUpdate("<mapperFunc>")` maps each element of a set and unsets the attribute when the set is empty, and `SingleBlockAttributeUpdate("<fillFunc>")` fills the request from the fields of a one-element block and unsets it when the block is removed. Both update a nested attribute as one value.
  `CustomUpdate("<function>")` calls `function(d, set, unset)` of package resources with the requests that hold the attribute, for an update that
  decides by other attributes or that sets another field with it, such as `wait_for_completion` with the warehouse size.
  The function does the whole update of the attribute.
  A helper is passed the setters of the request that holds the attribute, so an attribute in a named group of the SET or UNSET block
  is routed to that group's request without any change to the mapping. An object whose ALTER spec has a SET or UNSET block updates the
  attributes of those blocks and no others, so an attribute that a hook updates, such as a keyword clause, needs nothing. An attribute of
  a block that has no mapping and no deducible helper fails generation: give it an `UpdateMapping`, or `SkipUpdate` when another hook
  updates it. An `UpdateMapping` on an attribute that is in neither block fails too. `ForceNew` and `CreateOnly` are left out of set/unset.
  `SkipCreate` is not. An optional `NativeBool` with no mapping uses `BooleanAttributeUpdateSetOnlyBuilder`. A boolean-string whose default is
  `BooleanDefault` uses `BooleanStringAttributeUpdateBuilder`.
- `SkipUpdate` - leaves the attribute out of the generated `ApplySetUnset` and out of the deduction. Use it for an attribute of the SET or
  UNSET block that the update changes some other way, such as the accounts of a share, which a `BeforeAlter` hook adds and removes.
- `NativeBool` - an optional bool stays Terraform `TypeBool`. Without the mark, an optional bool is a boolean string.
  `Attribute.Classify()` ([classified_field.go](classified_field.go)) is that rule, with the int sentinel default; the resource
  schema, the deduced create and update helpers, and the test generators read it.
- `IncludeAliasedInTheDescription` - the resource description lists enum aliases. Without the mark, the description
  lists canonical values. Warehouse size sets it.
- `AdditionalDescription` - text appended to the generated description of an enum field or a collection of enums, after
  the list of values. Authentication policy, compute pool, and warehouse attributes set it.
- `RawDescription` - an optional bool keeps `Description` as written. Without the mark, a boolean string gets the
  `booleanStringFieldDescription` suffix ("Available options are ... "default""). Compute pool `initially_suspended` sets it.
- `RelatedResource` - the SSOT object whose Terraform resource the description links to, emitted as
  `relatedResourceDescription(<Description>, resources.<Name>)`. It is skipped for a collection element. A warehouse
  `resource_monitor` sets it.
- `StoredAsText` - the db column is text, and the plain kind stays the semantic type. For a bool, the paired-struct
  generator calls `BoolFromText` and converts the column with `strconv.ParseBool`. `BoolTrueValue` compares the column
  to that text, such as `Y`, `YES`, or `ON`, and requires `StoredAsText`. A page that says `Y` or `N` can still return
  `true` or `false`. Leave `BoolTrueValue` empty for that column and record the gap. A bool without `StoredAsText` is
  still db `bool`. Other generators ignore the mark.
  See [PairedStructs](../../sdk/generator/README.md#pairedstructs).
- `DiffSuppress` - a suppressor composed with inferred identifier and enum normalization, and with the derived
  output suppressor below. `ssot.SuppressStatement` stays manual. `ssot.SuppressShow` and `ssot.SuppressDescribe`
  still compose when set, including `WithKey`, and then derivation skips that kind. Nested combinations are
  flattened. Output strategies apply to fields, not collection elems. Statement suppression uses the resource's
  `DiffSuppressStatement` helper for strings, including string elems, and wraps the field description with
  `diffSuppressStatementFieldDescription` when a description is present. `ssot.SuppressAlways` ignores every diff.
  It stands alone and replaces inferred normalization, emitting `ignoreAlwaysSuppressFunc`.
- `Deprecated` - the schema `Deprecated` message. Empty means the attribute is not deprecated. The attribute stays
  on `Attributes`, so the schema, model builders, and resource assertions include it. `setStateToValuesFromConfig`
  leaves it out. It is not a CREATE or ALTER column unless it is also on those lists. `SkipCreate` leaves it out of
  generated create when the value is not sent.
- `FixedValue` - the constant this resource always sends. The user does not choose it. The schema field is
  computed, and SHOW drift suppression is skipped so a different value recreates the resource. A CREATE clause
  is emitted as that constant. Adaptive `warehouse_type` is `ADAPTIVE`. Interactive `warehouse_type` is
  `INTERACTIVE`; its CREATE does not repeat the clause because the object words are `INTERACTIVE WAREHOUSE`.
- `Computed` - the generator emits the field as computed-only: `Computed` and neither `Optional` nor `Required`.
  Drift tracking and output suppression skip it. Adaptive `warehouse_type` sets it.
- `ServerDefault` - Snowflake fills a describe-only field when the configuration omits it, and that value is not
  Terraform's empty value. The generator drift-tracks the field and suppresses a diff against `describe_output`.
  Optional scalar SHOW columns get the same treatment without this flag. `catalog_namespace` stays unset because
  Snowflake reports an empty namespace.
- `Validations` on an `AttrObject` attribute or an object `Elem` - rules over its `Children`. See [Validations](#validations).
- `Sensitive` marks the schema field sensitive.
- `SkipInSchema` - the SHOW/DESCRIBE schema generator (`WithSchema`) omits the column from the generated schema map
  and `ToSchema`; the key is dropped entirely (comment left in place). The column still participates in every other
  generator (assertions, SDK). This is the ssot equivalent of the old-list `SkipFields`.

Def files keep attributes as vars (`ComputePoolAttrs`) so `Columns` can point at them instead of restating snake_case
strings.

### Validations

`Validations []ssot.Validation` states which fields may or must be set together. `Object.Validations` covers top-level
attributes. `Attribute.Validations` covers the `Children` of an `AttrObject` attribute or of an object `Elem`. A parent may
have several validations, for example `ExactlyOneOf` over the key kinds and `Conflicting` over two flags beside them.

- `ssot.AtLeastOneOf(fields...)` - at least one field is set. SDK: `AtLeastOneValueSet`. Schema: Terraform `AtLeastOneOf`.
- `ssot.ExactlyOneOf(fields...)` - exactly one field is set. SDK: `ExactlyOneValueSet`. Schema: Terraform `ExactlyOneOf`.
- `ssot.Conflicting(fields...)` - at most one field is set. SDK: `ConflictingFields` for two fields and
  `MoreThanOneValueSet` for more. Schema: each field gets the others in Terraform `ConflictsWith`.

`.SchemaOnly()` on a validation leaves it out of the SDK and keeps it in the schema. Use it when the SDK would count a sent
value as unset, such as `BLOCKED_ROLES_LIST = ()`, an empty list that clears `pat_policy.blocked_roles_list`.

Fields are matched by `Name`, so a definition can name a var (`WarehouseAttrs.Generation`) or a child literal. Generated
checks list the fields in the parent's order (`Object.Attributes` or `Children`), not in the order of the call.

Validation rules (`ValidateObject` panics otherwise):

- The kind is one of the three above, and a validation names at least two fields, none twice.
- An object-level field is an optional attribute of the object that is not `SqlOnly`. A child-level field is a `Child` that
  is a field of the SQL struct (not a fixed text, not tags) and not `Required`.
- A child-level validation with no fields covers every such `Child`. It must be the parent's only validation, and the
  parent needs at least two such `Children`. An object-level validation always names its fields.
- A field is in at most one `AtLeastOneOf` and one `ExactlyOneOf`, because Terraform has one list of each. `Conflicting`
  validations may share a field, but not a pair of fields.
- Only an object attribute sets `Validations`.

Generation:

- SDK, object level. CREATE and a custom operation get the check over the Go fields of their clauses, and the Go field name
  is the one the clause gets, so `FieldName` renames it. `AtLeastOneOf` and `ExactlyOneOf` need all of their fields in the
  statement or none, and the generator panics on some. `Conflicting` covers the fields the statement has.
- SDK, child level. Each struct built from the parent gets the check over the fields it has, in `Children` order. A
  validation with fewer than two of them in the struct is skipped.
- Schema. A validation is emitted at the top level and under a chain of single objects, as paths from the resource root
  (`parent.0.child`). It is skipped under a set or a list of objects, and when any field is `SqlOnly`.

### Lists and nested objects

How an attribute models a collection or a nested object. The Terraform side (schema, model, resource) and the SDK side
(CREATE and ALTER query structs) read the same attribute, and neither needs a second definition.

- **List or set of scalars.** `Elem` is the scalar element attribute: a string, bool, int, enum, or identifier. A list of
  enums takes a `<Enum>ListItem` query struct in SQL. Create and update use `ListValueCreate` / `ListValueUpdate` with a
  hand-written per-element mapper.
- **Single object.** An attribute of type `AttrObject` with `Children` is one nested block, and one struct in SDK SQL.
  Terraform sees it as a list of at most one object. The resource attribute rule `single_object_is_list_of_one` makes it a
  `TypeList` with `MaxItems: 1`, and `MinItems: 1` when it is `Required`. The definition sets no `Min`, `Max`, or
  `Elem`. Its SQL is its own `CreateSql`, `ObjectParameter(Sql("REST_CONFIG ="), Parentheses())`, and each child has the
  `CreateSql` it needs. Generated create parses it with `singleBlockAttributeCreate` (`Attribute.IsSingleBlock()`). A single
  object that is a `SqlOnly` attribute is the same struct and is not a Terraform field. Schema-side
  [Validations](#validations) of its children use `name.0.child` paths.

  ```go
  {
      Name: "mfa_policy",
      Type: ssot.AttrObject,
      Children: []ssot.Attribute{
          {Name: "enforce_mfa_on_external_authentication", Type: ssot.AttrEnum, Enum: ...},
          {Name: "allowed_methods", Type: ssot.AttrSet, Elem: &ssot.Attribute{Type: ssot.AttrEnum, Enum: ...}},
      },
  }
  ```

  `Validations: []ssot.Validation{ssot.AtLeastOneOf()}` on the object requires one of its fields. Naming the fields
  narrows a rule for a struct whose other fields sit beside the choice, such as the enforcement flags next to a
  constraint name and the key kinds.
  A fixed text of its struct, such as `TYPE = OAUTH`, is a `SqlOnly` child with `StaticSQL`, in SQL position. It is not a
  Terraform field: `NestedFields()` skips it and `NestedSqlFields()` has it. Only SDK SQL reads `NestedSqlFields()`.
  The same holds for the `Children` of a list element.
  A `SqlOnly` child of an object element can also be a nested struct (`ObjectParameter(Sql("="), Parentheses())` with its own
  `Children`), for SQL that is nested deeper than the Terraform block. A child of the element that such a struct holds is
  written only inside it, so `client_policy` stays `{client_type, minimum_version}` in Terraform and is
  `CLIENT_TYPE = (MINIMUM_VERSION = '...')` in SQL. `EnumKeyword(NoQuotes(), Required())` writes an enum as a bare keyword
  (the driver name before its settings), `IdentifierListKeyword()` writes a list of identifiers with no name, in
  parentheses, and `StringListKeyword(Parentheses(), Sql("CLUSTER BY"))` writes a list of strings as a keyword.
  A `SqlOnly` child can also be a keyword (`BoolKeyword(Sql("('ALL')"), FieldName("All"))` is an optional flag
  with that text), a string keyword (`TextKeyword`), an identifier (`IdentifierKeyword`, with `FieldName` when the Go name is not the SQL text),
  or a predefined Go type (`PredefinedType("DataType")`).
  An attribute that a `SqlOnly` nested struct holds counts as listed in the CREATE sequence when the struct
  is: this is how an attribute that is a Terraform field is also the field of a struct that is not (`security_integrations`
  is the list of `SECURITY_INTEGRATIONS = ('ALL')` or `= (a, b)`, and `ssot.ExactlyOneOf()` requires one of the two).
- **Clauses that embed another SSOT attribute's struct.** Nested SQL that is defined once and reused (CREATE TABLE columns,
  ADD COLUMN masking policy, iceberg ALTER) is `PreexistingStructOf(&TableCreateColumnsAndConstraints, Parentheses(), Required())`.
  The generator builds the nested query struct from that attribute. `PreexistingStructOfUse` selects the SET or UNSET
  projection of the same attribute. An attribute with this clause is `SqlOnly`. On an `AttrList` attribute the field is a
  list of that struct; otherwise its `Type` is not read. Handwritten ALTER still calls `QueryStructFromAttribute` (or
  `QueryStructFromAttributeUse`) so tables and iceberg tables share the generated type.
  A list of strings is `StringListKeyword(Parentheses(), Sql("CLUSTER BY"))`: a keyword field of `[]string`. The attribute
  is a list or set of strings, and it can be a resource attribute (`cluster_by`).
  A struct this definition owns is an `AttrObject` with `Children` and `ObjectParameter()`. The generated struct is named
  after the object and the attribute (`Table` and `row_access_policy` give `TableRowAccessPolicy`, `Table` and `clone_point` give `TableClonePoint`). Other operations refer
  to that type. A `SqlOnly` child of it can be an identifier (`IdentifierKeyword`) or a value keyword (`ValueKeyword`: an
  enum, a string, a list of strings, or a list of objects). `QueryStructFromAttribute` builds the CREATE struct for a
  handwritten ALTER field so tables and iceberg tables can share it. `QueryStructFromAttributeUse` builds the SET or UNSET
  projection of the same attribute: SET and UNSET children set `SetSql` or `UnsetSql`, shared children set both `CreateSql`
  and `SetSql` to the same clause, and `FieldName` on the parent's SET/UNSET object clause names the generated struct
  (`TableSetAggregationPolicy`). SET/UNSET here are sibling ALTER actions (`SET AGGREGATION POLICY`), not fields of the
  properties `SET` block. `ObjectParameter` joins nested fields without commas; `Commas()`
  keeps them. `ArrowEquals()` writes `=>`.
- **List or set of objects.** The list attribute has `Elem` of type `AttrObject`, and the `Children` of that `Elem` are the
  object fields. Use `AttrObject` instead of `AttrList` with `Max: new(1)` for a single object; validation rejects a list of
  objects with `Max: new(1)`. `Attribute.NestedFields()` returns the
  fields and `IsObjectList()` tells a list of objects from a list of scalars, so generators ask the attribute for its fields
  and do not read `Children` or `Elem` directly.

  ```go
  {
      Name:     "storage_location",
      Type:     ssot.AttrList,
      Required: true,
      Elem: ssot.ObjectElem([]ssot.Attribute{
          {Name: "storage_location_name", Type: ssot.AttrIdentifier, IdentifierType: "AccountObjectIdentifier", Required: true},
          {Name: "storage_base_url", Type: ssot.AttrString, Required: true},
      }),
  }
  ```

  `Required`, `Min`, `Max`, `Description`, `ForceNew`, and the other settings of the block stay on the list
  attribute. The `Elem` carries the fields and, for SDK SQL, the element clause. `Children` is valid only on an object:
  validation panics when a list or set has `Children`, and an `AttrObject` with no `Children` or with an `Elem`.

  - SQL of the list is the list attribute's `CreateSql`: `ListOfObjects(Sql(text), Parentheses())`.
    `FieldName` with empty SQL writes the list with no prefix, as the column list of CREATE TABLE AS SELECT does.
  - SQL of one element is the `Elem`'s `CreateSql`: `ObjectParameter(...)`. `Parentheses()` puts each element in
    parentheses, through a generated `<Struct>Item` that holds the struct.
  - The struct is named after the object and the list attribute, so `ExternalVolume` and `storage_location` give
    `ExternalVolumeStorageLocation`, and its Request type follows.
    A nested struct is named after the object and the attribute, never the statement, so CREATE and ALTER SET that use the same
    attribute share one struct and one Request type. The generator keeps the first definition of a name, and generation panics when
    the same name is defined twice with a different shape (this check runs for interfaces built from ssot).
  - Each field's SQL is the `CreateSql` the child attribute already has, in `Children` order. A SqlOnly object that is
    also ALTER SET/UNSET uses `NestedSqlFieldsFor` so CREATE, SET, and UNSET keep different children. List elements stay
    CREATE-only.
  - Provider-like alternatives are variants of the element: `WithVariants(Variant("S3", &a, &b, ...), ...)` lists, for each
    one, the attributes it consists of, as pointers, in SQL order. Exactly one variant is set. A child that is in no variant
    is a field of the element itself.
- **String in Terraform, static SQL around it.** A string attribute whose SQL is fixed text around that string uses `WrapString(SQLBefore(field, sql), SQLAfter(field, sql))`. Each side is one static field, and `field` is unexported. The generated struct is named after the object and the attribute. The CREATE field is the camel-cased attribute name, and the string field inside the struct has that same name, as a keyword with no quotes. The static fields are not on the Request. SHOW and DESCRIBE stay the string. The SQL builder separates fields with spaces, so the punctuation stays in the static text and the statement is the middle field. A keyword only in front of the string, with no text after it, stays `PlainParameter`.
- **Block in Terraform, string in SQL.** An optional `AttrObject` with `SdkString` is one attribute that two sides read differently. The resource, model, and resource assertions read its `Children` as a nested block. CREATE, SET, UNSET, the SHOW and DESCRIBE columns, and their schemas and assertions read `SdkType()`, which is a string. Set `OptionalInShow` or `OptionalInDb` for the string column, and `SkipCreate`. Generated create, set, unset, and the set-state-from-config list skip a nested block, so ext code converts between the block and the string, while `show_output`, `describe_output`, and the recompute lists still watch it. The backup policy `schedule` and the alert `alert_schedule` use it. `ShowName` names the column and `FieldName` the SQL field when the attribute name differs, as `alert_schedule` reads the `schedule` column.
- **Object that is not a Terraform attribute.** A `SqlOnly` attribute of type `AttrObject` with `Children` is a nested SQL
  struct (`ENCRYPTION = (...)`, `UPDATE ... CREDENTIALS = (...)`). It is not in the schema, the resource, or the assertions.
  A variant or an ALTER block refers to it by pointer. A fixed text is a `SqlOnly` attribute with `StaticSQL`, and
  `WithCreateSql(&attr, clause)` is a copy of an attribute with another clause for the one place that needs it.
- **Generated create of a block.** A generated `ApplyCreateOptionals` parses an optional nested block with a generated
  `parse<Stem>` function. An `AttrObject` (`IsSingleBlock()`) calls `singleBlockAttributeCreate`, and a list of objects calls
  `listBlockAttributeCreate`. The block request is built like the object request, with the same deduction and templates:
  required fields are `sdk.New<Stem>Request` arguments in field order, and other fields use their deduced create helper on
  that request. Fields are read from `prefix+"<name>"`. The stem of a block is the parent stem plus the block name:
  `Widget` + `policy` + `limit` is `sdk.WidgetPolicyLimitRequest`. A set block is not parsed, because a set element has no
  index for the prefix. It uses the set rule of `CreateMapping`. A list block stays out of generated create when it is
  required or any field has no create mapping, including a required field the constructor cannot take or a `SkipCreate` field. Keep such a block
  in an ext `ApplyCreateOptionals`, or set `SkipCreate` on the block. Resource update generation (`ApplySetUnset`) skips nested
  attributes, unless the attribute's `UpdateMapping` updates it as one value (`AttributeMappedValueUpdate`), as a block that the SDK takes as a
  string does.
- **Where each part is used.** CREATE reads the list attribute through `Create.Clauses`. ALTER reuses the same element with
  `AlterParameterBlock(field, sql, &listAttr)` (`ADD STORAGE_LOCATION`), a `SqlOnly` object with
  `AlterKeywordBlock(field, sql, &object)`, or `AlterCommaSeparatedBlock(field, &object)` when the nested children
  are comma-joined (`DROP …, ADD …`). Enums on the children, on their clauses (`EnumOf`), and in variants are emitted
  with the object's enums. See [Generators](#generators) for the clause options.

[external_volume_def.go](defs/external_volume_def.go) is the reference: a list of objects with four provider variants, nested
`ENCRYPTION` and `CREDENTIALS` structs, static provider texts, and an ALTER `UPDATE` block.

### SHOW and DESCRIBE

`Attributes` cannot drive SHOW/DESCRIBE: more columns than settable fields, CREATE-only fields, renames, mixed Snowflake
order.

`OutputSpec.Columns` is membership and Snowflake order. Presence in `Columns` is the only SHOW/DESCRIBE membership.

Each warehouse variant declares its show in `Show.Columns`. `ShowGenericColumns` derives the union, which is the one paired SHOW: the base `Show.Columns`, then each `ShowVariants` column whose SHOW name is not there yet, in `ShowVariants` order. The first column of a name wins. `ShowPlainName` and `ShowVariants` on `Warehouse.BaseVariant` are plain structs emitted with DESCRIBE. Each one gets a projection on the paired SHOW struct: `As` plus the plain name with the object name removed, so `WarehouseRegular` is `AsRegular` and `WarehouseAdaptive` is `AsAdaptive`. When `ShowByID` is generated, the same suffix also emits `ShowByIDRegular` and `ShowByIDSafelyRegular`. `Show()` returns the union row, because one SHOW WAREHOUSES result mixes every variant.

### OptionalInShow vs OptionalInDb

- `OptionalInShow` - the SHOW/DESCRIBE SDK Go field is a pointer (`*string`, `*AccountObjectIdentifier`). SHOW schema
  generation prefixes `*` so `ToSchema` emits a nil-guard.
- `OptionalInDb` - the DB row is nullable (`sql.NullString`, …). Unused by SHOW schema generation. Live for the SDK
  paired-struct db and plain kinds. See [PairedStructs](../../sdk/generator/README.md#pairedstructs).

They are independent: a column can be optional in SHOW, in the DB row, both, or neither.

A list or set with `CustomParser`, `OptionalInDb`, and no `OptionalInShow` is a CSV column. The database field is `sql.NullString` and the plain field is a slice. An identifier element uses `IdentifierType`. An enum element uses the enum's SDK type name. Object assertions use that same plain type. The parser is `func(string) ([]T, error)`. A set uses the same paired-struct mapping as a list.

### Generators

Generated code stays short. When a template repeats a block of Go across objects, the block moves to a hand-written
helper (for example `showByIdErrorDiagnostics`, `handleThreeLevelHierarchyRenameIfEnabledWithEncoding`, or the datasource
`showOutputListSchema`) and the template emits one call. A choice that several templates make from the same flag, such as
whether Update moves parents (`HierarchyRenameParents`), is a method on the generator model. Sub-templates are the files of
`templates/sub_templates`. A file named `show_by_id_in_sdk.tmpl` is the template `showByIdInSdk`, and it needs no
registration.

#### Adapters

An adapter turns ssot objects into the input of one generator. What several adapters would otherwise interpret on their
own lives here once, so an adapter keeps only the translation into its generator:

- [output_columns.go](output_columns.go) - `Object.OutputColumns` gives each SHOW or DESCRIBE column as a `Column`, with
  its view (`ForShow` or `ForDescribe`), `genhelpers.Field`, Go field name, and output key. `Object.OutputStruct` is the
  SDK struct of an output.
- [generator_inputs.go](generator_inputs.go) - `AdaptOutputs` adapts each output a generator emits. `MergeByName`
  appends the adapted entries to the legacy ones, and panics when an object is in both: remove the legacy one.
  `MergeSharedByName` puts the adapted entries in place of the legacy ones of the same name. Use it only for legacy
  definitions that another generator reads too.
- `Attribute.Storage` ([storage_kind.go](storage_kind.go)) and `Object.IsResource` - how Terraform holds an attribute,
  and which objects the resource generators emit.
- `defs.ResourceParameters` and `defs.ParameterAttributes` ([resource_parameters.go](defs/resource_parameters.go)) - the
  catalog parameters that are resource attributes.

Add a helper here when a second adapter needs it. Until then it stays in the adapter.

`Generators` is per-object enablement, not an implicit `All()` feed. Each generator is one entry. SHOW and DESCRIBE are
settings of that entry. `WithSchema()`, `WithSdk()`, `WithShowOutputAssert()`, and `WithObjectAssert()` with no settings
enable nothing.

- `WithResource()` - resource generator (`make generate-resource`).
  See [Resource generator](#resource-generator). An object in `All()` is a resource-generation input when this call is present.
  Zero options still sets `Enabled`. Generation parts stay on the resource generator's per-object settings.
- `WithDataSource()` - data source generator (`make generate-datasource`).
  See [Data source generator](#data-source-generator). Zero options still sets `Enabled`.
  `WithAllGenerators` enables it, so a definition adds `WithDataSource(...)` only for options. `WithoutDataSource()` turns it off.
- `WithSchema(SchemaShow(), SchemaDescribe())` - SHOW/DESCRIBE schema generator (`make generate-show-output-schemas`).
  See [that README](../../schemas/gen/README.md). `SchemaShow(SchemaShowManualFields(&attrs.Tables))` copies
  `ManualFields` from the old show schema def. The argument is the same `*Attribute` that sits in `Show.Columns`. The
  key stays in the generated schema map, and its mapping line is not generated — `*_ext.go` must implement the
  generated `additionalSchemaMapper[T]` stub instead. `SchemaDescribe(SchemaDescribeManualFields(&attrs.Password))`
  is the describe-side copy. `Variant.SchemaShowFromBase` reuses the base's SHOW schema: no `Show<Variant>Schema` or
  `<Variant>ToSchema` is generated, and the variant resource uses `Show<VariantOf.Name>Schema` and
  `<VariantOf.Name>ToSchema`. See [Variants that reuse the base SHOW row](#variants-that-reuse-the-base-show-row).
- `WithModel()` - resource config model builders (`make generate-resource-model-builders`).
  See [that section](../../acceptance/bettertestspoc/README.md#adding-new-resource-config-model-builders). Fields come
  from `Attributes` and identity, not from [SHOW and DESCRIBE](#show-and-describe) `Columns`. Types are
  in [attribute.go](attribute.go). An optional bool is stored as a boolean-string; the extra setter takes the ssot type.
  `fully_qualified_name` is not emitted. `WithModel(ModelRequestType(&attrs.StorageLocation, "[]sdk.StorageLocationRequest"))`
  supplies the constructor parameter type for a Required nested-block attribute (a list or set of objects): there is no
  mechanical mapping from a nested block to a concrete Go request type, so the generator cannot build one on its own.
  This is the ssot equivalent of the old-list `complexListAttributesOverrides`, scoped to this object instead of by
  resource name. Without it, a Required nested-block attribute stays a stub (`WithModel()` omitted entirely, as
  `CatalogIntegrationIcebergRest` does) since the constructor parameter would otherwise have no type.
  `WithModel(ModelMultiline(&attrs.CopyStatement))` marks string attributes whose config model builder emits
  `MultilineWrapperVariable`. This is the ssot equivalent of the old-list `multilineAttributesOverrides`, scoped to
  this object. The argument is the same `*Attribute` that sits in `Attributes`, and it must be a string.
- `ComputedAttributes` are included in generated resource assertions, never in the config model, and never in CREATE/ALTER.
  A computed attribute that is also a SHOW column is generated natively: its `Name` matches a column in `Show.Columns`
  (like `SetConfigFields`) and it needs a `Description`. Reuse the SHOW attribute itself, so the description lives in one place. The resource generator then emits it
  into the attributes schema as `Computed: true` (no `Optional`, so it does not require an Update), and Read sets it
  from the SHOW row in a generated `<prefix>SetComputedFields`. It must be a scalar, and the object needs
  `ShowByIdSafelyInSdk`. A computed attribute that is not a SHOW column (a DESCRIBE-only field such as `catalog_source`)
  is still added by the schema ext and set by the ext hooks.
- `WithResourceAssert()` - resource assertions (`make generate-resource-assertions`).
  See [that section](../../acceptance/bettertestspoc/README.md#adding-new-resource-assertions). Fields come from
  `Attributes` and identity, not from [SHOW and DESCRIBE](#show-and-describe) `Columns`. Types are
  in [attribute.go](attribute.go). An optional bool is stored as a boolean-string; the extra method takes the ssot type.
  `fully_qualified_name` is emitted.
- `WithShowOutputAssert(ShowOutputShow(), ShowOutputDescribe())` - resource show output assertions (
  `make generate-resource-show-output-assertions`).
  See [that section](../../acceptance/bettertestspoc/README.md#adding-new-resource-show-output-assertions). Fields come
  from [SHOW and DESCRIBE](#show-and-describe) `Columns`, not from `Attributes`.
  `ShowOutputShow(ShowOutputShowSkipFields(&attrs.Tables))` copies `SkipFields` from the old show def. The argument is
  the same `*Attribute` that sits in `Show.Columns`. The column stays in `Columns`, and `Has*` is not generated.
  `ShowOutputDescribe(ShowOutputDescribeSkipFields(&attrs.Password))` is the describe-side copy.
  `Variant.ShowOutputShowRowFromBase` makes a variant whose SHOW row is the base type generate only the
  constructors `<Variant>ShowOutput` and `Imported<Variant>ShowOutput`, which return the base's assertion type. Without it
  the assertion is named after the variant.
  See [Variants that reuse the base SHOW row](#variants-that-reuse-the-base-show-row).
- `WithObjectAssert(ObjectAssertShow(), ObjectAssertDescribe())` - Snowflake object assertions (
  `make generate-snowflake-object-assertions`).
  See [that section](../../acceptance/bettertestspoc/README.md#adding-new-snowflake-object-assertions). Fields come
  from [SHOW and DESCRIBE](#show-and-describe) `Columns`, not from `Attributes`. `StoredAsText` is ignored. A bool stays
  `bool`. A list or set of enums is `[]string` in a SHOW assertion and in a columnar DESCRIBE assertion.
  `SdkDescribeDetails` stores that list as a slice of the enum, and the DESCRIBE assertion uses that slice.
  A SHOW plain-only column uses its plain kind, with the `sdk.` prefix, so `Has*` is generated for that field. `ObjectAssertShow(ObjectAssertShowSkipFields(&attrs.Tables))` copies `SkipFields` from the old show def. The
  argument is the same `*Attribute` that sits in `Show.Columns`. The column stays in `Columns`, and `Has*` is not
  generated. `ObjectAssertDescribe(ObjectAssertDescribeSkipFields(&attrs.Password))` is the describe-side copy.
  `ObjectAssertShow(ObjectAssertShowNestedField(&attrs.Locations))` copies `NestedAssertFields` from the old show def.
  The attribute is the one that sits in `Show.Columns`. The column gets `Has<Field>With(...)` taking the nested
  assertion type instead of a plain `Has*`. A nested column has only a placeholder scalar `Elem`, so the assertion type
  cannot be derived from it, and the SDK field's Go type defaults for a list or set to `[]sdk.` + the object `Name` + the column name in camel case with
  one trailing "s" dropped + `Details` (`storage_locations` on `ExternalVolume` is
  `[]sdk.ExternalVolumeStorageLocationDetails`). An object column defaults to `sdk.` + the object `Name` + the column key in camel case + `Details`, and a pointer when the column is not required.
  Pass `ObjectAssertNestedGoType("[]sdk.Other")` when the default does
  not match. `ObjectAssertDescribeNestedField` is the describe-side copy.
  A DESCRIBE assertion uses `sdk.<Object>Details` and fetches through `testClient.<Object>.Describe`.
  `ObjectAssertDescribe(ObjectAssertDescribeMethod("DescribeDetails"))` fetches through `testClient.<Object>.<method>` when the helper is not `Describe`.
  `ObjectAssertDescribe(ObjectAssertDescribeFromBase("DescribeAwsGlue"))` fetches through `testClient.<VariantOf.Name>.<method>`. The details type stays `sdk.<Object>Details`.
  Identified rows provide `ID()` in SDK extensions when it is not generated.
  `ObjectAssertDescribe(WithNoIdentifiableObject())` suppresses the fetch constructor when `Describe` returns a
  slice and the row has no `ID()`. `Variant.ObjectAssertShowRowFromBase` reuses the base's SHOW object assertion: no `<Variant>`
  assertion is generated, and tests assert the variant through the base's (`testClient.<VariantOf.Name>.Show`).
  See [Variants that reuse the base SHOW row](#variants-that-reuse-the-base-show-row).
  `Variant.ObjectAssertShowFromBase` set to `ShowByIDAdaptive` fetches through
  `testClient.<Variant.Of.Name>.ShowByIDAdaptive` and keeps `sdk.<Variant>` as the row. `Object.ShowFromBase` resolves that
  client from `Variant.Of`. The object type constant is `sdk.ObjectType<Variant.Of.Name>`. The SHOW generator stays on.
  These are settings of the variant, and the SHOW generator stays the switch that emits the artifact.
- `WithObjectParametersAssert()` - Snowflake object parameters assertions (
  `make generate-snowflake-object-parameters-assertions`).
  See [that section](../../acceptance/bettertestspoc/README.md#adding-new-snowflake-object-parameters-assertions).
  Parameters come from the [catalog](defs/parameters.go) entries for the object's `ParameterLevel()`, not from
  `Attributes`. Constants are `sdk.<Name>Parameter`. A variant uses `VariantOf.Name` for the constant and the object
  type. `Object.ParameterAssertionNames` returns those names. The catalog level stays `ParameterLevel()`.
  Turn it on only for an object that has parameters. An object is selected only when the flag is on and the generator's
  own filter accepts it: the catalog has entries at `ParameterLevel()` (`selectsForParameters` in the plug). An object
  without parameters is skipped even when the flag is on, for example through `WithAllGenerators`, but the definition
  should not enable it. `defs.SelectObjects(enabled, selects)` is the shared `All()` loop. The filter
  is one rule per generator, not a per-object setting. Catalog entries are not enough: the SDK also needs the
  `sdk.<Name>Parameter` type and constants, or the generated file does not compile. `Table` has catalog entries and no
  SDK constants, so it stays off until they exist.
- `WithResourceParametersAssert()` - resource parameters assertions (`make generate-resource-parameters-assertions`).
  Turn it on only for an object that has parameters.
  See [that section](../../acceptance/bettertestspoc/README.md#adding-new-resource-parameters-assertions).
  Parameters come from the same catalog entries, and constants are `sdk.<Name>Parameter`. The two switches are
  independent. Leave the handwritten entry while only one of them is opted in.
- `WithSdk(SdkShow(), SdkDescribe(), SdkDrop(), SdkCreate(), SdkAlter())` - SDK paired structs, DROP, CREATE, and ALTER (`make generate-sdk`).
  See [PairedStructs](../../sdk/generator/README.md#pairedstructs). Show and Describe fields come
  from [SHOW and DESCRIBE](#show-and-describe) `Columns`, not from `Attributes`. `SdkDescribeIdentifierOverride(kind)` makes the DESCRIBE `name` a required identifier of that Go type, such as `ObjectIdentifier`, when DESCRIBE accepts more than one kind of identifier (an outbound share name or an inbound `<provider_account>.<share_name>`); the interface method keeps the identifier type of the object. `SdkDescribePlainOnlyField(name, kind)` adds a field that is only on the DESCRIBE plain struct. `name` is the Go field name and `kind` is its type, as in `PlainOnlyField`. It is not a column. `convert` skips it. `additionalConvert` in the SDK ext file fills it, unless `SdkDescribeDetailsFromIdentifier()` copies every plain-only field, in which case that hook is omitted. See [SHOW and DESCRIBE](#show-and-describe).
  `SdkShowOptionalOn()` adds the optional `ON` clause, after `IN` and before `STARTS WITH`.
  `SdkShowOptionalOnWithApplication()` adds the optional `ON` clause for `ACCOUNT` or `APPLICATION <name>` (`sdk.OnWithApplication`), at the same place. SHOW rejects a value that sets both or neither (`validate()` of `sdk.OnWithApplication`). It cannot be combined with `SdkShowOptionalOn()`, and the data source gets an `on` block with `account` and `application`.
  `SdkShowResultFilterHook()` makes the generated `Show` drop each row for which `excludeFromShow()` returns true, a method
  of the SHOW row that the SDK ext file implements. `SdkShowPlainOnly(&attr, kind)` marks a SHOW column as only on the plain
  struct, with Go type `kind`. `attr` is the same `*Attribute` that sits in `Show.Columns`: the column stays there for the
  schema and the assertions, the SHOW row does not read it, and `additionalConvert` fills the field. A string column with
  `ManualConvert` is skipped by `convert` the same way, and so is an identifier column or a list of identifiers with `ManualConvert`. An identifier column that is neither `OptionalInShow` nor `OptionalInDb` maps as a required db string. `OptionalInDb` is live for the mapped
  db and plain kinds. `StoredAsText` selects `BoolFromText` for a bool. A bool without the mark is still db `bool`.
  Other generators ignore the mark. See [Attribute](#attribute).
  `SdkShowByIDFromIdentifier()` is for a SHOW that does not return an identifier column, such as SHOW DATABASE
  ROLES, which has no database column. The generated `ShowByID` then copies the plain-only identifier fields from
  the id onto the row it found, the way `SdkDescribeDetailsFromIdentifier()` does for DESCRIBE.
  `SchemaObjectIdentifier` copies `DatabaseName` and `SchemaName`, and `DatabaseObjectIdentifier` copies
  `DatabaseName`. Each copied field is a `SdkShowPlainOnly` column of kind `string`, at least one is present, and
  every plain-only field is one of those names. `additionalConvert` is then not generated. The ShowByID filters
  must include an IN kind (`SdkShowByIDIn`, `SdkShowByIDExtendedIn`, or `SdkShowByIDExtendedInWithoutSchema`), so
  the row found belongs to the id's container, and `SdkShowByIDPredicate` must stay empty or name, because the
  copied fields are still empty when FindFirst runs. `Show` itself leaves those fields empty, so `ID()` on a row
  from `Show` is not a usable identifier. A custom interface method named `ShowByID` or `ShowByIDSafely` conflicts
  with the option. `SdkDrop()` builds DROP from `Name`: `DROP`, the
  uppercase words, `IF EXISTS`, and the name. `SdkDropDoc()` overrides the default DROP doc URL. `SdkDropSafelyHook()`, `SdkDropSafelyForce()`, and
  `SdkDropCascadeRestrict()` are settings of that call. `SdkDropCascadeRestrict()` adds optional `CASCADE` and
  `RESTRICT` and marks those fields as conflicting. The hook body stays in the SDK ext file. `SdkCreate()` builds
  CREATE from `Name`: `CREATE`, optional `OR REPLACE`, `Create.KeywordsBefore`, the uppercase words, `IF NOT EXISTS`,
  and the name, then `Create.Clauses`. `SdkCreateWithoutOrReplace()` and `SdkCreateWithoutIfNotExists()` leave those
  clauses out. When both clauses are
  present they are marked conflicting. `Object.Validations` add their checks (see [Validations](#validations)).
  `SdkCreateAdditionalValidations()` adds that validation call. `SdkShowAdditionalValidations()` marks the SHOW query struct the same way. `SdkAlter()` builds
  ALTER from `Name`: `ALTER`, the uppercase words, `IF EXISTS`, and the name, then [`Alter`](object.go) in list order.
  `SdkAlterWithoutIfExists()` and `SdkAlterWithoutExactlyOneValueSet()` leave those pieces out.
  `SdkAlterSetAdditionalValidations()` marks the `SET` struct. `SdkAlterSetList()` makes that `SET` a list with no
  parentheses. Without it, `SET` is a keyword. `Create` is a [`CreateSpec`](object.go). `Alter` is an
  [`AlterSpec`](object.go): action keywords, `RenameTo`, `SwapWith`, `SET`, `UNSET`, list assignments, `SET TAG`, and
  `UNSET TAG` are entries, so a keyword can follow the tag clauses.   `AlterKeywordNotExactlyOne` leaves a keyword out of
  `ExactlyOneValueSet`. `AlterList` is a parentheses list with no equals, one exactly-one branch, and `ValidIdentifier`
  on each element. It does not spell a list that comes before its keyword. `Reverse()` on that list parameter prints the values first, such as `ADD "db1" TO ALLOWED_DATABASES`. The Go field name still comes from the SQL text (`ToAllowedDatabases`). `FieldName` sets a different Go name and leaves the SQL text as the prefix. An empty SQL text with `FieldName` omits the prefix. A list without `FieldName` still takes an empty text as the uppercase attribute name. `AlterKeywordList(field, sql, itemType)` is a keyword list in parentheses with no comma and no identifier
  check, such as `MODIFY CONDITION EXISTS`. `AlterPlainText(field, sql)` is an optional unquoted value with no equals, such as
  `MODIFY ACTION`. `SdkAlterAdditionalValidations()` marks the ALTER query struct. `RenameTo` and `SwapWith` use the
  object's `IdType` and get `ValidIdentifierIfSet`. The attributes of the SET and UNSET blocks are passed to `AlterSet` and `AlterUnset`, directly or in groups. [`Tags`](attribute.go) is the
  optional `TAG` clause (a [`TagsClause`](sql_clause.go) entry) and belongs on `Create.Clauses`, not on `KeywordsBefore`. [`Parameters`](attribute.go) (a `ParametersClause` entry) spreads
  the parameter catalog for `ParameterLevel()`. `ShowParametersDetails` also takes the `ParameterLevel()` of each variant
  (`ShowParametersLevels`), because a base and its variants share one SHOW PARAMETERS. ALTER SET and UNSET stay `ParameterLevel()`. The union is emitted in catalog order, and a name already present is kept once. CREATE does not
  take those levels.
  CREATE and SET use `WithParameters`. UNSET uses `WithParametersUnset`. `AtLeastOneValueSet` lists those parameter
  fields first, then the other fields in the struct.
  An identifier parameter gets `ValidIdentifierIfSet` on CREATE and SET. An identifier keyword gets `ValidIdentifier` when required and `ValidIdentifierIfSet` when optional. A required list parameter gets `ValidateValueSet`. A required list of identifiers gets `AtLeastOneValueSet` and `ValidIdentifier`. Comment stays an attribute clause beside that
  entry. Clause shape is `CreateSql`, `SetSql`,
  and `UnsetSql` on [Attribute](attribute.go). A zero create or set clause uses the attribute type. A zero unset clause is a bool keyword. Leave a clause unset when the explicit value equals that default. An explicit SQL text that is the uppercase attribute name, and a FieldName that is the camel-cased attribute name on a clause whose empty field name is that camel case, are the same kind of restatement. A nested attribute keeps an explicit clause when dropping it would drop the attribute from that statement. A typed variant field leaves the clause unset and uses that default. The variant list places it. A field with no type default, such as static SQL, still writes its clause. [`Test_DefinitionsOmitDefaultAttributeValues`](defs/explicit_defaults_test.go) fails when [`defs.All()`](defs/all.go) restates one of these defaults, or restates `ShowName`, `OutputSchemaKey`, `ShowEnum`, `ShowString`, `DescribeString`, `DescribeEnum`, `DescribeDetailsName`, `BaseVariant.ShowPlainName`, `SdkCreateRequestObjectName`, `Variant.CreateName`, or `Variant.AlterName`. An empty `DescribeDetailsName` is `Name` plus `Details`. An empty `ShowPlainName` or `SdkCreateRequestObjectName` is `Name`. An empty variant entity name is the base object's type words. `AsParameter()` on an object clause writes the nested struct as a parameter field (`NAME = (...)`) instead of a list. Without it, the clause is a list: `Parentheses()` and SQL text put that word before the fields, such as `IF (EXISTS (...))`. `PlainParameter()` is a parameter with no quote tag, for an attribute whose type default adds one (an enum gets `no_quotes`). `Clause` applies
  functional options on top of that default. A zero unset clause is a bool keyword. Leave the attribute out of the UNSET block
  to omit it, or set `UnsetSql` to a parameter clause to unset by setting a value. A list or set whose element is an enum uses
  an item query struct named after that enum, with `ListItem` appended. Its field is `Value`, a required single-quoted
  keyword.
  `MustParentheses()` on `ListParameter` writes `must_parentheses`. An empty list stays in the statement as `NAME = ()`.
  Without it, an empty list is omitted.
  `AlterText(sql)` is an optional single-quoted value with no equals, such as `REMOVE STORAGE_LOCATION 'name'`.
  `StringListKeyword(Parentheses(), NoComma(), Sql("EXISTS"))` is a keyword list of strings in parentheses with no comma, such as `EXISTS ( <condition> )`. Without `NoComma()` the items are joined with commas.
  `WrapString(SQLBefore(field, sql), SQLAfter(field, sql))` is a string attribute whose CREATE field is a helper struct: one static field, the string, then one static field. The CREATE field name is the camel-cased attribute name. SHOW and DESCRIBE stay the string. See [Lists and nested objects](#lists-and-nested-objects).
  `AlterParameterBlock(field, sql, &attr)`, `AlterKeywordBlock(field, sql, &attr)`, and
  `AlterCommaSeparatedBlock(field, &attr)` are optional nested blocks. `Block` is the nested struct; `BlockJoin` is how
  its children are joined on the ALTER field: a parameter clause, a keyword (space-join), or comma-separated with no
  parentheses. `attr` is a list of objects, and the block is one of its elements, with the same struct as in
  CREATE (`ADD STORAGE_LOCATION`), or a SqlOnly object attribute whose `Children` are the fields and whose `CreateSql` are
  the field clauses (`UPDATE`). All three are branches of `ExactlyOneValueSet`.
  A block whose field equals the `FieldName` of the SqlOnly object's `SetSql` or `UnsetSql` embeds that projection
  (`NestedSqlFieldsFor`) instead of the CREATE struct, so one attribute serves CREATE and the sibling ALTER actions:
  `AlterKeywordBlock("SetAggregationPolicy", "", &aggregationPolicy)` is `TableSetAggregationPolicy`. The same `FieldName`
  names the struct `QueryStructFromAttributeUse` builds.
  A list of objects, its variants, and its nested structs are described on the attributes: see
  [Lists and nested objects](#lists-and-nested-objects). A `Clause(...)` on a child takes `Sql`, `Required`, `FieldName(name)`
  for the Go field name, and `EnumOf(enum)`. An identifier child with a parameter clause is quoted text. `AllowEmpty()` on a
  string parameter makes the SDK field `StringAllowEmpty`, which takes an empty string and quotes itself, so SET can clear it.
  A SET block that changes part of a nested struct is a `SqlOnly` object in the SET block with a `SetSql` object clause and the changed
  fields as `Children`.
  When `SdkCreate()` or `SdkAlter()` is off, that call stays in the def. A variant does not set `SdkCreate()` or `SdkAlter()`. Calling either on a variant panics. `SdkCreateForVariants()` emits
  each variant CREATE as a method on the base interface. The variant fills `Create` (`Doc`, clauses,
  `AdditionalValidations`, and `WithoutOrReplace`). Variant CREATE includes `OR REPLACE` and `IF NOT EXISTS`. Set `Create.WithoutOrReplace` when the page has no `OR REPLACE`. A non-variant that sets it panics. The base uses `SdkCreateWithoutOrReplace()` for the same omission. The SQL object words are `Variant.CreateName`, or the base type words when that override is empty. A fixed value is an `SqlOnly` attribute with `StaticSQL` in that clause list. The variant `Name` starts with the base `Name`. The method name is `Create` plus the rest of that name, so `ReplicationGroupSecondary` is `CreateSecondary`. The query
  struct name is `Create` plus `Variant.RequestObjectName`, or `Create` plus `Name` when that stem is empty. Set the stem when the struct should not use the full variant name: `SecondaryReplicationGroup` yields `CreateSecondaryReplicationGroup`. `SdkAlterForVariants()` emits each variant ALTER the same way.
  The variant fills `Alter` (`Doc`, clauses, and `AdditionalValidations`). Variant ALTER includes `IF EXISTS` and exactly one clause. SQL words are `Variant.AlterName`, or the same base default.
  The method name is `Alter` plus the rest of the variant name. The query struct name is `Alter` plus
  `Variant.RequestObjectName`. SET and UNSET structs, and an ALTER block, are named from the object that owns the ALTER: the variant `Name` plus `Set`, `Unset`, or the attribute name. A suspend block on `ReplicationGroupSecondary` is `ReplicationGroupSecondarySuspend`.
  TODO [next PRs]: the same switch for variant SHOW/DESCRIBE. `SdkCustomOperations()` emits
  [`CustomOperations`](custom_operation.go) from one call, in slice order. Place that call after the dedicated operation
  methods and before custom interface methods. The generated interface lists every operation, then the custom interface
  methods, so a custom operation stays with the operations. Reordering in the generated SDK is expected while objects
  are aligned. When the setting is off, the custom operation stays in the SDK def. `SdkCustomInterfaceMethods()` emits
  [`CustomInterfaceMethods`](custom_interface_method.go) from one call, in slice order. Each entry is an interface
  declaration. The body stays in the SDK ext file. `ctx` is always first and is not listed. A nil parameter slice is
  `id` of `IdType`. A non-nil slice is the parameter list. An empty parameter `Kind` uses `IdType`. An empty return
  slice is `error`. An empty doc emits no comment.
  When the setting is off, the method stays in the SDK def. `SdkShowParameters()` emits `ShowParameters` as that kind of
  declaration: an empty doc, `id` of `IdType`, and returns `[]*Parameter` and `error`. The body stays in the SDK ext
  file. `SdkShowParametersDetails()` emits `ShowParametersDetails` and the `{Name}ParametersDetails` struct. The fields
  come from `ParameterLevel()` plus the level of each variant. The generated body calls `ShowParameters`.
  When either setting is off, that call stays in the SDK def. `SdkSuspendIfStarted()` emits `SuspendIfStarted` from
  `SuspendForAlter`; the body is generated. `SdkDefineFromSsot()` defines this object's SDK
  interface from this ssot object alone. The interface contains the operation parts whose flags are on. An object
  without it stays on the handwritten SDK def. An object that already has one does not set this flag. It replaces one
  operation at a time with the matching `FromObject` call. See [Adding a new entity](#adding-a-new-entity).

Fill `Show` / `Describe` first; enable the matching SHOW or DESCRIBE setting when the lists are ready. Enabling SHOW or
DESCRIBE schema generation, show output assertions, Snowflake object assertions, or SDK paired structs without `Columns`
panics. Enabling `WithModel()` or `WithResourceAssert()` without `Attributes` is allowed when the object only needs
identity.

### Assumptions

Rules a generator may rely on. The calls are in [Generators](#generators). Types are in [attribute.go](attribute.go).

#### Imports

`pkg/internal/ssot` may import `pkg/internal/genhelpers` and other `pkg/internal` helpers. [defs](defs) may import
`pkg/internal/ssot` only.

ssot must not import `pkg/sdk`, `pkg/resources`, `pkg/schemas`, `pkg/acceptance`, or any generator package. Generation
behavior stays in the generator. ssot holds the written object. `IdType` has no `sdk.` prefix.

Generator defs may import `ssot/defs` as `ssotdefs`. A generator may import `ssot` and `ssot/defs`. That import points
one way.

#### Resource generator

[`defs.All()`](defs/all.go) is the set of objects in ssot. The resource generator (`make generate-resource`) walks that
slice and keeps objects with `WithResource()` on. An object without that call is left out. `WithResource()` with no
options still sets `Enabled`.

A subtemplate calls the ext function by default (`ExtCall`). Set that hook to `Generated` to take the step from the
template. Until the subtemplate body is written, generation panics through `Unimplemented`. Each hook is switched on its
own, with its `With` option. See [resource_hooks.go](resource_hooks.go). `DropSafelyInSdk` defaults to omitted, which
keeps `DeleteExt`. Set it to `Generated` to emit `Delete` and point `DeleteContext` at that function. `Delete` calls
`ResourceDeleteContextFunc` with `sdk.Parse` plus the object `IdType`. An object with `PreviewFeature` wraps that `DeleteContext` in
`PreviewFeatureDeleteContextWrapper` using `previewfeatures.<Name>Resource`.

`Constructor` generates the resource constructor values that otherwise live in the object's `*_ext.go`: the description and
the create, read, update, delete, and import contexts. It defaults to `ExtCall`, which keeps those ext values, and
`PreviewFeature` adds the preview wrappers and the preview mark. `Generated` also turns on `DropSafelyInSdk`, so the
`Delete` function is generated too. The generated description is `Resource used to manage <plural words>. For more information, check [<words> documentation](<CREATE doc>).`
`Object.ResourceDescription` replaces that text and keeps the preview mark in front of it. It is allowed only with a
generated `Constructor`. `Generated` needs `IdType` and `ShowByIdInSdk`. Every resource object uses it except `Table`,
`BackupSet`, and `PostgresMirror`, which keep a custom read or importer in ext. `Table` and `BackupSet` still generate
`Delete` with `DropSafelyInSdk`.

`ShowOutputSet`, `DescribeOutputSet`, and `FqnSet` default to `Generated`. They emit the `d.Set` call for `show_output`,
`describe_output`, and `fully_qualified_name` from the generated `schemas` mappers and the id. `ExtCall` calls
`<name>ShowOutputSetExt(d, <name>)`, `<name>DescribeOutputSetExt(d, <name>Details)`, or `<name>FqnSetExt(d, id)`. Each
returns an `error`. `Omitted` drops the call. A resource does not list these hooks to opt in. `ShowOutputSet` is omitted by default when
`ShowOutputSchema` is omitted. `DescribeOutputSet` is omitted by default when `DescribeInSdk` or `DescribeOutputSchema`
is omitted. `SetDescribeOutput` does not omit it, so that ext only sets what the generated call does not. Warehouse omits `ShowOutputSet` itself because its
`SetConfigFieldsExt` sets it.

`WithSetFieldsNotSetByRead(Generated())` emits the Import step that sets the identifier fields from the parsed id: `name` for an
account object, `database` and `name` for a database object, `database`, `schema` and `name` for a schema object. Read writes
every other field after the import. Import then ignores the SHOW row, so `ShowByIdInSdk` assigns it to `_`, and the
`importPermissiveMode` variable is not declared. Any other `IdType` panics. `ExtCall` keeps `<prefix>SetFieldsNotSetByReadExt`,
for an import that sets more than the identifier.

`WithSetDescribeOutput(Generated())` emits a `d.Set` in Read for every required attribute that is a DESCRIBE column and not a
SHOW column, such as the body of a policy. The generated external changes do not track a required attribute, so Read copies
the DESCRIBE value on every read. It needs `DescribeInSdk` and `DescribeFailRead`, and supports plain string columns only; any
other column panics. `ExtCall` keeps `<prefix>SetDescribeOutputExt`.

`BeforeCreate` is `Omitted` by default. `WithBeforeCreate(Generated())` adopts an object that Snowflake creates itself
instead of creating it. List those names in `IdentityNamesCreatedBySnowflake`, such as `PUBLIC` for a schema. When the
identity name matches one of them, ignoring case and outer spaces, and `ShowByID` finds the object, the generated code
sets the id, runs the generated `Update`, and returns, so CREATE is skipped. A missing object falls through to CREATE, and
any other error is returned. The object needs the identity schema and an ALTER spec, so that `Update` exists.
`ValidateObject` panics when the names and the hook do not go together. The model keeps one field per kind of step in
`BeforeCreateSteps` ([model.go](../../resources/gen/model.go)), with one block in `before_create.tmpl`; another kind of
step before create adds a field and a block. Any other before-create behavior stays `ExtCall`.

`AfterShowById` is `Omitted` by default. It runs in Read right after `ShowByIdSafelyInSdk`, as
`<prefix>AfterShowByIdExt(ctx, d, meta, id, <prefix>) diag.Diagnostics`. It may change the SHOW row (for example to
complete a column that SHOW truncates) before the external changes, `show_output` and the config fields use it. An
error stops Read. Warnings are collected and returned by Read, which is the only hook that makes Read return warnings.
Only `ExtCall` is supported.

`AfterCreate` and `AfterAlter` are `Omitted` by default. They run after `SetId` and after the alters, and their
diagnostics (usually warnings) are added to the final Read. Use them for a step that must not drop the object from
state when it fails, such as resuming a created object.

`AfterCreate` can be set to `Generated()`. The generator infers the condition and the action from the object:

- Mark an attribute that CREATE cannot set with `SkipCreate` and `SetAfterCreate`. Only `NativeBool` attributes are
  supported for now. To set another type after create, extend the generated AfterCreate with a new kind of step: a list
  in `AfterCreateSteps` ([model.go](../../resources/gen/model.go)) and a block in `after_create.tmpl`.
- Link the ALTER keywords of the object to the values of that attribute with `AlterKeywordFor`, for example
  `AlterKeywordFor(&AlertAttrs.Enabled, true, "RESUME")` and `AlterKeywordFor(&AlertAttrs.Enabled, false, "SUSPEND")`.
  The SDK sees plain keywords; the resource generator reads the links.

After `SetId`, the generated code calls the keyword linked to `true` when the attribute is true. CREATE leaves the object
in the false state, so the `false` link is not used after create; the alter hooks will use both. A failure is only a
warning, because the object already exists, and it is added to the final Read. It needs no `d.Partial(true)`: that only
changes what Terraform saves when the function returns an error, and the final Read stores the attribute from Snowflake
(`enabled` is false while the alert stays suspended), so the next plan shows the difference and applies it. An error
would instead taint an object that was created. `SkipCreate` alone is not enough,
because an attribute can also be left out of the generated create when ext code puts it into CREATE, as `alert_schedule`
does.

`ValidateObject` panics when `Generated()` has no `SetAfterCreate` attribute, when a `SetAfterCreate` attribute has no
keyword linked to `true`, and when a link points to something that is not a `NativeBool` attribute of the object.
`ExtCall` is still the way to write any other create behavior. `BeforeCreate`, `BeforeAlter`, and `AfterAlter` are not
generated yet.

The constructor emits `UpdateContext` only when a field can change in place. An identity field counts when its ForceNew
flag is off. An attribute counts when `ForceNew` is off. An ext identity schema, an attributes-schema extension, an
attributes modification, or parameters attributes count, because those fields are not visible on the model. When nothing
counts, `Update` and `UpdateContext` are left out. The provider rejects an Update function when every field is ForceNew
or computed without Optional. `UpdateContext` is the line directly above `DeleteContext`.

`WithCreateInSdk(Generated())` calls `Client.<NamePlural>.Create(ctx, req)` after applying the create fields and
parameters. A resource never creates with `IF NOT EXISTS` or `OR REPLACE`: Terraform must fail when the object exists, and adopting an existing object is what import is for. Both stay in the SDK, but do not use them in a resource and do not recommend them. A failure returns `diag.FromErr` before setting the resource id or reading the object.
Use `ExtCall` when an object needs a different SDK method or custom error diagnostics.

`WithDescribeInSdk(Generated())` calls `Client.<NamePlural>.Describe(ctx, id)` during Read and assigns the result to
`<prefix>Details`. A failure returns `diag.FromErr` and stops Read. Use `ExtCall` when an object needs a different SDK
method, a transformed result, or custom error handling.

`WithShowByIdInSdk(Generated())` calls `Client.<NamePlural>.ShowByID(ctx, id)` during Import and assigns the result to
`<prefix>`. A failure returns that error. `WithShowByIdSafelyInSdk(Generated())` calls
`Client.<NamePlural>.ShowByIDSafely(ctx, id)` during Read. `ErrObjectNotFound` clears the id and returns a warning that
the resource was removed. Any other error returns `diag.FromErr`. Use `ExtCall` when an object needs a different SDK
method or a different not-found diagnostic.

`SchemaStateUpgraders` on the object is an ordered list of upgrade function names. `WithStateUpgraders` is the
`ResourceHook` for that list and for the schema version. `Generated` emits `SchemaVersion` as the length and one
`StateUpgrader` per name. `Version` is the index. `Type` is `cty.EmptyObject`. The functions stay in package
resources. `ExtCall` keeps the ext `SchemaVersion` and `StateUpgraders` pair. `ValidateObject` panics when
`Generated` has no function names, so the template does not check the list.

`CustomizeDiff` defaults to `ExtCall`, which keeps `<prefix>CustomizeDiffExt` as the whole `schema.CustomizeDiffFunc`.
`WithCustomizeDiff(Generated())` emits `<prefix>CustomizeDiff` and points `CustomizeDiff` at it. The value is
`TrackingCustomDiffWrapper` around `customdiff.All`. Call order is the hierarchy-rename ForceNew workaround for
`database` and `schema` when the generated hierarchy rename moves a schema object, then `show_output`, `describe_output`,
the parameters computed-if, `fully_qualified_name`, then `<prefix>ParametersCustomDiff` when that hook is present.
`ResourceParameters` filters those generated parameter attributes (schema, field names, create, update, read, custom-diff) to a subset of `ParameterDefsForLevel`. Empty keeps the full catalog. The computed `parameters` output is still the whole SHOW PARAMETERS result.
`AdditionalCustomizeDiffs` on the object is an ordered list of `schema.CustomizeDiffFunc` names in package resources.
Those names are appended after the generated calls. The function bodies stay in the ext file. `RecreateWhenResourceBoolFieldChangedExternally("is_primary", true)` is an example: a replica promoted outside Terraform recreates the resource. `ValidateObject` panics
when the list is non-empty without `WithCustomizeDiff(Generated())`, when an entry is empty, or when an entry is not
a function name. An output call is emitted only when that output's schema
hook is present and the call has changed keys. Its schema argument is `<prefix>Schema`. The parameters computed-if is
emitted when both `ParametersAttributesSchema` and `ParametersFieldNames` are present. Its schema argument is the
parameters attributes schema, and its changed keys are `<prefix>ParametersFieldNames...`. `show_output` and
`describe_output` take the top-level columns of that output, in column order. A column is a changed key when its
`Name` is a top-level resource or identifier attribute. An object `Elem` marks a nested column or a nested resource
attribute, and both are left out. For now, the set/list fields have to be excluded
(`TODO [SNOW-1648997]`): a column or resource attribute whose type is a set or a list is left out, including a set or
list of scalars. A change of such an attribute leaves its `show_output` value stale until the next refresh, so a test that
verifies an import ignores that value (with a `TODO [SNOW-1648997]`). A readonly column that is not a resource attribute is left out: a diff cannot change it, unless its `ShowName` is a
resource attribute (a DESCRIBE-only column that reads that attribute's property in another type, such as a plain string): the key
is then that attribute. Otherwise the key is `Name`, the resource attribute `ComputedIfAnyAttributeChanged` watches.
`fully_qualified_name` is emitted only when at least one identifier attribute is not ForceNew. Its keys are those
attributes, in `IdentityFields` order: `database`, then `schema`, then `name`. `SupportsRenameTo` says the object can
be renamed, including a move to another database or schema. Without it, `name`, `database`, and `schema` are ForceNew
together. An object whose ALTER has `AlterRenameTo()` sets it.
The identity schema template emits that `ForceNew`. An unknown `IdType` panics.
`WithHierarchyRename(Generated())` emits the Update rename for an `AccountObjectIdentifier` or a
`SchemaObjectIdentifier`. Any other `IdType` panics. With `SupportsRenameTo`, it emits a `name` change:
`Client.<NamePlural>.Alter` with `RENAME TO`, then the resource id is set. The new id keeps the current parent.
On a schema object, it also emits the parent path before it: when `HIERARCHY_RENAMES`
is enabled and `database` or `schema` changed, it calls `handleThreeLevelHierarchyRename`. The generated custom diff
then starts with `TemporaryWorkaroundIdentifierForceNewIfHierarchyRenamesExperimentNotEnabled` for `database` and for
`schema`. Without `SupportsRenameTo`, it emits nothing. `Schema`, the only database object, keeps `WithHierarchyRename(ExtCall())`.
`ExtCall` keeps `<prefix>HierarchyRenameExt`.
`AdditionalIdentityNameDescription` is appended to the generated name sentence.
`DescribeDetailsName` is the SDK type in `schemas.Describe<Name>Schema`. Empty uses `Name` plus `Details`.
`ObjectType()` is `Sdk.DescribeSql` when that is set, and otherwise the uppercase words of `Name`. The words after
"for the given" are the lowercase of `ObjectType()`. A shared command such as `DESCRIBE CATALOG INTEGRATION` sets
`SdkDescribeSql` so every variant emits the same sentence.

`WithHandleExternalChanges(Generated())` emits `<prefix>HandleExternalChanges` and calls
`handleExternalChangesToObjectInShow`. `WithHandleExternalChangesInDescribe(Generated())` emits
`<prefix>HandleExternalChangesInDescribe` and calls `handleExternalChangesToObjectInFlatDescribe`, then calls
`<prefix>HandleExternalChangesInDescribeExt`. The ext function keeps nested drift and the config fields copied on
every read. The describe hook also requires `DescribeInSdk`. A column is included when its name is a resource
attribute, it is not create-only, it is not an identifier field (`database`, `schema`, `name`), and it is not
`comment`. Comment is copied on every read. A required or fixed attribute is copied on every read. Describe also skips a
column that is already a SHOW column, and includes a column only when `ServerDefault` is set. The schema suppressor
is derived from the same rule: SHOW uses `IgnoreChangeToCurrentSnowflakeValueInShow`, and a describe-only
`ServerDefault` field uses `IgnoreChangeToCurrentSnowflakeValueInDescribe`. Column order is the mapping order. The output key is
`EffectiveShowName()`. The config key is `Name`. The SDK field is the camel-case output key. Compare and set are that field.
An enum compare is `string(field)`. A boolean string uses `booleanStringFromBool`. An optional SHOW field uses
`optionalStringOutputMapping`, `optionalBooleanStringOutputMapping`, or `optionalIntOutputMapping`. An optional int
whose schema default is `IntDefault` uses `optionalIntOutputMappingIntDefault`. An `AccountObjectIdentifier` uses
`Name()`. Any other identifier uses `FullyQualifiedName()`. A variant's show value is `*sdk.<VariantOf.Name>`. A
nested column or a collection panics. Anything else panics. Keep `ExtCall` for a property-list describe, a normalize
function, or a mapping this deduction does not cover.

Optional bools are boolean-strings on purpose (`applyResourceAttributeRules`
in [resource_attribute_rules.go](../../resources/gen/resource_attribute_rules.go)): an optional bool is Terraform
`TypeString`, a required bool is `TypeBool`. That classification lives in [classified_field.go](classified_field.go)
and applies to the resource schema only. The schema default is `default`. Create omits the clause for that value. Import writes `true` or `false` from SHOW.

An optional int whose `Min` is 0 or less emits `Default = IntDefault`, because 0 is a real value and cannot mean unset.
Warehouse `auto_suspend` is that case. A minimum above 0 does not emit that default. A required `AttrList` emits
`MinItems: 1` unless a higher `Min` is set.

A top-level set of identifiers emits `NormalizeAndCompareIdentifiersInSet`. A top-level set of enums emits
`NormalizeAndCompareEnumsInSet`. A list of enums, and a nested set of enums, emit `NormalizeAndCompare` on the
collection. A resource that must keep a nested set case-sensitive clears that suppressor in the attributes
modification function. A list or set element is validated: an enum element uses `sdkValidation`, and an identifier
element uses `IsValidIdentifier` for the element's `IdentifierType`. `Sensitive` and `Deprecated` are emitted on the
schema field. See [Attribute](#attribute). [Validations](#validations) emit `ConflictsWith`, `AtLeastOneOf`, and
`ExactlyOneOf`.

`WithAlterSetInSdk(Generated())` and `WithAlterUnsetInSdk(Generated())` call `Client.<NamePlural>.Alter` with
`NewAlter<Name>Request(id).WithSet` or `WithUnset`. They compare the corresponding request against
`New<Name>SetRequest()` or `New<Name>UnsetRequest()` with `reflect.DeepEqual`, so empty requests are skipped
and requests containing slices remain supported. SET runs before UNSET; either failure returns `diag.FromErr`
and marks partial state when `HasPartialOnUpdate` is set. Keep `ExtCall` for suspend-aware alters, additional
operations, custom diagnostics, or request names that differ from the object name. Omit UNSET for SET-only objects.

An object that must be suspended while it is altered declares `SuspendForAlter` (an alert, or a warehouse that changes its
type; Snowflake rejects property changes on a started alert with "since it is not suspended"). It reuses the SHOW `State`
column and its enum (`Started` and `Suspended` are enum values), and the object's `SUSPEND` and `RESUME` ALTER keywords
(`IF SUSPENDED` makes the resume safe when it is declared). `When` lists the attributes whose in-place change needs the
suspension; empty means every attribute that changes in place (not `ForceNew`, `Readonly`, fixed, `CreateOnly`, or
`SqlOnly`, see `Object.SuspendForAlterWhen`). `Enabled` is the bool attribute that owns the state (an alert's `enabled`).
The SDK checks SHOW five times, one second apart, after the SUSPEND. Two generators use the declaration, so it needs
`SdkSuspendIfStarted()` and `WithSuspendForAlter(Generated())`. The hook is generated or omitted; it has no ext call.
`NeededExt` makes the guard also ask `<prefix>SuspendForAlterNeededExt(d)` whether the change needs the suspension, for a
change in Terraform that can leave Snowflake as it is: a removed `warehouse_type` sets `STANDARD`, which can be the type the
warehouse already has. A
variant uses `SuspendIfStarted` of its base, because they share the SDK interface, so its declaration sets only `When`
and `Enabled`:

- The SDK generator emits `SuspendIfStarted(ctx, id) (resume func(context.Context) error, err error)`. It suspends the
  object when SHOW says it is started, waits until SHOW says it is suspended, and returns the function that resumes it. The
  function is never nil, and the caller has to call it on every path once the method returned, even with an error.
- The resource generator calls it once per update, after the rename and before `BeforeAlter`. `suspend_for_alter.tmpl`
  only calls `SuspendForAlter` from `pkg/resources/suspend_for_alter_commons.go` with the SDK method and the `When` names,
  and defers `CleanUp`. It suspends only when one of the `When` attributes changed, so SUSPEND and RESUME run once however
  many ALTER statements the update sends. The `Update` has a named result. When the update fails after the suspension,
  `CleanUp` calls `d.Partial(true)` so Terraform keeps the old values, resumes the object, and adds a failed resume to the
  diagnostics next to the original error. After a successful update `resume_after_alter.tmpl` restores the object before
  the final Read and before `AfterAlter`: `RestoreIfEnabled` resumes it when `Enabled` is true, and `Restore` brings back
  the state it had before when `Enabled` is not declared. A failed resume after a successful update is a warning. The
  restore runs before the Read, so `show_output` has the final state; the deferred `CleanUp` would run after the Read.

`BeforeAlter` and `AfterAlter` stay ext calls that fill what the generated update cannot send yet, such as an ALTER
statement outside SET and UNSET. They run inside the guard: interactive warehouse sends its tables diff from
`BeforeAlter` while it is suspended for a size change. `WithBeforeAlter(Generated())` and `WithAfterAlter(Generated())`
are still unimplemented.

##### ALTER statements

`ssot.AlterSet(...)` and `ssot.AlterUnset(...)` in `Alter.Clauses` take the attributes of the block in one of two forms:

```go
// One ALTER statement sends every attribute: pass the attributes.
ssot.AlterSet(&WidgetAttrs.Size, &WidgetAttrs.Comment, ssot.Parameters)

// Snowflake needs several statements: enclose every attribute in a group.
ssot.AlterSet(
    ssot.AlterGroup("ObjectLists", &WidgetAttrs.ObjectTypes, &WidgetAttrs.AllowedDatabases),
    ssot.AlterGroup(ssot.MainAlterGroup, &WidgetAttrs.Comment, &WidgetAttrs.Schedule),
)
```

The two forms cannot be mixed in one call. Attributes passed directly are one main group. Each `ssot.AlterGroup(name, ...)` is one ALTER statement:

- `ssot.MainAlterGroup` as the name is the main group. It is the `set` (`unset`) request of the ext file, and the generated update also sends the parameters and every attribute that no group holds with it. A block has at most one main group. A block without one still gets an empty `set` (`unset`) request, sent last.
- Any other name is a Go identifier that starts with a capital letter, such as `Body`. The request field is `set<Name>` (`unset<Name>`), such as `setBody`.

A block sends its groups in declaration order and skips a group with no values. Declare a group order that respects what Snowflake requires: a group that must run first goes first.

`Object.SetAttributes()` and `Object.UnsetAttributes()` are the union of the groups in declaration order. The SDK SET and UNSET structs hold all of them. The groups are also the SDK validation: for each pair of groups of a block, in declaration order, the struct gets `ConflictingGroups`, which rejects a value that sets a field of one group together with a field of the other (`errConflictingGroups`). A `Parameters` attribute counts as the fields of its parameters. There is no separate list of conflicting attributes. A group therefore means "never in one statement with another group", which can be stricter than Snowflake: an attribute that conflicts with one attribute of the main group cannot be sent with the rest of it either. Group when a probe or the public page shows that Snowflake rejects the attributes in one statement, and record that in the definition comment. Hand-written update code sends each group in its own request too, or the SDK rejects it. Validation rejects a block with no attributes, a block that mixes attributes and groups, a group name that is not an exported Go identifier or is repeated, more than one main group, an empty group, and an attribute in two groups.

A variant without an ALTER spec of its own (the catalog integration sources) is updated with the ALTER of its base: `Object.AlterOwner()` supplies the groups and the SDK request names (`NewAlterCatalogIntegrationRequest`, `NewCatalogIntegrationSetRequest`). A variant that has an ALTER spec keeps its own.

The requests live in a struct with one field per group, named `set<Name>` or `unset<Name>` (`setBody`, `unsetSchedule`, `setObjectLists`), next to `set` and `unset`. `ApplySetUnset(Generated())` generates the struct (`<prefix>AlterRequests`) in the generated file, creates the requests, and routes each attribute to the request of its group, so adding a group to the definition needs no other edit. An object whose update needs more than the mappings can express, such as a request outside SET and UNSET, a custom request type, or a value that depends on another attribute, keeps `ApplySetUnset` as `ExtCall`. It declares the struct `<prefix>AlterRequestsExt` in the ext file with the fields its ext code needs, and a missing field is a compile error in the generated code. `AlterSetInSdk(Generated())` and `AlterUnsetInSdk(Generated())` send the groups in order, skipping an empty request. Parameters stay in `set` and `unset`.

An object whose ALTER spec has no UNSET block has no `unset` request, because the SDK has no such type. The same holds for SET. The generator rejects an update mapping that needs a request the object does not have.

`SetStateToValuesFromConfig` defaults to `Generated`. Read inlines the field names in `setStateToValuesFromConfig`.
The names are optional attributes in `Attributes` order that the helper can copy: string (an optional bool, an enum,
an identifier, or a float), int, and a set of string or int. An optional bool element is stored as a string, so a set
of those bools is included. `comment` is left out, because `SetConfigFields` writes it from SHOW. A deprecated attribute
is left out. A nested block
(`Children`) is left out. A list is left out, because the helper does not handle `TypeList`. `CreateOnly` is left out.
Skipping a nested block does not panic. An empty list omits the call. A resource does not list this hook to opt in.
`Omitted` drops the call. `ExtCall` keeps a hand-written `<prefix>SetStateToValueFromConfigFieldsExt` list, for an
object that needs a nested name or a list name.

`WithSetConfigFields(Generated())` emits `<prefix>SetConfigFields(d *tfschema.ResourceData, obj *sdk.<Name>) error`.
Read passes the SHOW row. A variant's row uses the parent type. A field is set when it is a resource attribute in
`Show.Columns`, not in the set-state list, not `CreateOnly`, and not a nested block. Membership matches `Name`.
The SDK field is `obj.` plus the camel-case of the show column's output key (`ShowName`, otherwise `Name`).
A string, int, float, enum, native bool, list, or set is passed through, including a SHOW pointer such as `comment`.
A list is written with `setListKeepingNull`, so an unset list stays null in state when SHOW returns no items.
An optional boolean-string uses `booleanStringFromBool`. An identifier uses `FullyQualifiedName()`.
A SHOW pointer is passed through. No matching fields returns nil.
Skipping a nested block does not panic. An object that also writes `show_output` in this hook, or that copies
values from DESCRIBE, keeps `ExtCall`.

#### Data source generator

The data source generator (`make generate-datasource`) writes `pkg/datasources/<plural_snake>_gen.go` for each object that has
it enabled (`WithAllGenerators`, or `WithDataSource()`). A data source lists one plural, so it takes the base of that plural: a variant is covered by its base,
and so is a `BaseVariant.NotResource` base. The object needs an SDK SHOW and SHOW columns. `make generate-datasource-check` fails
on a file that differs from the committed one, and on a file left over from an object that no longer enables it.

The data source follows the object, so a definition lists only the exceptions:

- Filters are the options of the SDK SHOW: `like`, `starts_with`, `limit`, one `in` flavour (`In`, `ExtendedIn` or
  `InAccount`), `on`, `terse` and `history`. The data source cannot offer a filter that the SDK request does not have. The
  shared schemas and handlers are in `pkg/datasources/common.go`, and a new filter flavour starts there.
  `terse` and `history` are left out unless the definition opts in with `WithDataSource(DataSourceWithTerse())` or `DataSourceWithHistory()`. A SHOW without a schema level, such as `SHOW SCHEMAS`, uses `SdkShowOptionalExtendedInWithoutSchema()`, and its data source `in` block has no `schema`. A filter that Snowflake
  ignores in SHOW is left out with `WithDataSource(DataSourceWithoutFilters(DataSourceFilterStartsWith, …))`.
  Take the `IN` option and the filters from the SHOW page, not from a similar object: `SHOW SCHEMAS` has no `IN SCHEMA`,
  and `SHOW PIPES` and `SHOW WAREHOUSES` accept `STARTS WITH` and `LIMIT` but do not apply them. Probe a filter against
  Snowflake before offering it. When the SDK does not need an ignored filter, leave it out of the SDK `SHOW`. When it does
  (a ShowByID that uses `STARTS WITH` with `LIMIT 1`), opt out in the data source, and add an integration case that
  documents the behavior and fails once Snowflake applies it.
- A SHOW column marked `SkipInSchema` is not in `show_output`, so the data source does not return it. A column of enum
  values that the schema generator cannot map is kept with `SchemaShowManualFields` and mapped in `pkg/schemas/<name>_ext.go`.
  Adding a column to the show schema also adds it to `show_output` of the resource, so it needs the resource's
  `show_output` recompute (see the set and list exclusion in [Resource generator](#resource-generator)) and a migration
  guide line.
- `with_describe` and `describe_output` exist when the SDK has DESCRIBE and the object has `Describe.Columns`, or when
  `WithDataSource(DataSourceDescribeMethod("DescribeColumns"))` selects a custom operation. The call is `DescribeDetails`
  when the SDK emits it, otherwise `Describe`. A custom-operation describe is `Client.<Plural>.<Kind>(ctx, sdk.New<Kind><Name>Request(id))`.
  The output type is the paired plain struct of that operation. A generated describe without columns or a describe method
  panics in `ValidateObject`. `with_describe` names the object from `ObjectType()`. When the data source offers `history`,
  a generated describe or parameters call skips a SHOW row whose `DroppedOn` is set, because DESCRIBE and SHOW PARAMETERS
  cannot read a dropped object.
- `with_parameters` and `parameters` exist when the SDK has `SdkShowParameters()`. The parameters schema and mapper are
  written by hand in `pkg/schemas`. When a variant level adds parameters that `ParameterLevel()` does not have, the
  data source uses the union: `ShowAll<Name>ParametersSchema()` and `All<Name>ParametersToSchema`.
- A base uses its own show and describe schemas. Columns that belong to a variant are part of them.
- The descriptions name the object. The show, describe and parameters blocks can end with an additional description,
  set as `WithDataSource(DataSourceAdditionalShowOutputDescription("…"))`, or the describe and parameters variants. It is
  for a note that the reader needs about that block, such as a fallback source. It is separate from the resource's
  `AdditionalDescribeOutputDescription`, which is written for the resource.
- `PreviewFeature` selects the preview wrapper and the preview mark of the description. The id is the constant
  `<plural_snake>_read`.

A step of the data source is a hook with the states of a resource hook: `Generated`, `ExtCall` and `Omitted`. They are set
in `DataSourceHooks` with the `WithDataSource…` options. Setting a hook to `Omitted()` opts out of it:
`WithDataSourceDescribeInSdk(Omitted())` drops the describe switch, its output schema and its set. Setting it to `ExtCall()`
calls a function that the object's `*_ext.go` defines. The name is the plural in lower camel case, such as `computePools`, plus the hook name and `Ext`. A
hook on a variant, or on an object without `WithDataSource()`, panics in `ValidateObject`.

| Hook | Ext function |
|---|---|
| `Description`, `ReadWrapper` | `<name>DescriptionExt` (string), `<name>ReadWrapperExt(read)` |
| `SwitchesSchema`, `FiltersSchema`, `ShowOutputSchema`, `DescribeOutputSchema`, `ParametersOutputSchema`, `AdditionalSchema` | `<name>…SchemaExt`, a `map[string]*schema.Schema` that is merged into the schema |
| `ApplyFilters`, `ShowInSdk`, `SetId` | `<name>ApplyFiltersExt(d, req)`, `<name>ShowInSdkExt(ctx, client, req, diags)`, `<name>SetIdExt(d)` |
| `DescribeInSdk`, `DescribeOutputSet` | `<name>DescribeInSdkExt(ctx, client, item, diags)`, `<name>DescribeOutputSetExt(result)` |
| `ShowParametersInSdk`, `ParametersOutputSet` | `<name>ShowParametersInSdkExt(ctx, client, item, diags)`, `<name>ParametersOutputSetExt(parameters)` |
| `ItemExtra` | `<name>ItemExtraExt(ctx, d, client, item, diags)`, a map that is merged into each item |

`diags` is a `*diag.Diagnostics` that the read returns. A step that fails without being fatal appends a warning to it and
returns no error. Reads without such a step have no `diags`.

A hand-written data source of an object that is defined here is replaced by the generated one, not extended. Both files
declare the same names, so the hand-written file is deleted in the same change that enables the data source. When its
shape is not the generated one (flat fields instead of `show_output`, another `in_account` format, another id), the
replacement is a breaking change of a preview data source. Compare every hand-written output field with the generated show
schema, and write the migration guide entry as a subsection of the entry of the related resource when there is one. The
tests of the object are moved to the use-case shape. A `SHOW` without `LIKE`, such as `SHOW FAILOVER GROUPS` and
`SHOW REPLICATION GROUPS`, returns the rows of the whole account, so those tests find the created row by name
(`groupsInDataSource` in `pkg/testacc`).

The generator does not write the name constant in `pkg/provider/datasources`, the registration, the preview feature
constants, the docs templates, the examples, the config model, the assertions, or the acceptance tests. They stay steps of
[Adding a new entity](#adding-a-new-entity).

#### Enabling all generators

`WithAllGenerators(overrides...)` is one `GeneratorOption` that turns on everything an object normally has, then applies
`overrides` in order. It enables:

| Generator | Sides enabled |
|---|---|
| `WithSchema` | SHOW and DESCRIBE |
| `WithObjectAssert` | SHOW and DESCRIBE |
| `WithShowOutputAssert` | SHOW and DESCRIBE |
| `WithResource` | - |
| `WithModel` | - |
| `WithResourceAssert` | - |
| `WithObjectParametersAssert` | - |
| `WithResourceParametersAssert` | - |
| `WithDataSource` | - |

The SDK (`WithSdk`) is not part of it. Pass `WithSdk(...)` next to it in `Generators`.

An enabled generator that has no input for the object is skipped by its selector (no parameters, no SHOW or DESCRIBE
columns, a `BaseVariant.NotResource` object, a variant that reuses the base), so the defaults are safe for a finished object. Do
not use it for an object that is still being migrated: a generator that has input but cannot yet produce valid code for
it (for example a model with a nested block that needs `ModelRequestType`) fails, and `Table` and `PostgresMirror`
currently stay on individual settings for that reason.

The skip is what keeps the defaults harmless, not a reason to leave them on. An object without parameters passes
`WithoutObjectParametersAssert()` and `WithoutResourceParametersAssert()` as overrides, so the definition says what the
object really generates. Definitions that predate this rule do not have the overrides and still work.

Overrides modify the defaults:

- A `With*` option adds its settings on top, because every option sets its flag and appends to its lists. The
  other side of the same generator stays on:

  ```go
  Generators: []ssot.GeneratorOption{
      ssot.WithAllGenerators(
          ssot.WithSchema(ssot.SchemaShow(ssot.SchemaShowListFields(&WarehouseInteractiveAttrs.Tables))),
          ssot.WithModel(ssot.ModelMultiline(&PipeAttrs.CopyStatement)),
      ),
      ssot.WithSdk(ssot.SdkDefineFromSsot() /* ... */),
  },
  ```

- A `Without*` option turns a generator off, or one side of it, and drops the settings that belong to it, so the
  validation of skip, manual, and list settings does not fail on a side that is off. A `Variant` reuse flag stays, and
  validation fails when that flag is set on a side that is off. Whole generators:
  `WithoutSchema`, `WithoutObjectAssert`, `WithoutShowOutputAssert`, `WithoutModel`, `WithoutResource`,
  `WithoutResourceAssert`, `WithoutObjectParametersAssert`, `WithoutResourceParametersAssert`. One side:
  `WithoutSchemaShow`, `WithoutSchemaDescribe`, `WithoutObjectAssertShow`, `WithoutObjectAssertDescribe`,
  `WithoutShowOutputAssertShow`, `WithoutShowOutputAssertDescribe`.

A later override wins over an earlier one, so `WithAllGenerators(WithoutModel(), WithModel())` has the model on.

#### Variants that reuse the base SHOW row

A variant (`Variant` set) whose SHOW row is the base's row, such as the catalog integration variants and
`ReplicationGroupSecondary`, does not need its own copy of the artifacts that only describe that row. The reuse flags
sit on `Variant`, and the SHOW side of each generator stays on:

| Setting | The variant reuses | Still generated for the variant |
|---|---|---|
| `Variant.SchemaShowFromBase` | `Show<Base>Schema` and `<Base>ToSchema` | DESCRIBE schema |
| `Variant.ObjectAssertShowRowFromBase` | the base's SHOW object assertion | DESCRIBE object assertion |
| `Variant.ShowOutputShowRowFromBase` | the base's SHOW show output assertion type | the constructors `<Variant>ShowOutput` and `Imported<Variant>ShowOutput`, and the DESCRIBE assertion |

Artifacts named after the Terraform resource, such as the resource assertions and the show output constructors, are still
generated per variant, because tests refer to them by resource. Reuse is a deliberate choice: validation panics when the
object has no `VariantOf`, when the base does not generate the artifact, or when the variant also sets a show-side option
for that generator (manual or list fields, skip fields, nested fields, or a projection). A variant that needs any such
override drops the setting and configures SHOW itself, as the warehouse variants do.

`Object.SchemaShowOwnerName`, `Object.ObjectAssertShowOwnerName`, and `Object.ShowOutputAssertShowOwnerName` return the
base's name when the matching setting is on, and the object's own name otherwise.

TODO [next PRs]: the three settings stay separate on purpose for now. They may merge into one declaration of the variant.

#### Other generators

Every plugged generator is opt-in, including the resource generator. It walks `defs.All()`, calls `ObjectGenerators`,
and reads that generator's bools. An object with the flag off stays on the generator's old input. The resource generator
has no old list, so an object with `WithResource()` off is left out. Setting the flag on
nothing must not change generated files. Do not feed `All()` in as "generate every object" for those generators.
Generators default to ssot and `All()` only once the definitions cover the objects. The calls are
in [Generators](#generators).

An object is taken by a generator when its flag is on and the generator's selector accepts it. The selector is one
function in the generator's plug (`selectsFor<Generator>`), the same rule for every object, so an enabled object without
the generator's input is skipped instead of panicking. `defs.SelectObjects(enabled, selects)` is the shared `All()` loop.
The selectors are: schema, object assertion, and show output assertion SHOW and DESCRIBE take `Object.HasShowOutput()`
and `Object.HasDescribeOutput()`. Model builders, resource assertions, and the resource generator take an object that is
not `BaseVariant.NotResource` and has `Attributes`. The parameter assertions take an object with catalog entries at its
`ParameterLevel()`. The SDK generator has no selector yet.

`SchemaShow`, `SchemaDescribe`, `SdkShow`, `SdkDescribe`, `SdkDrop`, `SdkCreate`, `SdkAlter`, `ShowOutputShow`,
`ShowOutputDescribe`, `ObjectAssertShow`, and `ObjectAssertDescribe` are not `GeneratorOption`. They cannot sit alone in
`Generators`. A bare `WithSchema()`, `WithSdk()`, `WithShowOutputAssert()`, or `WithObjectAssert()` enables nothing.
`SdkDrop()` with no options still sets `Drop`. `SdkCreate()` with no options still sets `Create`. `SdkAlter()` with no
options still sets `Alter`. `ShowOutputShow()` with no options sets `Show` and leaves `ShowSkipFields` nil.
`ShowOutputDescribe()` with no options sets `Describe` and leaves `DescribeSkipFields` nil. `ObjectAssertShow()` with no
options sets `Show` and leaves `ShowSkipFields` nil. `Variant.ObjectAssertShowFromBase` is the fetch method on the base client. The client name is `Variant.Of.Name`. `ObjectAssertDescribe()` with no options sets `Describe` and leaves
`NoIdentifiableObject` false and `DescribeSkipFields` nil. `WithModel()`, `WithResourceAssert()`, and `WithResource()` take a variadic of
`ModelOption`, `ResourceAssertOption`, and `ResourceOption`. No constructors exist for those option types. Zero options still sets
`Enabled`. A later setting is another option on that call, not a new `Generators` entry. Consumers read the fields
`Show`, `Describe`, `Drop`, `Create`, `Alter`, `Enabled`, `NoIdentifiableObject`, `ShowSkipFields`, and
`DescribeSkipFields`.

Do not apply resource-attribute classification. A SHOW bool is `bool`. A paired bool without `StoredAsText` is db
`bool`.

Marks belong to the generator that defined them. `StoredAsText` is a paired-struct db mark. `OptionalInShow` is the
SHOW/DESCRIBE pointer. `OptionalInDb` is the db row. `OptionalInDb` is unused by SHOW schema generation. They are
independent. See [OptionalInShow vs OptionalInDb](#optionalinshow-vs-optionalindb).

An unmapped kind panics. Do not guess a mapping. Tests build a fake `ssot.Object`. They do not walk `defs.All()` to
assert which live objects are opted in. Tests of clause shape, emission, and validation use that fake object. They do
not assert those paths against a live definition such as Compute Pool or Schema.

The old path for an object that is not opted in stays byte-identical. Do not edit `*_gen.go`.

#### Statement model

Rules for CREATE and ALTER. The calls are in [Generators](#generators).

- Order is membership in a slice, and the slice order is the emission order. SHOW and DESCRIBE use `Columns`. CREATE uses [`CreateSpec`](object.go). ALTER uses [`AlterSpec`](object.go). The SET and UNSET blocks hold their attributes as groups.
- The SET struct holds every SET attribute, but a statement that mixes two exclusive attributes is a syntax error. Replication groups are that case: `OBJECT_TYPES` with the allowed-object lists is one statement, and `COMMENT`, `REPLICATION_SCHEDULE`, and `ERROR_INTEGRATION` are the other. Declare the split as `AlterGroup` values in the SET block; the generated update sends each group on its own.
- A new position or switch on a statement is a field of that statement's spec. `KeywordsBefore` is the CREATE field for clauses between `OR REPLACE` and the object words.
- `KeywordsBefore` holds attributes. `TRANSIENT` is the `is_transient` attribute. An alter keyword that is not an attribute, such as `RESUME` or `STOP ALL`, is an `AlterKeyword` entry on `Alter.Clauses`.
- A SQL constructor does not take an `Attribute`. Set the clause on the attribute. `ValidateObject` checks it while walking the object.
- An identifier keyword gets `ValidIdentifier` when required and `ValidIdentifierIfSet` when optional. A required list parameter gets `ValidateValueSet`. A required list of identifiers gets `AtLeastOneValueSet` and `ValidIdentifier`.
- `TextKeyword` writes a string as a keyword field. `DoubleQuotes` quotes it. `PredefinedType` names a Go type the SDK already has, such as `DataType`. It is valid on CREATE and SET, so SET can reuse a handwritten type such as `[]TableContact`. `NoComma()` with it writes the type as a list of its own fields, such as `TimeTravel`. `KeywordShape` on it writes the field as a keyword instead of a parameter, for a type that prints itself, such as `[]Column` or `*ForeignKeyOnAction`. `KeywordShape` on a `PreexistingStructOf` or `ObjectParameter` writes the nested struct with a keyword tag instead of a list tag. `QueryStructFromAttribute` builds the CREATE struct of an SSOT attribute for handwritten ALTER.
- A child with a `TagsClause()` as its `CreateSql` emits optional `TAG`. `ssot.Conflicting` on a SqlOnly object names children that cannot be set together, and the SDK struct gets `ConflictingFields` for a pair, in children order. `StructName` on an `ObjectParameter`, `ListOfObjects`, or object-list `ValueKeyword` clause keeps a nested struct name that other objects already use. Without it the name is the owner plus the attribute name.
- An object clause with no `Sql` text and no `Parentheses()` writes its fields in place, with no wrapper keyword. A child-level validation already skips `Required` children, since a required field is always set. A clause that only accompanies another one is a child of that clause's object, such as `COLLATE` under `SET DATA TYPE`, so it is not one of the alternatives.
- `AlterOperationFromObject` takes the preexisting query structs a block or SET names. A helper whose name is the block attribute's `SqlStruct` is that block. `AlterKeywordBlock` may omit the SQL prefix when the nested struct carries the words. A block field named like the `SetSql` or `UnsetSql` `FieldName` of its attribute embeds that projection (`AlterClause.BlockProjection`); any other field embeds the CREATE struct. `AlterCommaSeparatedBlock` comma-joins the nested children with no parentheses. `AlterSuppliedKeywordBlock` names a supplied struct that has no block attribute, such as the SET projection of a shared attribute.
- A child whose `SetSql` is `TagsClause()` emits `SET TAG`, and one whose `UnsetSql` is `TagsClause()` emits `UNSET TAG`. Each belongs only to the projection that holds its clause.
- `BareValue` writes a parameter as a value rather than a pointer, without the required tag. `RequireValue` adds a value check on a predefined field.
- The SDK generator calls the existing query-struct builders (`NumberAssignment`, `OptionalSQL`, `ListAssignment`, and the rest). It does not record a Go type on the clause, and it does not build `ddl` tags.
- `AlterSetQueryStruct` and `AlterUnsetQueryStruct` build the SET and UNSET structs before ALTER itself is generated. UNSET is embedded as a list with no parentheses, so its fields are comma-separated.
- Clauses Snowflake statements usually accept are on unless the object opts out: `OR REPLACE`, `IF NOT EXISTS`, ALTER `IF EXISTS`, `SET`, `UNSET`, `SET TAG`, `UNSET TAG`, and the exactly-one alter check. DROP `IF EXISTS` is always emitted. `SET` is a keyword. `SdkAlterSetList` opts into `list,no_parentheses`.
- A custom operation is an entry on [`CustomOperations`](custom_operation.go). `SdkCustomOperations()` emits that slice from one call, in slice order. Clone, undrop, and extra CREATE shapes such as CREATE TABLE AS SELECT are custom operations. Generating CREATE or ALTER does not take them over. Place that call after the dedicated operation methods and before custom interface methods. The generated interface lists every operation, then the custom interface methods, so a custom operation stays with the operations. Reordering in the generated SDK is expected while objects are aligned. `QueryStructName` overrides the query struct name. `CustomAttribute` emits the attribute's CREATE clause. The attribute may be in `Attributes`, in `Create.Clauses`, or only on that custom operation. `CustomStaticField`, `CustomIdentifier`, and `CustomText` are a named static field, a required identifier, and a required single-quoted assignment. Limitation: `CustomIdentifier` is a bare required identifier. It has no SQL text before it, no quoting or `Equals` option, and it cannot be optional, unlike `IdentifierOptions()` in the SDK generator. For `<words> <name>`, such as `SHOW DATABASES IN FAILOVER GROUP <name>` or `DESCRIBE SEARCH OPTIMIZATION ON <name>`, use `CustomStaticSQL` for the words and `CustomName()` for the identifier; the field is then `name` and gets `ValidIdentifier`. An optional part, a quoted value, a field name, or an identifier with SQL text in front of it is a `CustomAttribute`: the attribute carries the clause (`IdentifierKeyword(idType, Sql("USING CONFIGURATION"), FieldName("Configuration"))`, `StringParameter(Sql("AS"), NoEquals(), DoubleQuotes(), FieldName("Alias"))`, a `Required()` `StringParameter(NoEquals(), SingleQuotes(), FieldName("From"))`), and it stays out of `Attributes`. Statements that have several shapes, such as `EXECUTE DCM PROJECT ... PLAN | DEPLOY | PURGE`, are one custom operation per shape. `Paired` emits `CustomShowOperationWithPairedStructs` with a slice mapping. Its columns use the SHOW column mapping. `PairedPlainKind` overrides the plain kind of a required field. The database column stays a string. Go names come from the column name. `PlainOnly` is a trailing plain-only field. `PlainOnlyKind` on a column places one in that position. `SdkDescribe` stays one DESCRIBE per object, so several describe or select methods stay custom operations.
- A custom interface method is an entry on [`CustomInterfaceMethods`](custom_interface_method.go). `SdkCustomInterfaceMethods()` emits that slice from one call, in slice order. The declaration is generated. The body stays in the SDK ext file. `ctx` is always first and is not listed. A nil parameter slice is `id` of `IdType`. A non-nil slice is the parameter list, and an empty parameter `Kind` uses `IdType`. An empty return slice is `error`. An empty doc emits no comment. A method with another parameter list, return list, or comment sets those fields. When the setting is off, the method stays in the SDK def.
- `ShowParameters` is that same declaration with a fixed name, an empty doc, `id` of `IdType`, and returns `[]*Parameter` and `error`. The body stays in the SDK ext file. `SdkShowParameters()` enables it. The object does not pass the identifier kind.
- `ShowParametersDetails` fills the details struct from `ParameterDefsForLevel` for `ParameterLevel()`, which is derived from `Name`. The struct name is `Name` plus `ParametersDetails`. The method has an empty doc, takes `id` of the interface identifier kind, and returns a pointer to that struct and `error`. The body is generated and calls `ShowParameters`. `SdkShowParametersDetails()` enables it. When the setting is off, the call stays in the SDK def.
- One generator fits every object. When an object's statement does not match the current emission, extend the spec.
- A text bool uses `strconv.ParseBool`. `BoolTrueValue` compares the column to that text, such as `Y`, `YES`, or `ON`, and requires `StoredAsText`.
- A repeated generated name has one spelling. An enum list item is `{Enum}ListItem` with the field `Value`. Rename the SDK type to that spelling. The definition does not pass the struct name or the field name.

#### Incremental coverage

Object and attribute configuration belongs in ssot, including which generators run for an object. The definitions do
not cover that yet. One change that moves every object is the wrong shape: there are many objects, and some mappings
are still unsolved. `All()`, per-object `Generators`, and the old input lists are there so one object or one generator
can move while another change does the same for a different object.

Until a piece has moved, do not assume it is already in ssot:

- An object absent from `All()` still enters through the generator's old list.
- Parameters are not `Attributes` yet. A model builder or resource assertion that needs them still joins
  `ParameterDefsForLevel`.
- When `SdkShow()` or `SdkDescribe()` is on, that Show or Describe method comes from the option. The query struct,
  ShowByID filtering, the ShowByID find predicate, and `DescriptionMappingKind` are part of it. An object with the setting off keeps the handwritten
  call. When `SdkDrop()` is on, that Drop method comes from the option. An object with the setting off keeps the
  handwritten call. When `SdkCreate()` or `SdkAlter()` is on, that Create or Alter method comes from the option. An
  object with the setting off keeps the handwritten call. A zero create or set clause uses the attribute type. A zero unset clause is a bool keyword. Leave a clause unset when the explicit value equals that default. An explicit SQL text that is the uppercase attribute name, and a FieldName that is the camel-cased attribute name on a clause whose empty field name is that camel case, are the same kind of restatement. A nested attribute keeps an explicit clause when dropping it would drop the attribute from that statement. A typed variant field leaves the clause unset and uses that default. The variant list places it. A field with no type default, such as static SQL, still writes its clause. [`Test_DefinitionsOmitDefaultAttributeValues`](defs/explicit_defaults_test.go) fails when [`defs.All()`](defs/all.go) restates one of these defaults, or restates `ShowName`, `OutputSchemaKey`, `ShowEnum`, `ShowString`, `DescribeString`, `DescribeEnum`, `DescribeDetailsName`, `BaseVariant.ShowPlainName`, `SdkCreateRequestObjectName`, `Variant.CreateName`, or `Variant.AlterName`. An empty `DescribeDetailsName` is `Name` plus `Details`. An empty `ShowPlainName` or `SdkCreateRequestObjectName` is `Name`. An empty variant entity name is the base object's type words. Clause shape is `CreateSql`, `SetSql`, and `UnsetSql`
  ([Attribute](attribute.go)). `Create` is a [`CreateSpec`](object.go). The SET and UNSET groups are the statement order. A
  `Parameters` entry spreads the catalog on that statement. `Alter` is the order of the ALTER blocks after the name.
  When `SdkCustomOperations()` is on, those operations come from `CustomOperations` and are emitted together. When it is
  off, they stay in the SDK def. When `SdkCustomInterfaceMethods()` is on, those declarations come from
  `CustomInterfaceMethods`. The body stays in the SDK ext file. When it is off, the method stays in the SDK def. When
  `SdkShowParameters()` or `SdkShowParametersDetails()` is on, that method comes from the option. The details fields
  come from `ParameterDefsForLevel` for `ParameterLevel()`. When the setting is off, the call stays in the SDK def.
  Every other operation stays in the SDK def. They are not
  generated from `Columns`.
- Schema `SkipFields` has an ssot equivalent: the `SkipInSchema` attribute mark ([Attribute](#attribute)). Schema
  `ManualFields` has an ssot equivalent too, but as a generator option rather than an attribute mark:
  `SchemaShowManualFields` / `SchemaDescribeManualFields` ([Generators](#generators)), the same shape as the
  show-output and object-assertion `SkipFields` options below. Schema `TypeOverrides` is derived: an `AttrSet` column
  is generated as `TypeSet`, and `SchemaShowListFields` / `SchemaDescribeListFields` keep a listed column as `TypeList`
  (for a `show_output` that was released as a list). `SchemaUsedAsListEntry()` emits the `DescribeRows` property-row schema with no Show or Describe prefix. Object-assertion
  `SkipFields` is `ObjectAssertShowSkipFields` and `ObjectAssertDescribeSkipFields`. Show-output `SkipFields` is
  `ShowOutputShowSkipFields` and `ShowOutputDescribeSkipFields`.
- `ResourceHooks` do not yet generate the whole lifecycle, the SDK calls, or the mapping. A missing step stays an ext
  call, or panics through `Unimplemented`, until that hook is implemented. See [Resource generator](#resource-generator).
- Datasource model builders, provider model builders, resource parameter assertions, and Snowflake object parameter
  assertions do not read `Generators` yet.
- `g.Enum` in the SDK generator is a type alias of the ssot enum type ([enum.go](../../sdk/generator/gen/enum.go)). The
  alias does not mean every enum is defined in ssot yet.

These are the model, not missing coverage. Identity (`Name`, `IdType`, `SupportsRenameTo`) is not an `Attribute`.
A `Readonly` column must not sit on `Attributes`. It may still appear in a SET or UNSET block when that SHOW column is also
an ALTER field. A field in `Create`, or in a SET or UNSET block, may be absent from `Attributes` when it is not a resource
attribute. A CREATE-only field is an `Attribute` and is absent from `Columns`.
A paired-field option that ssot does not map panics. There is no silent fallback. `StoredAsText` is mapped for a bool
with neither optional flag. Anything else panics. A list of enums is plain `[]string` in a SHOW row, and a slice of
the enum type in a details struct (also in its nested structs).

#### Limitations

- Authentication policy `security_integrations` and `client_policy` are still two attributes each. The writable one is the resource field. The DESCRIBE one is a different shape with its own children, so `ShowString`, `DescribeString`, and `DescribeEnum` do not cover it. `security_integrations` is a set of identifiers in Terraform and a details object with `all` and a list of identifiers. `client_policy` is a set of objects (`client_type`, `minimum_version`) in Terraform and a details list whose element is the handwritten `AuthenticationPolicyClientPolicyDetails`. The DESCRIBE column stands in with a string `Elem`.
- Paired struct field names have no override, for SHOW or for DESCRIBE. The db field and the plain field are both the
  camel-cased `EffectiveShowName()`, so a column cannot map to a differently named plain field (the handwritten defs use
  `WithPlainFieldName` for that, such as `property_value` to `Value`). An object moved to ssot may end up with slightly
  different plain struct fields than its handwritten def had. That is acceptable for now: the SDK is internal, so callers
  are renamed with the move. Add an override to both paths together if a real need appears.
- A DESCRIBE column whose plain type is an SDK type that is not an ssot type, such as `sdk.ObjectType`, is an enum with `SdkType` set
  (the enum is not generated) and `ManualConvert`; the SDK ext converts it in `additionalConvert`. The DESCRIBE plain struct and row are named
  `<Name>Details` and `<unexported Name>DescRow`, so an object moved to ssot may rename them, as share did (`ShareInfo` to `ShareDetails`).
- A list that is not a list of enums or of objects takes the item query struct name as a string. That struct stays in the SDK
  def. A list of objects is generated from its attributes: see [Lists and nested objects](#lists-and-nested-objects).
- A list of enums is built in the SDK generator: struct name `{Enum}ListItem`, field `Value`, required single-quoted keyword. ssot should hold that description, and the generator should only translate it into the query struct. Do that together with more complex list items, not for this enum case alone.
- The generated DESCRIBE parse reads a column in three ways: `DescribeProperty` (a string as it is), `DescribePropertyPrefix` (a nested
  list) and `DescribePropertyParsed` (a hand-written `Parse<Name><Column>Described`). Some columns that need a hand-written parser
  could be generated from the column itself: a list of enums (the items validated with the `To<Enum>` function of the element
  enum), a single enum (one `To<Enum>` call), and a string whose `null` value means empty. They are hand-written for now.
- A computed-only field is not an attribute field. `Deprecated` is the schema message; see [Attribute](#attribute).
  An explicit schema `Default` is not an attribute field.
  An optional int whose `Min` is 0 or less still emits `Default = IntDefault`. `NativeBool`
  keeps an optional bool as `TypeBool` and does not emit `Default`. `Min` and `Max` emit `ValidateDiagFunc` (on ints)
  and `MinItems` / `MaxItems` (on collections); a required `AttrList` deduces `MinItems: 1` when `Min` is nil.
  Chrome the generator does not emit stays in the attributes modification function.

#### Why Show and Describe columns are explicit

`Attributes` is the resource schema sequence. `Create.KeywordsBefore` is the CREATE order between `OR REPLACE` and the
object words. `Create.Clauses`, and the groups of the SET and UNSET blocks, are the SQL field order inside those statements. `Alter.Clauses` is the ALTER order
after the name.
`OutputSpec.Columns` is membership and Snowflake order for one operation.
Presence in that slice is the only membership. The same `Attribute` var is pointed at from `Columns` so the snake_case
name is not restated. `ShowName` is the output key when it differs from `Name`. `EffectiveShowName()` is `ShowName` or `Name`.
See [SHOW and DESCRIBE](#show-and-describe).

`Attributes` cannot drive those lists:

- The output has columns that are not settable.
- Some settable fields never appear in the output.
- Some settable fields appear under another key.
- DESCRIBE is not SHOW plus a flag. The two sets differ.
- Order in `Columns` is the order Snowflake returns and the order generation emits. It is not the `Attributes` order.

A generator that needs the paired DESCRIBE row reads `PairedDescribeColumns`: `DescribeRows` when that list is set,
otherwise `Describe.Columns`. `DescribeRows` is for a DESCRIBE that returns raw rows the SDK then parses into the
details `Describe.Columns` models, such as a property list (`parent_property`, `property`, `property_type`, ...). Its
columns are Readonly, and the plain struct is named `<Name>Property` instead of `<Name>Details`, which stays free for
the parsed details. It needs `SdkDescribe()`, and only the SDK paired struct reads it.
The DESCRIBE mapping defaults to a slice when `DescribeRows` is set, since raw property rows are a list. Plain field names
are the camel-cased column names (`property_value` is `PropertyValue`).
`SdkDescribeDetails()` emits the parsed details struct, `<Name>Details`, from `Describe.Columns` as a helper of the
DESCRIBE operation. It needs `DescribeRows`, because that frees the `<Name>Details` name. `Id` is the first field unless
a column is named `id`. `SdkDescribeDetailsNestedField(&attr)` marks a list or set column whose elements are a
hand-written struct, with the element type `[]<Name><Column key in camel case without the plural s>Details`
(`storage_locations` of `ExternalVolume` is `[]ExternalVolumeStorageLocationDetails`). A column that is an object attribute (an attribute that has `Children`, such as `rest_config`) is a nested struct
`<Name><Column key in camel case>Details`, generated from the `Children` of the attribute, as plain values. The field is a
pointer when the attribute is not `Required`. A variant lists its own attributes as DESCRIBE columns, so the nested details are
described by the same attribute as the Terraform block and the SQL. Generators that cannot render a nested column skip it
(`ShowOutputDescribeSkipFields`). Parsing the rows into the struct
stays in the SDK ext file. `SdkDescribeDetailsForVariants()` on the base object (under `SdkDescribe`) emits the details of each
variant that turns on `SdkDescribeDetails` (the variant needs no `DescribeRows`, it uses the ones of the base): the struct
`<Variant>Details` from the Describe columns of the variant and the method `Describe<Variant>Details`, with the generated body of
`SdkDescribeDetailsMethod()` and the hand-written `Parse<Variant>Described`. `DescribePropertyParsed(&attr, "NAME")` reads a column of any type from the property row with exactly that name, through the hand-written `Parse<Name><Column key in camel case>Described(value string) (<column type>, error)`. `SdkDescribeDetailsParseIgnoreUnknown()` makes the generated parse skip a property that has no mapping, with a warning, instead of returning an error: use it when Snowflake can add DESCRIBE properties without a provider release. `SdkDescribeDetailsRowsField(name, kind)` adds a field that keeps the original rows to the end of the details struct, and the generated parse fills it (for a legacy string `describe_output` that typed details cannot rebuild). `SdkDescribeDetailsMethod()` also emits the `DescribeDetails` method: the interface declaration
and a generated body that calls `Describe`, parses the rows with `Parse<Name>Described(rows []<Name>Property)
(<Name>Details, error)`, and sets `Id`. Without `SdkDescribeDetailsParse` that function is hand-written.
`SdkDescribeDetailsParse(...)` generates `Parse<Name>Described`. Every `Describe.Columns` entry except `id` has one
mapping: `DescribeProperty(&attr, "NAME")` reads a required string column from the row with exactly that property
name, and `DescribePropertyPrefix(&attr, "PREFIX_")` reads a nested list column from every row whose property name
contains the prefix. Exact properties are matched first, then prefixes, and any other property is an error
(`Unrecognized <object words> property: <name>`). Two functions stay in the SDK ext file: the element parser of
each prefix mapping, `Parse<Name><Column key in camel case without the plural s>Described(value string) (<element>,
error)`, and `validate<Name>Described(details <Name>Details) error`, which runs last. Only string columns and nested
lists are mapped by the first two, and any other type is mapped by `DescribePropertyParsed`.

`SdkDescribeDetailsFromIdentifier()` is a setting of `SdkDescribe` for a columnar DESCRIBE, the one that returns one `<Name>Details` value. It emits `DescribeDetails`: the method calls `Describe` and copies plain-only identifier fields from the id. `SchemaObjectIdentifier` copies `DatabaseName` and `SchemaName`. `DatabaseObjectIdentifier` copies `DatabaseName`. Each copied field is a `SdkDescribePlainOnlyField` of kind `string`, and at least one is present. Every plain-only field is one of those names. When that list covers every plain-only field, `convert` does not call `additionalConvert`. When the details struct has the identifier parts (`DatabaseName`, `SchemaName`, and `Name` for a schema object; `DatabaseName` and `Name` for a database object) as strings, the generator emits `ID()`. The same `ID()` is emitted when those fields are already DESCRIBE columns. Otherwise `ID()` stays in the SDK ext file. A property-list DESCRIBE uses `DescribeRows` and `SdkDescribeDetailsMethod()`. `SdkDescribeDetailsFromIdentifier()` cannot be combined with `DescribeRows` or `SdkDescribeDetails`.

A generator that needs the paired SHOW reads `PairedShowColumns`: `ShowGenericColumns` (the union of a variant base) when it is set, otherwise `Show.Columns`. A generator that needs DESCRIBE reads `Describe.Columns`. It does not
derive one from the other, and it does not derive either from `Attributes`.

#### Generators do not depend on each other

A generator reads ssot. It does not call another generator's adapter, field mapping, or templates. Naming a generated
schema symbol is allowed: the resource generator uses `schemas.ShowXSchema` and `schemas.DescribeXDetailsSchema`. That
is the published output of the schema generator, not an import of `pkg/schemas/gen`.

These calls are still there. Each one is removed on its own. Do not add another.

- Resource config model builders call `GetResourceSchemaDetails` from the resource assertion generator
  ([ssot_model_plugs.go](../../acceptance/bettertestspoc/config/model/gen/ssot_model_plugs.go)). That function reflects
  `allResourceSchemaDefs`.
- Resource show output assertions call `GetSdkObjectDetails` from the Snowflake object assertion generator.
  `GetFilteredSdkObjectDetails`
  in [sdk_object_def.go](../../acceptance/bettertestspoc/assert/resourceshowoutputassert/gen/sdk_object_def.go) does that
  call, then drops structs that are not resources. `GetSdkObjectDetails` reflects `allStructs`.
- Resource parameter assertions call `GetAllSnowflakeObjectParameters` from the Snowflake object parameter assertion
  generator
  ([main.go](../../acceptance/bettertestspoc/assert/resourceparametersassert/gen/main/main.go)).
- Datasource model builders and provider model builders call `ModelFromResourceSchemaDetails` from the resource model
  generator
  ([datasource main.go](../../acceptance/bettertestspoc/config/datasourcemodel/gen/main/main.go),
  [provider main.go](../../acceptance/bettertestspoc/config/providermodel/gen/main/main.go)).

If two generators must see the same objects that are still on an old list, that is the shared-list case below, not a
reason to call the other generator.

#### One old list per object

An object is entered through one list. Opting it into ssot removes it from that list.

[`SdkShowResultStructs`](../../schemas/gen/sdk_show_result_structs.go) has no skip. `GetShowResultSchemaDetails` appends
the reflected structs and the ssot details, then panics on a repeated name. The struct leaves the slice in the same
change that enables `SchemaShow` or `SchemaDescribe`.

A shared list keeps the entry until every generator that reads it emits that object from ssot. The merge skips a name
ssot already emits, so generation stays correct while another reader still reflects it. After the last reader has moved,
the old list must not contain the object.

| Shared list             | Readers                                                                                                              | Skip                                                                      |
|-------------------------|----------------------------------------------------------------------------------------------------------------------|---------------------------------------------------------------------------|
| `allStructs`            | Snowflake object assertions (`GetSdkObjectDetails`) and show output assertions (`GetFilteredSdkObjectDetails`)       | `mergeSnowflakeObjectAssertionDetails`, `mergeShowOutputAssertionDetails` |
| `allResourceSchemaDefs` | Resource assertions (`GetResourceSchemaDetails`) and model builders (the same function, called from the model plugs) | the name skip in `ResourceAssertionModels` and `ModelBuilderModels`       |

Show output does not emit `sdk.<Name>Details` unless `ShowOutputDescribe` is on. Do not leave that name in `allStructs`
when show output describe is off.

The skip is not permission to leave the object on the list forever. A repeated ssot `ObjectName()` panics in
`mergeSnowflakeObjectAssertionDetails`, `mergeShowOutputAssertionDetails`, and `GetShowResultSchemaDetails`.
`ResourceAssertionModels` and `ModelBuilderModels` skip a reflected name and do not panic on a repeated ssot name. A
repeat for an object that ssot does not emit stays. Do not delete it.

SDK interfaces come from two lists. The old list is the handwritten defs. ssot adds an interface when `SdkDefineFromSsot()`
is on and `NamePlural` is unique among objects that are not variants in [`defs.All()`](defs/all.go). A variant shares the base interface: the variants of
`Warehouse`, and the four catalog integration sources of `CatalogIntegration`, which is a `BaseVariant.NotResource` base. The base supplies the
interface and each variant supplies its own part of it: `SdkCreateForVariants()` and `SdkAlterForVariants()` the methods named from the variant stem,
`SdkDescribeDetailsForVariants()` the `Describe<Variant>Details` methods and their structs. That option defines the interface from this
ssot object and its variants. It contains the operation parts whose flags are on. A part whose flag is off is absent. An object that already has a handwritten SDK definition does not set this flag, so the merge does not drop that interface. The SDK
generator may then change that interface through an override keyed by the ssot object `Name`. Two objects with the same
`NamePlural` that are not variants of one base do not get an interface. The merge skips an old name that ssot emits.
`ShowOperationFromObject` and the other `FromObject` calls stay the translators for one operation. They panic when that
operation's flag is off.

### Parameters

Parameter types live in [parameter.go](parameter.go). Catalog entries live in [defs/parameters.go](defs/parameters.go).

`AccountLevels` and `SessionLevels` are the fixed hierarchies from the [parameter hierarchy](https://docs.snowflake.com/en/sql-reference/parameters#parameter-hierarchy-and-types): account, and account plus user and session. `ObjectLevels` adds one or more object levels on top of the account levels. Provider-only consumer sets (`ACCOUNT_EXT`, `HYBRID_TABLE`, warehouse variants) stay `ParameterLevel` values inside those sets.

### Adding a new entity

A new Snowflake object is one definition in [defs](defs), registered in [`All()`](defs/all.go). Generator flags stay off until a step below turns one on. `WithResource()` stays off until the resource step, so membership in `All()` does not emit a resource. On the definition step, read `pkg/sdk/generator/defs/<plural_snake_case>_def.go` and `pkg/sdk/<plural>_*.go` when they exist. When those files do not exist, read a closely related object's handwritten definition if one does, and use it as reference material. The SSOT definition matches this object. Where a handwritten definition and a public page for this object disagree, follow the page and record the gap. Do not add a handwritten definition for a new object in order to migrate it afterward. A new object has no handwritten SDK definition. `SdkDefineFromSsot()` then builds the interface from the flags that are on, and a flag that is off is absent. Do not add a handwritten file for that object. An object that already has a handwritten SDK definition does not set `SdkDefineFromSsot()`. That flag replaces the whole interface. Migrate one operation at a time by replacing that operation on the handwritten definition with the matching `FromObject` call: `CreateOperationFromObject`, `ShowOperationFromObject`, `DropOperationFromObject`, `AlterOperationFromObject`, or `DescribeOperationFromObject`. The other operations stay as they are. Do not add `CREATE OR ALTER` when the existing interface does not already have it. A create page that documents `CREATE OR ALTER` is not enough. Record that gap. After generation, diff `pkg/sdk/<plural>_*.go` with the previous files. The operation just migrated may differ by an expected rename or a structural change. Every other operation is unchanged. Migration to SSOT aligns SDK naming and behavior across objects on purpose. Method names (`Alter`, `Create`, `Alter<Variant>`), request and options names, field names, enum types and constants, and strict enum conversions follow one convention, so renames and type changes in the migrated operation and in its callers are the expected outcome, not a gap in SSOT. When a handwritten operation cannot be expressed, extend SSOT (the generator is not a closed set); do not keep the handwritten operation for that reason. Open items that are accepted for now and worked on separately: the exclusive `SET` groups of a statement (see the `Set` rule), and a declarative rule for conflicting fields of `SET`, which stays a validation in the SDK ext. Set `SdkDefineFromSsot()` and delete the handwritten definition only after every operation has moved.

Public documentation only. Implement a command, clause, column, or parameter when a public Snowflake page for this object shows it: the SQL reference, or the user guide when no SQL reference page exists. A missing page is not filled from another object, from the parser, or from a live query. Record what was left out, which page was checked, and where the capability was seen. `CREATE OR ALTER` is the exception: never implement it and never list it as left out, because our resources do not use it. Parameters and tags stay off unless that page shows them. When the default SQL reference URL does not exist, override it with `SdkCreateDoc`, `SdkShowDoc`, `SdkDropDoc`, `SdkAlterDoc`, or `SdkDescribeDoc`.

When the public pages give one Snowflake object a dedicated CREATE and a dedicated ALTER for each role, define those roles as variants of one base. Warehouses are the reference. Register each role in [`All()`](defs/all.go). Its `NamePlural` is the base's, so the methods share one SDK interface. Its `Name` starts with the base `Name`. The method names are `Create` and `Alter` plus the rest of that name: `ReplicationGroupSecondary` is `CreateSecondary` and `AlterSecondary`. Set `Variant.RequestObjectName` when the query struct should not be `Create` or `Alter` plus the full variant name. `SecondaryReplicationGroup` yields `CreateSecondaryReplicationGroup`. The variant fills `Create` and `Alter` and sets no generators. The base keeps the shared interface, SHOW, DROP, and the CREATE and ALTER that belong to the base. Each other role sets `Variant.Of` to the base. The base turns on `SdkCreateForVariants()` and `SdkAlterForVariants()` as separate settings, one step each. The step that turns one on also removes those clauses from the base statement, or removes the custom operation that was emitting them, and moves the ext tests with them. Set `Variant.CreateName` or `Variant.AlterName` when the SQL object words differ from the base object type. Leave them empty when the words are the same and only the clauses differ. A secondary replication group is that case: the primary keeps the normal CREATE and the source-account ALTER, and the secondary keeps `CREATE ... AS REPLICA OF` and the target-account ALTER (`REFRESH`, `SUSPEND`, `RESUME`). SHOW stays on the base when one SHOW returns every role. An ALTER block's query struct is named from the object that owns the ALTER, so the secondary suspend block is `ReplicationGroupSecondarySuspend`. Do not put every clause on one CREATE and one ALTER. Do not add the second CREATE as a custom operation. Variant CREATE includes `OR REPLACE` and `IF NOT EXISTS`. Set `Create.WithoutOrReplace` when the page has no `OR REPLACE`. The base uses `SdkCreateWithoutOrReplace()` for the same omission. `WithVariants` stays the mechanism for alternatives inside one clause.

When a public page shows a command and no column list, the columns come from an uncommitted integration test. Give it a build tag so `go test ./...` does not run it. The test uses the default Snowflake profile, creates only what that command needs, runs the command, logs column names, database types, and every row, and drops what it created. It is not kept in the repository. After that test has been run, put those columns on the matching `Columns` list in the logged order and enable the generator setting for that command. Record that the list came from the probe. A string column that came back null is optional in SHOW and in the DB row. A time column that is nullable in the driver is `OptionalInDb` only: an optional plain time is not mapped, and the plain field stays `time.Time`. Do not mark `name`, `database_name`, or `schema_name` optional when the SHOW row's `ID()` is built from them. A column list from a page is checked against the live output too. A documented column that the command does not return is always NULL, so it is left out and the gap is recorded. A returned column that the page does not list is added when no documented column carries that value, and the gap is recorded as well. For failover groups the page lists `read_only`, SHOW returns `is_primary_read_only`, and `error_integration` is not documented at all.

When a public page shows ALTER and does not list SET, UNSET, or RENAME, those clauses come from the same kind of uncommitted test. It runs each clause the way other objects spell it, logs the statement and the error or the SHOW row after it, and drops what it created. After that test has been run, add a clause that succeeded and leave out a clause Snowflake rejected. A field that SET and UNSET can change is not ForceNew.

Each step enables one generator flag, or one operation setting inside `WithSdk()`. SHOW and DESCRIBE are separate settings of schema generation, object assertions, and show-output assertions. Regenerate with `--filter-object-names` after reading that generator's `--help`. `make generate-sdk` filters on `NamePlural`. The resource generator, model builders, resource assertions, and parameter assertions filter on `Name`. Snowflake object assertions, show-output assertions, and show-output schemas filter on `sdk.<Name>` for SHOW and `sdk.<Name>Details` for DESCRIBE. Do not edit `*_gen.go`. Extension files hold hook bodies and other custom code. A `-check` target restores uncommitted generated diffs, so run it only after those files are committed.

1. **Definition.** Add `defs/<plural_snake_case>_def.go` and register the object in `All()`. Read an existing handwritten SDK definition first, as the paragraph above describes, including a closely related object's definition when this object has none. Registration runs `ValidateObject`, so the definition is valid with every generator still off. Attributes, [`Create`](object.go) / [`Alter`](object.go) clauses, and `Show` / `Describe` `Columns` may be filled before the generator that reads them is enabled. A `Readonly` SHOW or DESCRIBE column stays off `Attributes`. A writable output column is that same attribute. An explicit SQL clause is listed on that statement. Leave out a clause the current SQL helpers would misspell, and record it. A comment on the definition states facts only, with no dates and no status. `AlterList` emits a parentheses list with no equals after the SQL text. A list that comes before its keyword uses `Reverse()` on the list parameter. The values print first and the SQL text follows. SET and UNSET attributes go to `ssot.AlterSet(...)` and `ssot.AlterUnset(...)`; enclose them in `ssot.AlterGroup(...)` values only when Snowflake rejects them in one statement, as [ALTER statements](#alter-statements) describes. No `Generators` entry yet. A dedicated CREATE and ALTER per role is another object in `All()`, as the variants paragraph describes. That object sets no generators.
2. **SDK.** One operation at a time: `SdkCreate()`, `SdkShow()`, `SdkDrop()`, `SdkAlter()` (`make generate-sdk`). `SdkCreateForVariants()` and `SdkAlterForVariants()` are their own settings, one each, after the base CREATE and ALTER. Turning one on also removes the base clauses or the custom operation the variant now emits, and moves that operation's ext tests. A new object also sets `SdkDefineFromSsot()`. An existing handwritten SDK definition does not. It replaces that one operation with the matching `FromObject` call, as the paragraph above describes, and diffs the generated files. Show needs `Columns` first. Enabling show or describe without `Columns` panics. The generator does not add the interface to `Client`; that field and its constructor stay in `pkg/sdk/client.go`. Show emits `ObjectType()` as `ObjectType<Name>`. That constant, its plural, and the singular-to-plural map stay in `pkg/sdk/object_types.go`. `SdkShowOptionalIn` emits `IN` for account, database, and schema, and `SdkShowByIDIn` is the matching ShowByID filter. `SdkShowOptionalInAccount` emits only `IN ACCOUNT <account>`. `SdkShowOptionalExtendedIn` also emits application and application package. `SdkShowOptionalExtendedInWithoutSchema` emits account, database, application, and application package, for a SHOW that has no schema level, such as `SHOW SCHEMAS`. It cannot be combined with another IN option, and `SdkShowByIDExtendedInWithoutSchema` is the matching ShowByID filter. An empty ShowByID filter list emits `LIKE`. `SdkShowByIDNoFiltering()` emits ShowByID with no filter and cannot be combined with another filter. `SdkShowByIDPredicate` selects the FindFirst match: name, full id, account name, or name and account locator. When SHOW omits `database_name` or `schema_name` and `ShowByID` needs them, add each as a `Show.Columns` entry with `SdkShowPlainOnly(&attr, "string")` and turn on `SdkShowByIDFromIdentifier()` with an IN `ShowByID` filter. The generated `ShowByID` copies them from the identifier, as `SdkDescribeDetailsFromIdentifier()` does for DESCRIBE. Empty keeps the default, which is name, or full id for a schema object with arguments. When the public page omits `IF EXISTS`, probe the clause before leaving it out. `SdkDrop()` still emits `IF EXISTS`. Add an opt-out only after Snowflake rejects the clause. `SdkDropSafelyHook()` is for a pre-drop step the public page shows. Leave it off when the page shows none. `DropSafely` then drops directly. Write the SDK ext for hook bodies and the `*_ext_test.go` companion for the operation just enabled. An object with parameters then enables `SdkShowParameters()` and `SdkShowParametersDetails()`, one step each. That step also adds the `ParameterLevel<Name>` constant and its `parameterdefs` alias, the `<Name>Parameter` enum in `pkg/sdk/generator/defs/parameters_def.go`, and the `ParameterType` value Snowflake reports. The `ShowParameters` body goes in the SDK ext, using `ParametersIn.Object` when `ParametersIn` has no field for the object.
3. **DESCRIBE.** When the published page lists columns, enable `SdkDescribe()` from that list, after checking it against the live output as the probe paragraph describes. When the page has the command and no columns, use the uncommitted probe above, then enable `SdkDescribe()` from that output. `SdkDescribeDoc()` points at the page that shows the command. The default result is one value. A property-list result uses `DescribeRows` and `SdkDescribeMapping(SdkDescriptionMappingSlice)`, then `SdkDescribeDetails` and `SdkDescribeDetailsMethod()`. That path does not use `SdkDescribeDetailsFromIdentifier()`. When a columnar DESCRIBE omits `database_name` or `schema_name` and `ID()` needs them, add each with `SdkDescribePlainOnlyField` (`DatabaseName` or `SchemaName`, kind `string`) and turn on `SdkDescribeDetailsFromIdentifier()`. It is not a `Columns` entry. `convert` skips it. The generated `DescribeDetails` copies it from the identifier. `SchemaObjectIdentifier` allows both names. `DatabaseObjectIdentifier` allows `DatabaseName`. When every plain-only field is one of those, `additionalConvert` is not generated. A plain-only field outside that set is filled by `additionalConvert`. When the details struct has the identifier parts, the generator emits `ID()`. Otherwise write `ID()` in the SDK ext file. When the row already has every column `ID()` needs, the generator emits `ID()` from those fields. Do not write that method in the SDK ext file. Do not add plain-only fields for them. The test client `Describe` calls the SDK `Describe`.
4. **Object assertions.** `WithObjectAssert(ObjectAssertShow())` (`make generate-snowflake-object-assertions`). `ObjectAssertDescribe()` is its own step, and only when describe columns exist. The generated show fetch calls `testClient.<Name>.Show`, which is `ShowByID`. The describe fetch calls `testClient.<Name>.Describe`. Each method has to exist on the test client or the assertion package does not compile. The details value needs `ID()`, from the DESCRIBE step: the row columns when they are present, or the plain-only fields when a column is missing. `WithNoIdentifiableObject()` is for a describe value that still has no `ID()`, such as a property-list row. Creating and dropping the object stays with the integration tests. `WithObjectParametersAssert()` (`make generate-snowflake-object-parameters-assertions`). Enable it only when the object has parameters, once the [catalog](defs/parameters.go) has entries for `ParameterLevel()` and the SDK has the `<Name>Parameter` constants, which the SDK parameters step creates.
5. **SDK integration tests.** In `pkg/sdk/testint/`, with build tag `non_account_level_tests` unless the test changes account settings. When the public page says the object needs a specific Snowflake edition, remind the user and wait for confirmation before running the test. Use the object assertions from the previous step. Cover each operation the SDK has: create, alter (not `SET TAG` and `UNSET TAG`, which only `pkg/sdk/testint/tags_integration_test.go` tests; the `TAG` clause stays in create), drop of an existing object, drop of a missing object, `IF EXISTS` on a missing object when the statement has it, `DropSafely` when the SDK has it, each SHOW clause the statement has, `ShowByID` for the same name in two schemas, `ShowByIDSafely`, and describe of an existing object and of a missing one. Leave out a clause the statement does not have. An optional text column that comes back as `""` is asserted as that empty string. `HasNoX` means the pointer is nil. A stage path in a string clause is `stage.Location()`, which quotes the fully qualified name. An unquoted `@db.schema.stage` is folded to uppercase and misses a mixed-case test database or schema.
6. **SHOW and DESCRIBE schemas.** `WithSchema(SchemaShow())` (`make generate-show-output-schemas`). `SchemaDescribe()` is its own step, and only when describe columns exist. The schema and mapper are built from `Columns`. A `SdkDescribePlainOnlyField` stays on the SDK details struct and is left out of the DESCRIBE schema and mapper. SHOW writes `schemas.Show<Name>Schema` and `<Name>ToSchema` in `<snake>_gen.go`. DESCRIBE writes `schemas.Describe<Name>DetailsSchema` and `<Name>DetailsToSchema` in `<snake>_desc_gen.go`. The resource step needs the show schema: the generated show-output hook references `schemas.Show<Name>Schema`.
7. **Resource.** `WithResource()` (`make generate-resource`) and the hooks that step generates. Generate the describe SDK call, describe output schema, and describe output set when describe columns exist. Omit those hooks when there is no describe. Omit parameter hooks and the parameters generation part when the object has no parameters. Omit set and unset when the statement has no SET or UNSET. When every field is ForceNew, the constructor omits `Update`, so there is no update id to keep used. `WithAfterAlter(ExtCall())` with a body that returns nil is for an `Update` that is still generated and would otherwise leave the parsed id unused. A config field that SHOW does not return stays in the set-state-from-config list so Read keeps the configured value. `SupportsRenameTo` is emitted on the identity schema. `WithHierarchyRename(Generated())` follows it, described under Resource generator. `Schema` keeps `WithHierarchyRename(ExtCall())`. `WithIdentitySchema(ExtCall())` is for an identity schema that differs from that. See [Resource generator](#resource-generator). Do not register the resource in this step. An entry in `acceptanceTestsProvider()` is visible to every acceptance test. Do not add a preview feature constant. That waits for provider registration.
8. **Resource helpers.** One flag per step: `WithModel()` (`make generate-resource-model-builders`), `WithResourceAssert()` (`make generate-resource-assertions`), `WithShowOutputAssert(ShowOutputShow())` (`make generate-resource-show-output-assertions`). `ShowOutputDescribe()` is its own step when describe columns exist. `WithResourceParametersAssert()` (`make generate-resource-parameters-assertions`), only when the object has parameters.
9. **Acceptance test.** One `TestAcc_<Object>_BasicUseCase` in `pkg/testacc/`, with build tag `non_account_level_tests` unless the test changes account settings, plus a helper client. Use the generated model and assertions, including an object assertion. Register the resource in `acceptanceTestsProvider()` in `pkg/testacc/1_setup_provider_test.go` in this step, not earlier. Do not add a preview feature constant or preview wrappers on that provider. Those wrappers call `StringToFeature`, which accepts only `ValidPreviewFeatures`, the same allow-list as `preview_features_enabled`. `AllPreviewFeatures` is what `docs/index.md` writes into that field. Create, read, and update stay tracking wrappers. Generated delete calls `DropSafely` through the tracking wrapper. Register destroy checking in `pkg/testacc/2_check_destroy_test.go` through `ShowByID`. A config field that SHOW does not return is listed in `ImportStateVerifyIgnore`. So is an optional SHOW string that comes back nil: Read leaves it absent when the config omits it, and import writes that nil as `""`. A nested show or describe string that the mapper leaves unset is stored as `""`, so that output assertion expects the empty string. A resource string that `SetConfigFields` copies from a non-nil SHOW pointer is present, including a pointer to `""`. The SDK object assertion still treats a nil value as unset. The test does not enable a preview feature.
10. **Data source.** `WithDataSource()` (`make generate-datasource`) writes `pkg/datasources/<plural_snake>_gen.go`, see [Data source generator](#data-source-generator). Add the name constant to `pkg/provider/datasources`. Register it in `acceptanceTestsProvider()` only. `PreviewFeature` stays unset, so the read is `TrackingReadWrapper`. Do not add a `previewfeatures` constant and do not list one in `allPreviewFeatures`. Hand-written parts go in the object's `*_ext.go` through hooks.
11. **Provider registration, docs, and examples.** Move the resource and the data source from `acceptanceTestsProvider()` into `pkg/provider/provider.go`. Set `PreviewFeature` and regenerate so a generated Delete uses `PreviewFeatureDeleteContextWrapper`. With `Constructor` set to `Generated`, create, read, update, and the description use the preview wrappers and the preview mark in the same regeneration. Otherwise the ext wraps create, read, and update with the matching preview wrappers. A custom `templates/resources/<name>.md.tmpl` has to split the `<preview_feature>` mark off the description. For a resource that is always preview and never deprecated, one line does it: `{{- $description := index (split .Description "<preview_feature>") 1 | trimspace -}}`. Import stays `TrackingImportWrapper`. There is no preview import wrapper. Setting `PreviewFeature` and regenerating also switches the data source read to `PreviewFeatureReadWrapper` and adds the preview mark to its description. Add `<Name>Resource` and `<Plural>Datasource` to the preview feature constants, `allPreviewFeatures`, and the `StringToFeature` test. Docs templates use subcategory `Preview`. `make generate-docs-additional-files` writes the preview lists from `allPreviewFeatures` and the provider maps. `make generate-issue-labels` adds the resource and data source labels. The current unreleased section of `MIGRATION_GUIDE.md` records the new preview feature.

### Later

The SDK field chain comes from `Columns` when `SdkShow()` or `SdkDescribe()` is passed to `WithSdk()`. That option also
supplies the Show or Describe method: the query struct, ShowByID filtering, the ShowByID find predicate, and `DescriptionMappingKind`. A handwritten
field chain, and a handwritten Show or Describe call, are still the source when the matching setting is off. Keep that
chain in sync with `Columns`.
See [PairedStructs](../../sdk/generator/README.md#pairedstructs).
