## SDK integration tests generator

Generates the integration tests every SDK object needs from its [SSOT](../../../internal/ssot/README.md) definition. Coverage
is enforced: each case the object has the capability for is generated, and what the generator cannot know is filled in
the ext file. The cases run on a hand-written suite, the counterpart of the SDK unit tests harness. The generator only
binds the object to it. The suite is in the `0_generated_integration_tests*_test.go` files, one file per case kind, starting
from [0_generated_integration_tests_test.go](../0_generated_integration_tests_test.go).

```shell
make generate-sdk-integration-tests SF_TF_GENERATOR_ARGS='--filter-object-names=ComputePool'
make generate-sdk-integration-tests-check
```

### Files of one object

| File                                                     | Content                                                                 |
|----------------------------------------------------------|-------------------------------------------------------------------------|
| `pkg/sdk/testint/<plural>_integration_gen_test.go`       | the case keys and types, the context ext changes, the registration of every case, the method of each case with steps, the operations |
| `pkg/sdk/testint/<plural>_integration_ext_test.go`       | the fixtures and the case changes set from `init()`, the cases the generator does not produce, and the manual cases |

After onboarding, the object has no other integration test file: a test the generator cannot produce is an additional
case in the ext file.

The suite works like `resource.Test` of the acceptance tests, with sub-tests instead of steps. `TestInt_<Plural>` runs
`<prefix>IntTests.Suite`. The generated constructor registers each case in catalog order, as a case kind of the suite,
so the sequence of a case is written once for every object:

| Case kind                  | Cases                                                            | What it does                                                                  |
|----------------------------|------------------------------------------------------------------|-------------------------------------------------------------------------------|
| `newIntTestCreateCase`     | `create_basic`, `create_complete`                                | builds the request, SDK CREATE, cleanup, asserts SHOW, SHOW PARAMETERS and DESCRIBE |
| `newIntTestAlterCase`      | `alter_set_unset_all`                                            | sets up an object, SDK SET, asserts, SDK UNSET, asserts, compares the parameters |
| `newIntTestInvalidUnsetCase` | `alter_invalid_unset_<field>`, such as `alter_invalid_unset_auto_suspend` | sets up an object, asserts the field, SDK UNSET of the field, asserts it |
| `newIntTestRenameCase`     | `alter_rename`                                                   | sets up an object, SDK rename, only the new identifier exists                  |
| `newIntTestDropCase`       | `drop_existing`, `drop_safely_existing`                          | sets up an object, SDK DROP, the object does not exist then                    |
| `newIntTestMissingCase`    | `drop_missing`, `drop_if_exists_missing`, `drop_safely_missing`, `show_by_id_missing`, `show_by_id_safely_missing`, `describe_missing` | calls the SDK with a missing identifier and checks the error the framework knows for the call |
| `newIntTestShowCase`       | `show_basic`, `show_like`, `show_starts_with`, `show_limit`      | sets up objects and compares the identifiers SDK SHOW returns                  |
| `newIntTestCustomCase`     | a manual case                                                    | runs the ext method named after the case                                      |
| `newIntTestSkippedCase`    | an excluded case                                                 | skips with the reason of the exclusion                                        |

### Framework contract

Every registration has the same shape: `newIntTest<Kind>Case(key, operations..., argument)`.

- **The key** is a constant of `intTestCaseKey[*<prefix><Variant><Kind>Case]`, so ext gets the case typed from the suite.
- **The operations** are what is specific to the object, one per task: `<prefix><Variant>Create`, the SDK CREATE a
  create case tests; `<prefix><Variant>Helper`, which creates the objects a case needs with the helper client's
  `Create<Variant>WithRequest` and drops them when the test ends with its `DropFunc`, which drops if it exists; and
  `<prefix><Variant>Alter`, `<prefix>Drop`, `<prefix>Show`, and `<prefix>Describe`. Each only adapts signatures: SDK
  method values and method expressions, and helper client methods. Each is built for the test of the case, so a case
  can run alone with `-run`. A case calls the SDK for the statement it tests, and the helper for the objects it only
  needs.
- **The argument** is the method of the context named after the case, a framework value such as `intTestDropSafely` or
  `intTestShowLike`, or the reason of a skipped case.

