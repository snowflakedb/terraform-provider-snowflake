package gen

import (
	"strings"
	"testing"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/ssot"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/ssot/defs"
	"github.com/stretchr/testify/require"
)

// TODO [next PRs]: Production definitions should not be used in tests; replace them with fake objects or remove the test.
func Test_ComputePoolCreateMappings_renderCreateFuncs(t *testing.T) {
	model := ModelFromInputObject(ResourceObject{Object: defs.ComputePool}, nil, nil)
	require.True(t, model.Hooks.ParseIdFromConfig.Generate)
	require.True(t, model.Hooks.NewCreateRequest.Generate)
	require.True(t, model.Hooks.ApplyCreateOptionals.Generate)
	require.Equal(t, []string{"name"}, model.IdConfigFields())
	require.Equal(t, "for_application", model.Attributes[0].Name)
	require.Equal(t, "accountObjectIdentifierAttributeCreateBuilder", model.Attributes[0].CreateOptionalCall.Helper)

	require.Equal(t, "id, err := computePoolParseIdFromConfig(d)\n", renderTemplate(t, "parseIdFromConfig", model))
	require.Equal(t, `func computePoolParseIdFromConfig(d *tfschema.ResourceData) (sdk.AccountObjectIdentifier, error) {
	return sdk.NewAccountObjectIdentifier(d.Get("name").(string)), nil
}
`, renderTemplate(t, "generatedParseIdFromConfig", model))

	require.Equal(t, "req, err := computePoolNewCreateRequest(d, id)\n", renderTemplate(t, "newCreateRequest", model))
	require.Equal(t, `if err := computePoolApplyCreateOptionals(d, req); err != nil {
		return diag.FromErr(err)
	}
`, renderTemplate(t, "applyCreateOptionals", model))

	require.Equal(t, `func computePoolNewCreateRequest(d *tfschema.ResourceData, id sdk.AccountObjectIdentifier) (*sdk.CreateComputePoolRequest, error) {
	minNodes := d.Get("min_nodes").(int)
	maxNodes := d.Get("max_nodes").(int)
	instanceFamily, err := sdk.ToComputePoolInstanceFamily(d.Get("instance_family").(string))
	if err != nil {
		return nil, err
	}
	return sdk.NewCreateComputePoolRequest(id, minNodes, maxNodes, instanceFamily), nil
}
`, renderTemplate(t, "generatedCreateRequest", model.CreateRequestFunc()))

	require.Equal(t, `func computePoolApplyCreateOptionals(d *tfschema.ResourceData, request *sdk.CreateComputePoolRequest) error {
	return errors.Join(
		accountObjectIdentifierAttributeCreateBuilder(d, "for_application", request.WithForApplication),
		listValueCreate(d, "backup_instance_families", &request.BackupInstanceFamilies, enumFromAny(sdk.ToComputePoolInstanceFamily)),
		booleanStringAttributeCreateBuilder(d, "auto_resume", request.WithAutoResume),
		booleanStringAttributeCreateBuilder(d, "initially_suspended", request.WithInitiallySuspended),
		intAttributeWithSpecialDefaultCreateBuilder(d, "auto_suspend_secs", request.WithAutoSuspendSecs),
		stringAttributeCreateBuilder(d, "comment", request.WithComment),
	)
}
`, renderTemplate(t, "generatedApplyCreateOptionals", model))
}

