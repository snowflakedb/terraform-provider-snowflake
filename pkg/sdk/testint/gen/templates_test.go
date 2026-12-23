package gen

import (
	"bytes"
	"go/format"
	"slices"
	"testing"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/genhelpers"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/ssot"
	"github.com/stretchr/testify/require"
)

// render is the generated file of the synthetic thing, formatted like the generator writes it.
func render(t *testing.T, m Model) string {
	t.Helper()
	m.PreambleModel = genhelpers.NewPreambleModel("sdk integration tests", "0.1.0")
	var buf bytes.Buffer
	require.NoError(t, IntegrationTestsTemplate.Execute(&buf, m))
	out, err := format.Source(buf.Bytes())
	require.NoError(t, err, buf.String())
	return string(out)
}

func Test_IntegrationTestsTemplate_columns(t *testing.T) {
	a := newThingAttributes()
	a.state = ssot.Attribute{Name: "state", Type: ssot.AttrEnum, Enum: thingMode, Readonly: true, Default: ssot.OneOfValues("FAST", "SLOW")}
	obj := thing(a)
	obj.Show.Columns = append(obj.Show.Columns, &a.state, &a.owner, &a.createdOn)
	out := render(t, modelFromSsot(obj, nil))

	t.Run("the name is asserted with the identifier", func(t *testing.T) {
		require.Contains(t, out, "\treq := sdk.NewCreateThingRequest(id, 1)\n\n\treturn thingsCreateSteps{\n\t\tCreate: thingsCreateStep{\n\t\t\tRequest: req,\n\t\t\tAssert: objectassert.Thing(t, id).\n\t\t\t\tHasName(id.Name()).\n")
	})

	t.Run("a field the complete create promises is asserted without a nil guard", func(t *testing.T) {
		require.Contains(t, out, "\t\t\t\tHasComment(*req.Comment).\n\t\t\t\tHasLevel(req.Level).\n")
		require.NotContains(t, out, "if req.")
	})

	t.Run("a column the basic create does not send is asserted with its Default", func(t *testing.T) {
		require.Contains(t, out, "\t\t\t\tHasNoComment().\n")
		require.Contains(t, out, "\t\t\t\tHasStateOneOf(sdk.ThingModeFast, sdk.ThingModeSlow).\n")
		require.Contains(t, out, "\t\t\t\tHasCreatedOnNotEmpty(),\n")
	})

	t.Run("the other columns are left to ext without a claim", func(t *testing.T) {
		require.NotContains(t, out, "intTestColumn")
		require.NotContains(t, out, "requireColumns")
		require.Contains(t, out, "\t\t\t// Left to ext: Owner.\n\t\t},\n\t}\n}\n")
	})
}

func Test_IntegrationTestsTemplate_emptyStep(t *testing.T) {
	m := modelFromSsot(thing(newThingAttributes()), nil)
	require.NotContains(t, render(t, m), "RequireExt", "a step with assertions does not require ext")

	i := slices.IndexFunc(m.Cases, func(c Case) bool { return c.Name == "CreateBasic" })
	m.Cases[i].Steps[0].Request = Request{Step: "Create"}
	out := render(t, m)
	require.Contains(t, out, "\t\t\tAssert:     objectassert.Thing(t, id),\n\t\t\tRequireExt: true,\n\t\t},\n")
}

func Test_IntegrationTestsTemplate_fixtures(t *testing.T) {
	a := newThingAttributes()
	a.monitor.RelatedResource = &ssot.Object{Name: "ResourceMonitor"}
	out := render(t, modelFromSsot(thing(a), nil))

	t.Run("an identifier of a related object has the standard factory of its helper client", func(t *testing.T) {
		require.Contains(t, out, "\tc.Monitor = newIntTestFixture(thingsCreateMonitor)\n")
		require.Contains(t, out, "func thingsCreateMonitor(t *testing.T) sdk.AccountObjectIdentifier {\n\tt.Helper()\n\n\tobject, cleanup := testClientHelper().ResourceMonitor.Create(t)\n")
	})

	t.Run("a request sends the fixture of its case, by the key of the case", func(t *testing.T) {
		require.Contains(t, out, "\t\tWithMonitor(c.Monitor.get(t, case_things_create_complete))\n")
		require.Contains(t, out, "\t\tWithMonitor(c.Monitor.get(t, case_things_alter_set_unset_all))\n")
	})

	t.Run("another identifier is created by the ext method of the context", func(t *testing.T) {
		out := render(t, modelFromSsot(thing(newThingAttributes()), nil))
		require.Contains(t, out, "\tc.Monitor = newIntTestFixture(c.createMonitor)\n")
		require.NotContains(t, out, "func thingsCreateMonitor")
	})
}