A case keeps the operations it takes as type parameters constrained by small interfaces, such as `intTestHelperOperation` or
`intTestCaller[ID, intTestDropCall]`, and calls them in `Run`. Its type arguments are the identifier, its operations,
and the types of its steps, such as `intTestDropCase[sdk.AccountObjectIdentifier, warehousesHelperOperation,
warehousesDropOperation, warehousesShowOperation]`. The missing case takes different operations in different cases, so
its type has only the identifier. The calls belong to their operations: a Drop operation takes only an
`intTestDropCall`, and each call constant knows the error the SDK returns for a missing object. A case that passes a
call of another operation does not compile.

A case with steps gets them from a generated method of the context named after the case, such as
`createComplete`, which builds the requests and the assertions of each step side by side:

```go
func (c *warehousesIntTestsContext) createComplete(t *testing.T, id sdk.AccountObjectIdentifier) warehousesCreateSteps {
	t.Helper()

	req := sdk.NewCreateWarehouseRequest(id).
		WithResourceMonitor(c.ResourceMonitor.get(t, case_warehouses_create_complete)).
		WithMaxConcurrencyLevel(1)

	return warehousesCreateSteps{
		Create: warehousesCreateStep{
			Request: req,
			Assert: objectassert.Warehouse(t, id).
				HasResourceMonitor(*req.ResourceMonitor),
			// Left to ext: State, ...
			Parameters: objectparametersassert.WarehouseParameters(t, id).
				HasMaxConcurrencyLevel(*req.MaxConcurrencyLevel).
				HasMaxConcurrencyLevelLevel(sdk.ParameterTypeWarehouse),
		},
	}
}
```

A step (`intTestStep`) is the request of one statement with the SHOW, SHOW PARAMETERS, and DESCRIBE assertions after
it, and the fields it has to change (`Changed`) or the parameters it restores (`RestoredParameters`). A create case has
one step; an alter case has the `Create`, `Set`, and `Unset` steps, and an alter invalid unset case the `Create` and
`Unset` steps. The object assertions read Snowflake only when they are verified, so the method builds them before the object
exists. The other kinds have no steps to build.

A case runs with the operations, which say how to call Snowflake for the object, and the steps, which say what one case
sends and asserts. `Run` runs each step with the statement it gives it: the hooks of the step apply the ext changes of
its request first, and, except for the CREATE before an ALTER, verify the step after it:

```go
c.Set.runAndVerify(t, id, steps.Set, func(req *Set) {
	requireChangedFields(t, steps.Create.Request, req, steps.Set.Changed)
	alter.set(t, id, req)
})
```

Only the create, alter, and invalid unset kinds have steps: their requests and assertions come from the SSOT and differ
per object, so ext may change them through the hooks. Drop, rename, show, and missing do the same for every object:
the operation builds the request from the identifier, and the expectation is fixed in the framework, so they have no
steps and no hooks, and their `Run` is arrange, act, and assert with the operations. An object that behaves otherwise
gets a manual case.

The generated aliases are in one block per variant: the case types after the keys, the steps types and step types in
`// Cases.`, and the operation types in `// Operations.`, each in catalog order. An alias with more than three type
arguments has one per line.

### Model and templates

The SSOT adapter fills [the model](model.go) with names and plain data only: request and field names, value kinds, enum
constants, and assertion shapes. The templates build every Go expression and generated name from them, such as
`sdk.New{{ .SdkRequest }}`, `With{{ .Name }}(...)`, `Has{{ .Column }}(...)`, and `{{ .Prefix }}IntTestsContext`.

The templates do not know the case kinds. [The catalog](cases.go) lists each case with the spec of its framework kind,
such as `dropCase("intTestDropSafely")`, and whether each variant runs it too. A spec ([specs.go](specs.go)) is data built by
the constructor of its kind: the operations of the kind, when an object has the case, the framework value of its
argument, and, for a kind with steps, its steps and their types. The steps of a create or alter case come from recipes, such as `CompleteCreate` or `SetAll`: the requests
the adapter builds for each variant. The alter invalid unset row is one case for each `InvalidUnset` of a variant, and its steps come from it. So the model has one uniform `Case`, and the templates render every case the same
way: [case_names.tmpl](templates/sub_templates/case_names.tmpl), [registrations.tmpl](templates/sub_templates/registrations.tmpl),
and [cases.tmpl](templates/sub_templates/cases.tmpl). A new case of an existing kind is one catalog row, a new kind is
one spec constructor and one framework file, and the templates change only when an operation does.