func Test_constructorArg(t *testing.T) {
	object := createScope{stem: "ComputePool"}
	block := createScope{stem: "WidgetPolicy", inBlock: true}
	family := ssot.NewEnum("ComputePoolInstanceFamily", "ComputePoolInstanceFamilies", "CPU_X64_XS")
	arg := func(scope createScope, attr ssot.Attribute) (*CreateConstructorArg, bool) {
		return constructorArg(scope, attr, applyResourceAttributeRules("", []ssot.Attribute{attr})[0])
	}

	got, ok := arg(object, ssot.Attribute{Name: "min_nodes", Type: ssot.AttrInt, Required: true})
	require.True(t, ok)
	require.Equal(t, &CreateConstructorArg{Var: "minNodes", Get: `d.Get("min_nodes").(int)`}, got)

	got, ok = arg(object, ssot.Attribute{Name: "postgres_instance", Type: ssot.AttrIdentifier, IdentifierType: "AccountObjectIdentifier", Required: true})
	require.True(t, ok)
	require.Equal(t, &CreateConstructorArg{Var: "postgresInstance", Get: `d.Get("postgres_instance").(string)`}, got)

	got, ok = arg(block, ssot.Attribute{Name: "schema_object", Type: ssot.AttrIdentifier, IdentifierType: "SchemaObjectIdentifier", Required: true})
	require.True(t, ok)
	require.Equal(t, &CreateConstructorArg{Var: "schemaObject", Get: `d.Get(prefix+"schema_object").(string)`, Parser: "sdk.ParseSchemaObjectIdentifier"}, got)

	got, ok = arg(object, ssot.Attribute{Name: "primary", Type: ssot.AttrIdentifier, IdentifierType: "ExternalObjectIdentifier", Required: true})
	require.True(t, ok)
	require.Equal(t, &CreateConstructorArg{Var: "primary", Get: `d.Get("primary").(string)`, Parser: "sdk.ParseExternalObjectIdentifier"}, got)

	got, ok = arg(object, ssot.Attribute{Name: "target_account", Type: ssot.AttrIdentifier, IdentifierType: "AccountIdentifier", Required: true})
	require.True(t, ok)
	require.Equal(t, &CreateConstructorArg{Var: "targetAccount", Get: `d.Get("target_account").(string)`, Parser: "sdk.ParseAccountIdentifier"}, got)

	got, ok = arg(block, ssot.Attribute{Name: "instance_family", Type: ssot.AttrEnum, Required: true, Enum: family})
	require.True(t, ok)
	require.Equal(t, &CreateConstructorArg{Var: "instanceFamily", Get: `d.Get(prefix+"instance_family").(string)`, EnumName: "ComputePoolInstanceFamily"}, got)

	source := ssot.Attribute{Name: "source", Type: ssot.AttrObject, SdkString: true, Required: true, Children: []ssot.Attribute{{Name: "stage", Type: ssot.AttrString}}, CreateMapping: ssot.AttributeMappedValueCreate("toWidgetSource")}
	got, ok = arg(object, source)
	require.True(t, ok)
	require.Equal(t, &CreateConstructorArg{Var: "source", Get: `d.Get("source").([]any)`, Parser: "toWidgetSource"}, got)

	source.CreateMapping = nil
	require.PanicsWithValue(t, `object "ComputePool": required SdkString attribute "source" needs an AttributeMappedValueCreate mapper`, func() {
		arg(object, source)
	})

	_, ok = arg(object, ssot.Attribute{Name: "comment", Type: ssot.AttrString})
	require.False(t, ok)
	_, ok = arg(object, ssot.Attribute{Name: "comment", Type: ssot.AttrString, Required: true, CreateMapping: ssot.StringAttributeCreateBuilder})
	require.False(t, ok)

	items := ssot.Attribute{Name: "items", Type: ssot.AttrList, Required: true, Elem: &ssot.Attribute{Type: ssot.AttrString}}
	_, ok = arg(block, items)
	require.False(t, ok)
	require.PanicsWithValue(t, `object "ComputePool": required attribute "items" has no CreateMapping`, func() {
		arg(object, items)
	})
}

// TODO [next PRs]: Production definitions should not be used in tests; replace them with fake objects or remove the test.
func Test_AuthenticationPolicySecurityIntegrationsCreateMapping(t *testing.T) {
	model := ModelFromInputObject(ResourceObject{Object: defs.AuthenticationPolicy}, nil, nil)
	var got *CreateOptionalCall
	for _, attr := range model.Attributes {
		if attr.Name == "security_integrations" {
			got = attr.CreateOptionalCall
		}
	}
	require.Equal(t, &CreateOptionalCall{
		Helper: "attributeMappedValueCreateBuilder",
		Key:    `"security_integrations"`,
		Target: "request.WithSecurityIntegrations, ToSecurityIntegrationsRequest",
	}, got)
}