func Test_IntegrationTestsTemplate_registrations(t *testing.T) {
	a := newThingAttributes()
	out := render(t, modelFromSsot(thing(a,
		ssot.IntegrationTestsExclude(ssot.CaseDropMissing, "DROP is ignored"),
		ssot.IntegrationTestsManualCase(ssot.CaseShowLike, "LIKE is ignored"),
	), nil))

	t.Run("an excluded case is skipped with its reason", func(t *testing.T) {
		require.Contains(t, out, "\tc.Suite.Add(newIntTestSkippedCase(case_things_drop_missing, \"DROP is ignored\"))\n")
	})

	t.Run("a manual case runs the ext method named after it", func(t *testing.T) {
		require.Contains(t, out, "\t// show_like is written in ext: LIKE is ignored.\n\tc.Suite.Add(newIntTestCustomCase(case_things_show_like, c.showLike))\n")
	})

	t.Run("a case key has the type of its case, so ext gets it typed from the suite", func(t *testing.T) {
		require.Regexp(t, `\tcase_things_create_basic\s+intTestCaseKey\[\*thingsCreateCase\]\s+= "create_basic"\n`, out)
		require.Regexp(t, `\tcase_things_drop_existing\s+intTestCaseKey\[\*thingsDropCase\]\s+= "drop_existing"\n`, out)
		require.Regexp(t, `\tcase_things_drop_missing\s+intTestCaseKey\[\*thingsSkippedCase\]\s+= "drop_missing"\n`, out)
		require.Regexp(t, `\tcase_things_show_like\s+intTestCaseKey\[\*thingsCustomCase\]\s+= "show_like"\n`, out)
		require.Contains(t, out, "\tthingsDropCase = intTestDropCase[\n\t\tsdk.AccountObjectIdentifier,\n\t\tthingsHelperOperation,\n\t\tthingsDropOperation,\n\t\tthingsShowOperation,\n\t]\n")
		require.Regexp(t, `\tthingsMissingCase\s+= intTestMissingCase\[sdk.AccountObjectIdentifier\]\n`, out)
		require.Regexp(t, `\tthingsSkippedCase\s+= intTestSkippedCase\n`, out)
	})

	t.Run("a create or alter case runs the generated method named after it", func(t *testing.T) {
		require.Contains(t, out, "\tc.Suite.Add(newIntTestCreateCase(case_things_create_complete, thingsCreate, thingsHelper, c.createComplete))\n")
		require.Contains(t, out, "\tc.Suite.Add(newIntTestAlterCase(case_things_alter_set_unset_all, thingsHelper, thingsAlter, c.alterSetUnsetAll))\n")
		require.Contains(t, out, "func (c *thingsIntTestsContext) createComplete(t *testing.T, id sdk.AccountObjectIdentifier) thingsCreateSteps {\n")
		require.Contains(t, out, "func (c *thingsIntTestsContext) alterSetUnsetAll(t *testing.T, id sdk.AccountObjectIdentifier) thingsAlterSteps {\n")
	})

	t.Run("the create operation is the SDK CREATE, and the helper creates and drops with the helper client", func(t *testing.T) {
		require.Contains(t, out, "\treturn thingsCreateOperation{\n\t\tCreate: testClient(t).Things.Create,\n\t}\n")
		require.Contains(t, out, "\t\tCreate:         testClientHelper().Thing.CreateWithRequest,\n\t\tDropSafelyFunc: testClientHelper().Thing.DropFunc,\n")
		require.Regexp(t, `\tthingsCreateOperation\s+= intTestCreate\[\*sdk.CreateThingRequest\]\n`, out)
		require.Regexp(t, `\tthingsHelperOperation\s+= intTestHelper\[sdk.AccountObjectIdentifier, \*sdk.CreateThingRequest, \*sdk.Thing\]\n`, out)
	})

	t.Run("a fixed case takes its operations and the framework value of its call", func(t *testing.T) {
		require.Contains(t, out, "\tc.Suite.Add(newIntTestRenameCase(case_things_alter_rename, thingsHelper, thingsAlter, thingsShow))\n")
		require.Contains(t, out, "\tc.Suite.Add(newIntTestDropCase(case_things_drop_safely_existing, thingsHelper, thingsDrop, thingsShow, intTestDropSafely))\n")
		require.Contains(t, out, "\tc.Suite.Add(newIntTestShowCase(case_things_show_basic, thingsHelper, thingsShow, intTestShowAll))\n")
		require.Contains(t, out, "\tc.Suite.Add(newIntTestMissingCase(case_things_show_by_id_missing, thingsShow, intTestShowByID))\n")
	})
}