### Input

An object opts in with `ssot.WithIntegrationTests(...)` and must have `ssot.SdkDefineFromSsot()`. The generator reads
only the SSOT. Request types and fields come from the SSOT request rules (`Object.SdkRequestName`, `SdkRequestFields`,
`SdkFieldName`), which the SDK generator uses too, so the tests follow the SDK it generates.

- `IntegrationTestsAccountLevel()` puts the tests under `account_level_tests`. The base object decides for its variants.
- `IntegrationTestsExclude(case, reason)` generates the case as `t.Skip(reason)`. The reason is required.
- `IntegrationTestsManualCase(case, reason)` registers a catalog case that ext writes, for one whose generated body
  does not fit, such as a SHOW option Snowflake ignores. The suite runs the ext method named after the case, such as
  `showStartsWith`, so a missing one does not compile. The reason is required and is written at the registration. A
  manual case should assert the current behavior, so that a change of Snowflake fails it.
- `IntegrationTestsSkipField(attribute, reason)` leaves the attribute out of every generated request: CREATE of
  `CreateComplete`, and SET and UNSET of `AlterSetUnsetAll`. It is for a field whose statements do not fit the
  generated cases, such as one Snowflake accepts in SET but rejects in UNSET. The creates then assert its column with
  the `Default`, and ext covers the field with the statements that fit it, in another case. A required field cannot be
  skipped: the SDK constructor takes it. A skip that leaves nothing out fails the generation, and so does a request that
  would send two attributes the object declares as conflicting (`Validations`), so one of them has to be skipped.
- `IntegrationTestsUseMethod(operation, method)` makes the cases of `Create` or `Alter` call a custom SDK method, such
  as `AlterWithSuspend`, which has to be declared in `CustomInterfaceMethods`.

#### Variants

A variant (`VariantOf`, such as an adaptive warehouse) is generated with its base when it has `WithIntegrationTests` too.
Its options apply to the variant: the exclusions use the catalog names, such as `CaseCreateComplete`. The base object
is the base variant, with an empty name, and each variant is a variant of its own. A variant has its own create and ALTER requests, ext cases, helper client methods, and
`create_basic`, `create_complete`, `alter_set_unset_all`, and alter invalid unset cases, named after the variant:
`create_basic_adaptive`, `CreateAdaptiveWithRequest`, `warehousesAdaptiveObject`.
Drop, show, describe, and rename are cases of the object.

A variant can read the SHOW columns of its base. The expected value of such a column after a create comes from the
attribute of the variant with the name of the column first: its `Default`, or its `FixedValue`, such as `INTERACTIVE`
for the type of an interactive warehouse. So a variant owns its expected values, and the column has the expected value
of the base only when the variant has none.

Values are fields of the attribute. A `Default` is the Snowflake default, so it needs no comment; a comment states only
what the definition does not show, such as a TODO or a constraint of Snowflake:

| Attribute                  | Value sent                                                                  |
|----------------------------|-----------------------------------------------------------------------------|
| `TestValue`                | always wins                                                                 |
| int                        | `Default` + 1, or `Min`, or 1; SET sends one more; above `Max`, below the `Default` |
| bool                       | the opposite of the `Default`, or true                                      |
| enum                       | the first canonical value that is not a default; SET of a required field the second |
| `comment`                  | `random.Comment()`                                                          |
| other strings, lists       | `TestValue` is required; generation panics without it                       |
| identifier, list of them   | a fixture of the cases, such as `ResourceMonitor`, see [Fixtures](#fixtures) |

A value differs from the `Default`, so the request changes what Snowflake reports. Set `TestValue` only when the
choice is not arbitrary, such as a value that has to go with another field of the request.

A required CREATE field is an argument of the SDK constructor, with the same value in every create request and in the
basic request of the create operation, such as `sdk.NewCreateComputePoolRequest(id, 1, 1, sdk.ComputePoolInstanceFamilyCpuX64Xs)`.

#### Columns

The generator asserts every column of a step it has a value for, and leaves the others to ext. The request is not the
assertion: a create that sends nothing still asserts what Snowflake reports for each column.

| Step                                               | Columns                                     |
|----------------------------------------------------|---------------------------------------------|
| CREATE of `CreateBasic` and `CreateComplete`       | every SHOW column                           |
| DESCRIBE of `CreateBasic`                          | every DESCRIBE column                       |
| SET and UNSET of `AlterSetUnsetAll`                | the SHOW columns of the fields it sends     |
| CREATE of an alter invalid unset case              | the SHOW column of its field                |

The generator asserts each column with the first of:

1. the value the request sends, when the column reads it as it is sent;
2. the identifier of the object, for `name`, `database_name`, and `schema_name`: `HasName(id.Name())`;
3. the SSOT expected value of the column: `Default` after CREATE and DESCRIBE, and after UNSET unless the field has an unset fallback;
4. `Has<X>NotEmpty()` for a time column that is not optional in SHOW, such as `created_on`, after CREATE and DESCRIBE.

An expected value is `ssot.DefaultValue(v)` with `Has<X>(v)`,
`ssot.NotEmptyValue()` with `Has<X>NotEmpty()` for a string or a time Snowflake chooses, such as a uuid, and
`ssot.OneOfValues(v...)` with `Has<X>OneOf(v...)` for a state that is still changing; the object assertion needs that
method. No value is implied, never stated: see below. `Default` is the value of an attribute that is not set, after a CREATE that does not send it and after UNSET. An
optional SHOW column does not mean it has no value: Snowflake can report a default, such as a warehouse with one cluster.

An optional attribute without `HasSnowflakeDefault` implies no value: `HasNo<X>()` for a column that is optional in SHOW,
a list, or an account object identifier, such as the resource monitor of a warehouse (its object assertion has a
hand-written `HasNo<X>` for the empty identifier), or `Has<X>("")` for a plain string, such as its comment. A definition
cannot state it, and validation rejects it, so the comment and the resource monitor of a warehouse have no `Default`.
A read-only string that is empty, such as the error code of a compute pool, has `ssot.DefaultValue("")`. An attribute
with `HasSnowflakeDefault` and no `Default` has no expected value.

An UNSET field with an unset fallback, an `UpdateMapping` such as `ssot.IntAttributeWithSpecialDefaultUnsetFallbackUpdate`,
leaves another value after UNSET than after a CREATE that does not send it, so the resource sends SET instead, such as
`AUTO_SUSPEND = 600` of a warehouse. The UNSET of `alter_set_unset_all` leaves it out, with its assertion; SET still
sends and asserts it. It has a case of its own, `alter_invalid_unset_<field>`, such as
`alter_invalid_unset_auto_suspend`: it asserts the `Default` after the basic create, which validation requires, and
UNSETs the field. The mapping says only that UNSET leaves another value than the `Default`, so the generator has no
expected value after UNSET: the step requires ext, which asserts what Snowflake reports, such as no AUTO_SUSPEND, so the
case fails when Snowflake fixes the UNSET.

A column without a value is left to ext. The case method lists it in a `// Left to ext:` comment after the step. An
expected value holds in every case, or it is not one: a column whose value depends on when SHOW runs, such as the state of a starting
warehouse, or on another field of the request, such as a compute pool created for an application, has none, and ext
asserts it in the case that knows the request. Nothing forces ext to assert it, because the assertions do not tell which columns
they covered; the case only fails when the generator and ext assert nothing at all in a step, with the code to paste.

The catalog parameters of an object, which its `Parameters` clause spreads, are request fields too, with the values of
their kind: int, bool, string, or an object identifier (a fixture). The object needs `WithObjectParametersAssert`. After
CREATE and SET, `SHOW PARAMETERS` is asserted with the value and the level of the object. After UNSET, each parameter has
the value and the level it had before SET: the default depends on the account and on the type of the object, so it is
not asserted.


### Cases

In run order: `create_basic`, `create_complete`, `alter_set_unset_all`, an `alter_invalid_unset_<field>` for each unset
fallback (each also once per variant), `alter_rename`
when the object supports it, `drop_existing`, `drop_missing`,
`drop_if_exists_missing`, `drop_safely_existing`, `drop_safely_missing`, `show_basic`, `show_like`, `show_starts_with`,
`show_limit`, `show_by_id_missing`, `show_by_id_safely_missing`, `describe_missing`, then the cases the ext file adds.

A successful SHOW by identifier and DESCRIBE are not cases of their own: every create case reads the object back with
`SHOW ... LIKE`, and `create_basic` also with DESCRIBE. The SHOW cases test the filters, with the identifiers of the
objects they create: `show_like` and `show_starts_with` return exactly the matching object and not a second one, and
`show_limit` returns two of three objects that match `LIKE`, without assuming the order. Each case has a key, such as
`case_warehouses_create_complete`, with its sub-test name and the type of its case.

### Ext API

The ext file changes the generated cases from `init()`, like the SDK unit tests ext files change theirs. The context
`<prefix>IntTestsContext` has the suite and one fixture per request field that is an existing object. `<prefix>IntTests.Suite.Get(key)`
returns the case of a key with its type, so ext calls the changes of that case kind.

```go
func init() {
	computePoolsIntTests.Suite.Get(case_compute_pools_create_complete).Create.
		modifyAssertions(func(a *objectassert.ComputePoolAssert, req *sdk.CreateComputePoolRequest) {
			a.HasState(sdk.ComputePoolStateSuspended)
		})

	computePoolsIntTests.Suite.Get(case_compute_pools_alter_set_unset_all).Unset.
		modifyAssertions(func(a *objectassert.ComputePoolAssert, _ *sdk.ComputePoolUnsetRequest) { ... })

	computePoolsIntTests.Suite.AddCustomCase("create_with_auto_resume", computePoolsIntTests.createWithAutoResume)
}

func (c *computePoolsIntTestsContext) createForApplication(t *testing.T) sdk.AccountObjectIdentifier { ... }
```

#### Fixtures

A request field that is an existing object, such as a resource monitor, is sent from a fixture. The case creates it
before the object, so the object is dropped first. The factory of a fixture is:

- generated when the SSOT attribute names its `RelatedResource`: `Create(t)` of the helper client of that object, which
  returns the object and its cleanup;
- otherwise the `create<Field>` method of the context, which ext writes, such as `createTables`. A list of identifiers,
  or an identifier without a `RelatedResource`, always needs one.

`override(create)` replaces the factory for every case, and `overrideIn(key, create)` for one case.

#### Case changes

A case with steps has one field per step: `Create` for the create cases, and `Create`, `Set`, and `Unset` for
`AlterSetUnsetAll`. The field holds the hooks of the step (`intTestStepHooks`): ext registers them once, and every run
applies them to the step the generated method builds. Each step has `modifyRequest`, `modifyAssertions`, and
`replaceAssertions`. They return the hooks, so the calls chain, and calling one twice adds both. The assertions of a step are the ones after its statement, so
`Unset.modifyAssertions` asserts the object after UNSET.

- `modifyRequest(func(t, req))` changes the request the case sends, after the generator built it, such as a value that
  depends on the account. The derived assertions are built with the request, before the change, so they expect the
  value the generator sent: a change of a field they assert fails that assertion, and the step needs
  `replaceAssertions`.
- `modifyAssertions(func(a, req))` adds assertions after the derived ones of the same step: the columns the generator
  leaves to ext, and what a sent field changes. They receive the request the step sent.
- `replaceAssertions(reason, func(t, id, req) Assert)` builds the assertion that runs instead of the derived ones of
  the step, like the generated method builds them, and the test output logs the reason. It is the escape hatch for an
  assertion the generator gets wrong: a generator bug, whose replacement goes with the fix, or a sent value Snowflake
  reports differently. The reason names the issue or the Snowflake behavior. See [Wrong generated code](#wrong-generated-code).

The other cases have nothing to change: they only create a basic object, or none.

#### Other cases

`<prefix>IntTests.Suite.AddCustomCase(name, run)` adds a case the generator does not produce, after the generated ones, in the order
ext adds them. It is usually a method of the context. It uses the operations of the generated file, which create the
object with its cleanup and fail the test on an error: `<prefix>Helper(t).createBasic(t, id)`, or
`create(t, req)` when it changes the request, `<prefix>Alter(t).set(t, id, set)` and `unset(t, id, unset)`, and
`<prefix>Show(t).ids(t, filter)`. It calls the SDK or the helper client for what they do not cover. A request that a
generated case does not build, such as a create with a different combination of fields, is another case. A case with
the same name as another one panics when the ext file is loaded.

A manual case is a method of the context named after the case, such as `showStartsWith` for `show_starts_with`. A case
that excludes a SHOW option Snowflake ignores is better manual, asserting what Snowflake does today, than excluded: it
fails when Snowflake applies the option, which is the signal to generate the case again.

A case is one scenario, a method of its own. Sub-tests group only the variants of that scenario, such as a started and
a suspended warehouse, and never a collection of unrelated scenarios under one case. A case does not repeat what a
generated case asserts: it sends or asserts what no generated request does, such as a statement the SSOT skips, a
request the generator does not build, or a column of another view of the object.

#### Layout of an ext file

The file reads from the registration to the tests, in this order, with a comment opening each section after `init()`:

1. `init()`: the changes of generated cases and the `AddCustomCase` registrations, nothing else.
2. `// Fixtures and manual cases of the generated file.`: the methods the generated file calls, the `create<Field>`
   methods of the fixtures first, then the manual cases.
3. `// Helpers.`: shared set-up and waiting conditions, used by two or more tests. A helper is a method of the context,
   never a package-level function; a helper other tests can use too, such as waiting for a state, is a method of the
   helper client.
4. `// Custom cases.`: the custom cases, in the order `init()` registers them.

A comment is for what the code does not show: the reason of a change in `init()`, a TODO, or a helper or a test whose
purpose is not clear from its name. Like in the generated code, each `Has<X>` of an assertion is on its own line, even
a single one:

```go
assertThatObject(t, objectassert.Warehouse(t, id).
	HasSize(sdk.WarehouseSizeMedium))
```

### Wrong generated code

Fix a wrong generated case where its cause is, from the most to the least preferred:

1. **The SSOT values.** A wrong value or a wrong state after CREATE or UNSET is a wrong or missing `TestValue`,
   or `Default`. An expected value that does not hold in every case is removed, and ext asserts the column in the
   cases that know its value.
2. **The generator.** An assertion that the SSOT values cannot make right is a generator bug. Fix it in
   [derived_assertions.go](derived_assertions.go) when it is small.
3. **An explicit skip in the SSOT**, when the statements of a field or a case do not fit: `IntegrationTestsSkipField`
   for a field, `IntegrationTestsExclude` for a whole case, and `IntegrationTestsManualCase` for a case whose body ext
   writes. Each needs a reason. Cover what is skipped in ext, in another case.
4. **A replacement in ext**, `replaceAssertions(reason, ...)`, for a generator bug that is not fixed yet, or a sent
   value Snowflake reports differently. The reason names the issue or the behavior.

The generator does not detect every wrong assertion, such as a column that reports a resolved value. When it does, such
as a skip that leaves nothing out, or a request with conflicting attributes, the generation fails with the option to
add.

### Enforcement

- A fixture that has no factory does not compile: the `create<Field>` method of the context is missing.
- A step the generator asserts nothing in, and ext does not either, stops the case before it creates anything, with the
  `modifyAssertions` code to paste. A step is never empty.
- The derived assertions read the fields of the generated request when the case method builds them, before ext changes
  the request. A field ext changes or clears fails its assertion; it does not panic.
- A required CREATE field that SET also sends must change, or the case fails: the assertion after SET would otherwise
  pass without SET.
- An excluded case is registered with `newIntTestSkippedCase(key, reason)`, so the reason shows in the generated file
  and in the test output.
- The helper client must have `Create<Variant>WithRequest(t, req)` and `DropFunc`, written by hand like `Show` and
  `Describe`, which the object assertions call, and the helper client of a related object must have `Create(t)`. A
  missing method does not compile. The basic request is the SDK constructor, which takes the required fields.
- A misspelled or removed ext value, case, or manual case method, or a change of the wrong type, does not compile.
- A case name that is registered twice panics when the ext file is loaded.
- A replacement of the derived assertions without a reason panics when the ext file is loaded.

### Planned enforcement

Checks that come after the baseline cases are complete:

- **Column coverage.** Fail a case when a SHOW or DESCRIBE column is asserted by neither the generator nor ext. It needs the
  object assertions to record the columns their `Has` methods assert, which they do not do yet.
- **Untouched columns after SET and UNSET.** A step asserts only the columns of the fields its statement sends, so a column
  it does not change (the nil columns of an adaptive warehouse, the state or the nodes of a compute pool) is asserted in ext,
  with `Set.modifyAssertions` and `Unset.modifyAssertions`.

### Not supported yet

Named alter groups, a SET of a required enum, a required CREATE field that is an existing object, a string that SET can
clear (`StringAllowEmpty`), SHOW IN, same name in different parents, parameters of other kinds than int, bool, string, and identifiers, tags, rename of a
variant, and clients other than the primary one.