// TODO [next PRs]: Production definitions should not be used in tests; replace them with fake objects or remove the test.
func Test_ExternalVolumeCreateMappings_renderCreateFuncs(t *testing.T) {
	model := ModelFromInputObject(ResourceObject{Object: defs.ExternalVolumeObject}, nil, nil)
	require.True(t, model.Hooks.ParseIdFromConfig.Generate)
	require.False(t, model.Hooks.NewCreateRequest.Generate)
	require.True(t, model.Hooks.ApplyCreateOptionals.Generate)
	require.Equal(t, []string{"name", "allow_writes", "comment"}, defs.ExternalVolumeObject.ShowOutputKeys())
	require.Equal(t, `func externalVolumeParseIdFromConfig(d *tfschema.ResourceData) (sdk.AccountObjectIdentifier, error) {
	return sdk.NewAccountObjectIdentifier(d.Get("name").(string)), nil
}
`, renderTemplate(t, "generatedParseIdFromConfig", model))
	require.Equal(t, "req, err := externalVolumeNewCreateRequestExt(d, id)\n", renderTemplate(t, "newCreateRequest", model))
	require.Equal(t, `func externalVolumeApplyCreateOptionals(d *tfschema.ResourceData, request *sdk.CreateExternalVolumeRequest) error {
	return errors.Join(
		stringAttributeCreateBuilder(d, "comment", request.WithComment),
		booleanStringAttributeCreateBuilder(d, "allow_writes", request.WithAllowWrites),
	)
}
`, renderTemplate(t, "generatedApplyCreateOptionals", model))
}

// TODO [next PRs]: Production definitions should not be used in tests; replace them with fake objects or remove the test.
func Test_SchemaCreateMappings_stayExt(t *testing.T) {
	model := ModelFromInputObject(ResourceObject{Object: defs.Schema}, nil, nil)
	require.True(t, model.Hooks.ParseIdFromConfig.Generate)
	require.False(t, model.Hooks.NewCreateRequest.Generate)
	require.False(t, model.Hooks.ApplyCreateOptionals.Generate)
	require.Equal(t, "id, err := schemaParseIdFromConfig(d)\n", renderTemplate(t, "parseIdFromConfig", model))
	require.Equal(t, `func schemaParseIdFromConfig(d *tfschema.ResourceData) (sdk.DatabaseObjectIdentifier, error) {
	return sdk.NewDatabaseObjectIdentifier(d.Get("database").(string), d.Get("name").(string)), nil
}
`, renderTemplate(t, "generatedParseIdFromConfig", model))
	require.Equal(t, "req, err := schemaNewCreateRequestExt(d, id)\n", renderTemplate(t, "newCreateRequest", model))
	require.Equal(t, `if err := schemaApplyCreateOptionalsExt(d, req); err != nil {
		return diag.FromErr(err)
	}
`, renderTemplate(t, "applyCreateOptionals", model))
	for _, attr := range model.Attributes {
		require.Nil(t, attr.CreateConstructorArg)
		require.Nil(t, attr.CreateOptionalCall)
		// Only the comment is updated by the generated ApplySetUnset. with_managed_access is sent by BeforeAlter.
		if attr.Name == "comment" {
			require.NotNil(t, attr.UpdateCall)
		} else {
			require.Nil(t, attr.UpdateCall)
		}
	}
}

func Test_ParseIdFromConfig_databaseAndSchemaIdentifiers(t *testing.T) {
	database := parseIdModel("Schema", "DatabaseObjectIdentifier")
	require.Equal(t, []string{"database", "name"}, database.IdConfigFields())
	require.Equal(t, `func schemaParseIdFromConfig(d *tfschema.ResourceData) (sdk.DatabaseObjectIdentifier, error) {
	return sdk.NewDatabaseObjectIdentifier(d.Get("database").(string), d.Get("name").(string)), nil
}
`, renderTemplate(t, "generatedParseIdFromConfig", database))

	nested := parseIdModel("Service", "SchemaObjectIdentifier")
	require.Equal(t, []string{"database", "schema", "name"}, nested.IdConfigFields())
	require.Equal(t, `func serviceParseIdFromConfig(d *tfschema.ResourceData) (sdk.SchemaObjectIdentifier, error) {
	return sdk.NewSchemaObjectIdentifier(d.Get("database").(string), d.Get("schema").(string), d.Get("name").(string)), nil
}
`, renderTemplate(t, "generatedParseIdFromConfig", nested))
}