func Test_IntegrationTestsTemplate_createArguments(t *testing.T) {
	out := render(t, modelFromSsot(thing(newThingAttributes()), nil))

	t.Run("every create request passes the required fields to the SDK constructor", func(t *testing.T) {
		require.Contains(t, out, "\treq := sdk.NewCreateThingRequest(id, 1).\n\t\tWithComment(random.Comment()).\n")
		require.Contains(t, out, "\tcreateRequest := sdk.NewCreateThingRequest(id, 1)\n")
	})

	t.Run("the create operation builds the basic request with them", func(t *testing.T) {
		require.Contains(t, out, "\t\tNewRequest: func(id sdk.AccountObjectIdentifier) *sdk.CreateThingRequest {\n\t\t\treturn sdk.NewCreateThingRequest(id, 1)\n\t\t},\n")
	})
}

func Test_IntegrationTestsTemplate_alter(t *testing.T) {
	out := render(t, modelFromSsot(thing(newThingAttributes()), nil))

	t.Run("SET asserts the request it sends", func(t *testing.T) {
		require.Contains(t, out, "\t\tSet: thingsSetStep{\n\t\t\tRequest: setRequest,\n\t\t\tAssert: objectassert.Thing(t, id).\n\t\t\t\tHasLevel(*setRequest.Level).\n")
	})

	t.Run("UNSET asserts the expected values, so its request is not read", func(t *testing.T) {
		require.Contains(t, out, "\tunsetRequest := sdk.NewThingUnsetRequest().\n\t\tWithComment(true).\n")
		require.Contains(t, out, "\t\tUnset: thingsUnsetStep{\n\t\t\tRequest: unsetRequest,\n\t\t\tAssert: objectassert.Thing(t, id).\n\t\t\t\tHasNoComment().\n")
		require.NotContains(t, out, "unsetRequest.")
	})

	t.Run("a required CREATE field that SET sends has to change", func(t *testing.T) {
		require.Contains(t, out, "\t\t\tChanged: []string{\n\t\t\t\t\"Level\",\n\t\t\t},\n")
	})
}

func Test_IntegrationTestsTemplate_invalidUnset(t *testing.T) {
	out := render(t, modelFromSsot(thing(withUnsetFallback(newThingAttributes())), nil))

	t.Run("the alter case does not UNSET a field with an unset fallback", func(t *testing.T) {
		require.Contains(t, out, "\tunsetRequest := sdk.NewThingUnsetRequest().\n\t\tWithComment(true).\n\t\tWithMode(true).\n")
	})

	t.Run("its case asserts the Default after CREATE, and requires ext after UNSET of the field", func(t *testing.T) {
		require.Contains(t, out, "func (c *thingsIntTestsContext) alterInvalidUnsetCount(t *testing.T, id sdk.AccountObjectIdentifier) thingsInvalidUnsetSteps {\n"+
			"\tt.Helper()\n\n\tcreateRequest := sdk.NewCreateThingRequest(id, 1)\n\n\tunsetRequest := sdk.NewThingUnsetRequest().\n\t\tWithCount(true)\n\n"+
			"\treturn thingsInvalidUnsetSteps{\n"+
			"\t\tCreate: thingsCreateStep{\n\t\t\tRequest: createRequest,\n\t\t\tAssert: objectassert.Thing(t, id).\n\t\t\t\tHasCount(5),\n\t\t},\n"+
			"\t\tUnset: thingsUnsetStep{\n\t\t\tRequest: unsetRequest,\n\t\t\tAssert:  objectassert.Thing(t, id),\n\t\t\t// Left to ext: Count.\n\t\t\tRequireExt: true,\n\t\t},\n\t}\n}\n")
	})

	t.Run("it runs after the alter case, and its steps have no SET", func(t *testing.T) {
		require.Contains(t, out, "c.alterSetUnsetAll))\n\tc.Suite.Add(newIntTestInvalidUnsetCase(case_things_alter_invalid_unset_count, thingsHelper, thingsAlter, c.alterInvalidUnsetCount))\n")
		require.Contains(t, out, "\tthingsInvalidUnsetCase = intTestInvalidUnsetCase[\n\t\tsdk.AccountObjectIdentifier,\n\t\tthingsHelperOperation,\n\t\tthingsAlterOperation,\n"+
			"\t\t*sdk.CreateThingRequest,\n\t\tsdk.ThingSetRequest,\n\t\tsdk.ThingUnsetRequest,\n\t\t*objectassert.ThingAssert,\n\t]\n")
		require.Regexp(t, `\tthingsInvalidUnsetSteps\s+= intTestInvalidUnsetSteps\[\*sdk.CreateThingRequest, sdk.ThingUnsetRequest, \*objectassert.ThingAssert\]\n`, out)
	})
}