func Test_attachCreateMappings_unsupportedBlocksStayHandwritten(t *testing.T) {
	src := []ssot.Attribute{{
		Name:     "storage_location",
		Type:     ssot.AttrList,
		Required: true,
		Elem: ssot.ObjectElem([]ssot.Attribute{{
			Name: "url",
			Type: ssot.AttrString,
		}}),
	}, {
		Name: "policy",
		Type: ssot.AttrList,
		Elem: ssot.ObjectElem([]ssot.Attribute{{
			Name: "comment",
			Type: ssot.AttrString,
		}, {
			Name:     "scopes",
			Type:     ssot.AttrList,
			Required: true,
			Elem:     &ssot.Attribute{Type: ssot.AttrString},
		}}),
	}}
	dst := applyResourceAttributeRules("SchemaObjectIdentifier", src)
	require.NotPanics(t, func() {
		attachCreateMappings("Widget", pairAttributes(src, dst))
	})
	for _, attr := range dst {
		require.Nil(t, attr.CreateConstructorArg, attr.Name)
		require.Nil(t, attr.CreateOptionalCall, attr.Name)
		require.Nil(t, attr.CreateBlock, attr.Name)
		for _, child := range attr.Children {
			require.Nil(t, child.CreateConstructorArg, child.Name)
			require.Nil(t, child.CreateOptionalCall, child.Name)
			require.Nil(t, child.CreateBlock, child.Name)
		}
	}
}

func Test_attachCreateMappings_collectionsUseElementMappers(t *testing.T) {
	mode := ssot.NewEnum("WidgetMode", "WidgetModes", "ON")
	model := createOptionalsModel("Widget", []ssot.Attribute{{
		Name: "modes",
		Type: ssot.AttrSet,
		Elem: &ssot.Attribute{Type: ssot.AttrEnum, Enum: mode},
	}, {
		Name: "labels",
		Type: ssot.AttrList,
		Elem: &ssot.Attribute{Type: ssot.AttrString},
	}, {
		Name: "emails",
		Type: ssot.AttrSet,
		Elem: &ssot.Attribute{Type: ssot.AttrString},
	}, {
		Name: "client_policy",
		Type: ssot.AttrSet,
		Elem: ssot.ObjectElem([]ssot.Attribute{{
			Name:     "minimum_version",
			Type:     ssot.AttrString,
			Required: true,
		}}),
	}, {
		Name: "policy",
		Type: ssot.AttrObject,
		Children: []ssot.Attribute{{
			Name: "issuers",
			Type: ssot.AttrSet,
			Elem: &ssot.Attribute{Type: ssot.AttrString},
		}},
	}})

	require.Equal(t, `func widgetApplyCreateOptionals(d *tfschema.ResourceData, request *sdk.CreateWidgetRequest) error {
	return errors.Join(
		setMappedValueCreateBuilder(d, "modes", request.WithModes, enumFromAny(sdk.ToWidgetMode)),
		listValueCreate(d, "labels", &request.Labels, toWidgetLabels),
		stringSetCreateBuilder(d, "emails", request.WithEmails),
		setMappedValueCreateBuilder(d, "client_policy", request.WithClientPolicy, toWidgetClientPolicy),
		singleBlockAttributeCreate(d, "policy", request.WithPolicy, parseWidgetPolicy),
	)
}
`, renderTemplate(t, "generatedApplyCreateOptionals", model))
	blocks := model.CreateBlockFuncs()
	require.Len(t, blocks, 1)
	require.Equal(t, []CreateOptionalCall{{
		Helper: "stringSetCreateBuilder",
		Key:    `prefix+"issuers"`,
		Target: "request.WithIssuers",
	}}, blocks[0].Calls)
}

func Test_attachCreateMappings_nestedListBlocks(t *testing.T) {
	mode := ssot.NewEnum("WidgetMode", "WidgetModes", "ON")
	level := ssot.NewEnum("WidgetLevel", "WidgetLevels", "LOW")
	model := createOptionalsModel("Widget", []ssot.Attribute{{
		Name: "policy",
		Type: ssot.AttrObject,
		Children: []ssot.Attribute{{
			Name:     "mode",
			Type:     ssot.AttrEnum,
			Required: true,
			Enum:     mode,
		}, {
			Name:     "label",
			Type:     ssot.AttrString,
			Required: true,
		}, {
			Name: "comment",
			Type: ssot.AttrString,
		}, {
			Name: "level",
			Type: ssot.AttrEnum,
			Enum: level,
		}, {
			Name: "kinds",
			Type: ssot.AttrList,
			Elem: &ssot.Attribute{Type: ssot.AttrEnum, Enum: mode},
		}, {
			Name:           "integration",
			Type:           ssot.AttrIdentifier,
			IdentifierType: "AccountObjectIdentifier",
		}, {
			Name: "limit",
			Type: ssot.AttrObject,
			Children: []ssot.Attribute{{
				Name: "count",
				Type: ssot.AttrInt,
			}, {
				Name: "enabled",
				Type: ssot.AttrBool,
			}},
		}},
	}, {
		Name: "storage_location",
		Type: ssot.AttrList,
		Elem: ssot.ObjectElem([]ssot.Attribute{{
			Name:     "name",
			Type:     ssot.AttrString,
			Required: true,
		}, {
			Name: "url",
			Type: ssot.AttrString,
		}}),
	}, {
		Name: "rule",
		Type: ssot.AttrList,
		Elem: ssot.ObjectElem([]ssot.Attribute{{
			Name:     "priority",
			Type:     ssot.AttrInt,
			Required: true,
		}}),
	}})

	require.Equal(t, `func widgetApplyCreateOptionals(d *tfschema.ResourceData, request *sdk.CreateWidgetRequest) error {
	return errors.Join(
		singleBlockAttributeCreate(d, "policy", request.WithPolicy, parseWidgetPolicy),
		listBlockAttributeCreate(d, "storage_location", &request.StorageLocation, parseWidgetStorageLocation),
		listBlockAttributeCreate(d, "rule", &request.Rule, parseWidgetRule),
	)
}
`, renderTemplate(t, "generatedApplyCreateOptionals", model))

	blocks := model.CreateBlockFuncs()
	require.Len(t, blocks, 4)
	require.Equal(t, `func parseWidgetPolicy(d *tfschema.ResourceData, prefix string) (sdk.WidgetPolicyRequest, error) {
	mode, err := sdk.ToWidgetMode(d.Get(prefix+"mode").(string))
	if err != nil {
		return sdk.WidgetPolicyRequest{}, err
	}
	label := d.Get(prefix+"label").(string)
	request := sdk.NewWidgetPolicyRequest(mode, label)
	errs := errors.Join(
		stringAttributeCreateBuilder(d, prefix+"comment", request.WithComment),
		attributeMappedValueCreateBuilder(d, prefix+"level", request.WithLevel, sdk.ToWidgetLevel),
		listValueCreate(d, prefix+"kinds", &request.Kinds, enumFromAny(sdk.ToWidgetMode)),
		accountObjectIdentifierAttributeCreateBuilder(d, prefix+"integration", request.WithIntegration),
		singleBlockAttributeCreate(d, prefix+"limit", request.WithLimit, parseWidgetPolicyLimit),
	)
	return *request, errs
}
`, renderTemplate(t, "generatedCreateRequest", blocks[0]))
	require.Equal(t, `func parseWidgetPolicyLimit(d *tfschema.ResourceData, prefix string) (sdk.WidgetPolicyLimitRequest, error) {
	request := sdk.NewWidgetPolicyLimitRequest()
	errs := errors.Join(
		intAttributeCreateBuilder(d, prefix+"count", request.WithCount),
		booleanStringAttributeCreateBuilder(d, prefix+"enabled", request.WithEnabled),
	)
	return *request, errs
}
`, renderTemplate(t, "generatedCreateRequest", blocks[1]))
	require.Equal(t, `func parseWidgetStorageLocation(d *tfschema.ResourceData, prefix string) (sdk.WidgetStorageLocationRequest, error) {
	name := d.Get(prefix+"name").(string)
	request := sdk.NewWidgetStorageLocationRequest(name)
	errs := errors.Join(
		stringAttributeCreateBuilder(d, prefix+"url", request.WithUrl),
	)
	return *request, errs
}
`, renderTemplate(t, "generatedCreateRequest", blocks[2]))
	require.Equal(t, `func parseWidgetRule(d *tfschema.ResourceData, prefix string) (sdk.WidgetRuleRequest, error) {
	priority := d.Get(prefix+"priority").(int)
	request := sdk.NewWidgetRuleRequest(priority)
	return *request, nil
}
`, renderTemplate(t, "generatedCreateRequest", blocks[3]))
}

func Test_attachCreateMappings_explicitBlockMapping(t *testing.T) {
	src := []ssot.Attribute{{
		Name:          "policy",
		Type:          ssot.AttrSet,
		CreateMapping: ssot.ListValueCreate("toWidgetPolicy"),
		Elem: ssot.ObjectElem([]ssot.Attribute{{
			Name: "comment",
			Type: ssot.AttrString,
		}}),
	}}
	dst := applyResourceAttributeRules("", src)
	attachCreateMappings("Widget", pairAttributes(src, dst))
	require.Nil(t, dst[0].CreateBlock)
	require.Nil(t, dst[0].Children[0].CreateOptionalCall)
	require.Equal(t, &CreateOptionalCall{
		Helper: "listValueCreate",
		Key:    `"policy"`,
		Target: "&request.Policy, toWidgetPolicy",
	}, dst[0].CreateOptionalCall)
}

func Test_attachCreateMappings_fourLevelBlocks(t *testing.T) {
	model := createOptionalsModel("Widget", []ssot.Attribute{fourLevelBlock(nil)})

	require.Equal(t, `func widgetApplyCreateOptionals(d *tfschema.ResourceData, request *sdk.CreateWidgetRequest) error {
	return errors.Join(
		singleBlockAttributeCreate(d, "a", request.WithA, parseWidgetA),
	)
}
`, renderTemplate(t, "generatedApplyCreateOptionals", model))

	blocks := model.CreateBlockFuncs()
	require.Len(t, blocks, 4)
	require.Equal(t, `func parseWidgetA(d *tfschema.ResourceData, prefix string) (sdk.WidgetARequest, error) {
	request := sdk.NewWidgetARequest()
	errs := errors.Join(
		listBlockAttributeCreate(d, prefix+"b", &request.B, parseWidgetAB),
	)
	return *request, errs
}
`, renderTemplate(t, "generatedCreateRequest", blocks[0]))
	require.Equal(t, `func parseWidgetAB(d *tfschema.ResourceData, prefix string) (sdk.WidgetABRequest, error) {
	request := sdk.NewWidgetABRequest()
	errs := errors.Join(
		singleBlockAttributeCreate(d, prefix+"c", request.WithC, parseWidgetABC),
	)
	return *request, errs
}
`, renderTemplate(t, "generatedCreateRequest", blocks[1]))
	require.Equal(t, `func parseWidgetABC(d *tfschema.ResourceData, prefix string) (sdk.WidgetABCRequest, error) {
	request := sdk.NewWidgetABCRequest()
	errs := errors.Join(
		listBlockAttributeCreate(d, prefix+"d", &request.D, parseWidgetABCD),
	)
	return *request, errs
}
`, renderTemplate(t, "generatedCreateRequest", blocks[2]))
	require.Equal(t, `func parseWidgetABCD(d *tfschema.ResourceData, prefix string) (sdk.WidgetABCDRequest, error) {
	leaf := d.Get(prefix+"leaf").(string)
	request := sdk.NewWidgetABCDRequest(leaf)
	errs := errors.Join(
		stringAttributeCreateBuilder(d, prefix+"note", request.WithNote),
	)
	return *request, errs
}
`, renderTemplate(t, "generatedCreateRequest", blocks[3]))
}

func Test_attachCreateMappings_fourLevelBlocksWithDeepSet(t *testing.T) {
	model := createOptionalsModel("Widget", []ssot.Attribute{fourLevelBlock(func(d *ssot.Attribute) { d.Type = ssot.AttrSet })})

	blocks := model.CreateBlockFuncs()
	require.Len(t, blocks, 3)
	require.Equal(t, `func parseWidgetABC(d *tfschema.ResourceData, prefix string) (sdk.WidgetABCRequest, error) {
	request := sdk.NewWidgetABCRequest()
	errs := errors.Join(
		setMappedValueCreateBuilder(d, prefix+"d", request.WithD, toWidgetABCD),
	)
	return *request, errs
}
`, renderTemplate(t, "generatedCreateRequest", blocks[2]))
}

func Test_attachCreateMappings_fourLevelBlocksWithUnmappedLeafStayHandwritten(t *testing.T) {
	model := createOptionalsModel("Widget", []ssot.Attribute{fourLevelBlock(func(d *ssot.Attribute) {
		d.Elem.Children[1].Type = ssot.AttrList
		d.Elem.Children[1].Required = true
		d.Elem.Children[1].Elem = &ssot.Attribute{Type: ssot.AttrString}
	})})

	require.Empty(t, model.CreateBlockFuncs())
	require.Empty(t, model.CreateRequestBuild().Calls)
	for attr := model.Attributes[0]; ; attr = attr.Children[0] {
		require.Nil(t, attr.CreateOptionalCall, attr.Name)
		require.Nil(t, attr.CreateBlock, attr.Name)
		if len(attr.Children) == 0 || len(attr.Children[0].Children) == 0 {
			break
		}
	}
}

// fourLevelBlock is a -> b -> c -> d, alternating single and multi-item lists. adjustDeepest changes d.
func fourLevelBlock(adjustDeepest func(d *ssot.Attribute)) ssot.Attribute {
	block := ssot.Attribute{
		Name: "a",
		Type: ssot.AttrObject,
		Children: []ssot.Attribute{{
			Name: "b",
			Type: ssot.AttrList,
			Elem: ssot.ObjectElem([]ssot.Attribute{{
				Name: "c",
				Type: ssot.AttrObject,
				Children: []ssot.Attribute{{
					Name: "d",
					Type: ssot.AttrList,
					Elem: ssot.ObjectElem([]ssot.Attribute{{
						Name:     "leaf",
						Type:     ssot.AttrString,
						Required: true,
					}, {
						Name: "note",
						Type: ssot.AttrString,
					}}),
				}},
			}}),
		}},
	}
	if adjustDeepest != nil {
		adjustDeepest(&block.Children[0].Elem.Children[0].Children[0])
	}
	return block
}

func Test_attachCreateMappings_skipCreateStaysHandwritten(t *testing.T) {
	src := []ssot.Attribute{{
		Name:       "schedule",
		Type:       ssot.AttrObject,
		SkipCreate: true,
		Children: []ssot.Attribute{{
			Name:     "expression",
			Type:     ssot.AttrString,
			Required: true,
		}},
	}, {
		Name: "comment",
		Type: ssot.AttrString,
	}}
	model := createOptionalsModel("Widget", src)

	require.Empty(t, model.CreateBlockFuncs())
	require.Nil(t, model.Attributes[0].CreateOptionalCall)
	require.Nil(t, model.Attributes[0].CreateBlock)
	require.Nil(t, model.Attributes[0].Children[0].CreateConstructorArg)
	require.Equal(t, "stringAttributeCreateBuilder", model.Attributes[1].CreateOptionalCall.Helper)
}

// TODO [next PRs]: Production definitions should not be used in tests; replace them with fake objects or remove the test.
func Test_AlertCreateMappings_skipsNestedParsers(t *testing.T) {
	model := ModelFromInputObject(ResourceObject{Object: defs.Alert}, nil, nil)

	require.Empty(t, model.CreateBlockFuncs())
	require.Equal(t, `func alertApplyCreateOptionals(d *tfschema.ResourceData, request *sdk.CreateAlertRequest) error {
	return errors.Join(
		stringAttributeCreateBuilder(d, "comment", request.WithComment),
		accountObjectIdentifierAttributeCreateBuilder(d, "warehouse", request.WithWarehouse),
	)
}
`, renderTemplate(t, "generatedApplyCreateOptionals", model))
}

func Test_ApplyCreateOptionals_rendersBlockParseFuncs(t *testing.T) {
	model := createOptionalsModel("Widget", []ssot.Attribute{{
		Name: "policy",
		Type: ssot.AttrObject,
		Children: []ssot.Attribute{{
			Name: "comment",
			Type: ssot.AttrString,
		}},
	}})
	var b strings.Builder
	require.NoError(t, LifecycleTemplate.Execute(&b, model))
	rendered := b.String()
	require.Contains(t, rendered, "func widgetApplyCreateOptionals(")
	require.Contains(t, rendered, "func parseWidgetPolicy(")
	require.Less(t, strings.Index(rendered, "func widgetApplyCreateOptionals("), strings.Index(rendered, "func parseWidgetPolicy("))
}

func Test_attachCreateMappings_skipCreateLeavesScalarOut(t *testing.T) {
	model := createOptionalsModel("Widget", []ssot.Attribute{{
		Name:       "enabled",
		Type:       ssot.AttrBool,
		NativeBool: true,
		SkipCreate: true,
	}, {
		Name: "comment",
		Type: ssot.AttrString,
	}})

	require.Nil(t, model.Attributes[0].CreateOptionalCall)
	require.Nil(t, model.Attributes[0].CreateConstructorArg)
	require.Equal(t, "stringAttributeCreateBuilder", model.Attributes[1].CreateOptionalCall.Helper)
}

func Test_attachCreateMappings_nestedSchemaObjectIdentifierConstructor(t *testing.T) {
	model := createOptionalsModel("Widget", []ssot.Attribute{{
		Name: "policy",
		Type: ssot.AttrObject,
		Children: []ssot.Attribute{{
			Name:           "policy_name",
			Type:           ssot.AttrIdentifier,
			IdentifierType: "SchemaObjectIdentifier",
			Required:       true,
		}, {
			Name:          "entity_key",
			Type:          ssot.AttrSet,
			Elem:          &ssot.Attribute{Type: ssot.AttrString},
			CreateMapping: ssot.SetMappedValueCreate("toTableColumn"),
		}},
	}})

	require.Equal(t, `func widgetApplyCreateOptionals(d *tfschema.ResourceData, request *sdk.CreateWidgetRequest) error {
	return errors.Join(
		singleBlockAttributeCreate(d, "policy", request.WithPolicy, parseWidgetPolicy),
	)
}
`, renderTemplate(t, "generatedApplyCreateOptionals", model))
	blocks := model.CreateBlockFuncs()
	require.Len(t, blocks, 1)
	require.Equal(t, `func parseWidgetPolicy(d *tfschema.ResourceData, prefix string) (sdk.WidgetPolicyRequest, error) {
	policyName, err := sdk.ParseSchemaObjectIdentifier(d.Get(prefix+"policy_name").(string))
	if err != nil {
		return sdk.WidgetPolicyRequest{}, err
	}
	request := sdk.NewWidgetPolicyRequest(policyName)
	errs := errors.Join(
		setMappedValueCreateBuilder(d, prefix+"entity_key", request.WithEntityKey, toTableColumn),
	)
	return *request, errs
}
`, renderTemplate(t, "generatedCreateRequest", blocks[0]))
}

func Test_attachCreateMappings_nativeBool(t *testing.T) {
	model := createOptionalsModel("Table", []ssot.Attribute{{
		Name:       "change_tracking",
		Type:       ssot.AttrBool,
		NativeBool: true,
	}})
	require.Equal(t, "boolAttributeCreateBuilder", model.Attributes[0].CreateOptionalCall.Helper)
	require.Equal(t, "request.WithChangeTracking", model.Attributes[0].CreateOptionalCall.Target)
}

func createOptionalsModel(name string, attrs []ssot.Attribute) ResourceModel {
	return ModelFromInputObject(ResourceObject{Object: ssot.Object{
		Name:   name,
		IdType: "AccountObjectIdentifier",
		ResourceHooks: []ssot.ResourceHookOption{
			ssot.WithApplyCreateOptionals(ssot.Generated()),
		},
		Attributes: attrs,
	}}, nil, nil)
}

func parseIdModel(name, idType string) ResourceModel {
	return ModelFromInputObject(ResourceObject{Object: ssot.Object{
		Name:   name,
		IdType: idType,
		ResourceHooks: []ssot.ResourceHookOption{
			ssot.WithParseIdFromConfig(ssot.Generated()),
		},
	}}, nil, nil)
}

func renderTemplate(t *testing.T, name string, model any) string {
	t.Helper()
	var b strings.Builder
	require.NoError(t, LifecycleTemplate.ExecuteTemplate(&b, name, model))
	return b.String()
}
