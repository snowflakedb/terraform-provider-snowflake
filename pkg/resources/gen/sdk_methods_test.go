package gen

import (
	"testing"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/ssot"
	"github.com/stretchr/testify/require"
)

func gadgetBase(sdkOptions ...ssot.SdkOption) ssot.Object {
	return ssot.Object{
		Name:        "Gadget",
		NamePlural:  "Gadgets",
		IdType:      "AccountObjectIdentifier",
		BaseVariant: &ssot.BaseVariant{NotResource: true},
		Generators:  []ssot.GeneratorOption{ssot.WithSdk(sdkOptions...)},
	}
}

func gadgetVariant(base *ssot.Object, hooks ...ssot.ResourceHookOption) ssot.Object {
	return ssot.Object{
		Name:       "GadgetMini",
		NamePlural: "Gadgets",
		IdType:     "AccountObjectIdentifier",
		Variant:    &ssot.ObjectVariant{Of: base},
		Generators: []ssot.GeneratorOption{ssot.WithSdk(ssot.SdkDescribe(ssot.SdkDescribeDetails()))},
		Create:     ssot.CreateSpec{Clauses: []*ssot.Attribute{{Name: "comment", Type: ssot.AttrString}}},
		Alter:      ssot.AlterSpec{Clauses: []ssot.AlterClause{ssot.AlterSet(&ssot.Attribute{Name: "comment", Type: ssot.AttrString})}},
		Attributes: []ssot.Attribute{{Name: "comment", Type: ssot.AttrString}},
		ResourceHooks: append([]ssot.ResourceHookOption{
			ssot.WithCreateInSdk(ssot.Generated()),
			ssot.WithDescribeInSdk(ssot.Generated()),
			ssot.WithAlterSetInSdk(ssot.Generated()),
		}, hooks...),
	}
}

func Test_SdkMethods_variantOfAnObjectThatEmitsPerVariantStatements(t *testing.T) {
	base := gadgetBase(ssot.SdkCreateForVariants(), ssot.SdkAlterForVariants(), ssot.SdkDescribe(ssot.SdkDescribeDetailsForVariants()))
	model := ModelFromInputObject(ResourceObject{Object: gadgetVariant(&base)}, nil, nil)

	require.Equal(t, SdkMethodsModel{Create: "CreateMini", Describe: "DescribeMiniDetails", Alter: "AlterMini", AlterRequestStem: "GadgetMini"}, model.SdkMethods)
	require.Equal(t, "if err := meta.(*provider.Context).Client.Gadgets.CreateMini(ctx, req); err != nil {\n\t\treturn diag.FromErr(err)\n\t}", renderTemplate(t, "createInSdk", model))
	require.Contains(t, renderTemplate(t, "describeInSdk", model), "Client.Gadgets.DescribeMiniDetails(ctx, id)")
	require.Contains(t, renderTemplate(t, "alterSetInSdk", model), "Client.Gadgets.AlterMini(ctx, sdk.NewAlterGadgetMiniRequest(id).WithSet(*setUnset.set))")
}

func Test_SdkMethods_variantRequestObjectNameIsTheAlterRequestStem(t *testing.T) {
	base := gadgetBase(ssot.SdkCreateForVariants(), ssot.SdkAlterForVariants())
	variant := gadgetVariant(&base)
	variant.Variant.RequestObjectName = "MiniGadget"
	model := ModelFromInputObject(ResourceObject{Object: variant}, nil, nil)

	require.Equal(t, "MiniGadget", model.SdkMethods.AlterRequestStem)
	require.Contains(t, renderTemplate(t, "alterSetInSdk", model), "sdk.NewAlterMiniGadgetRequest(id)")
}

func Test_SdkMethods_variantOfAnObjectWithoutPerVariantStatementsCallsTheBaseMethods(t *testing.T) {
	base := gadgetBase(ssot.SdkCreate(), ssot.SdkAlter())
	model := ModelFromInputObject(ResourceObject{Object: gadgetVariant(&base)}, nil, nil)

	require.Equal(t, SdkMethodsModel{Create: "Create", Describe: "Describe", Alter: "Alter", AlterRequestStem: "GadgetMini"}, model.SdkMethods)
}

func Test_SdkMethods_objectWithoutVariantCallsTheBaseMethods(t *testing.T) {
	model := lifecycleModel(withHooks(ssot.WithCreateInSdk(ssot.Generated())))

	require.Equal(t, SdkMethodsModel{Create: "Create", Describe: "Describe", Alter: "Alter", AlterRequestStem: "Pool"}, model.SdkMethods)
}

func Test_CreateMapping_fixedAttributeIsNotACreateOption(t *testing.T) {
	obj := ssot.Object{
		Name: "Pool", NamePlural: "Pools", IdType: "AccountObjectIdentifier",
		Attributes: []ssot.Attribute{
			{Name: "kind", Type: ssot.AttrString, FixedValue: "STANDARD"},
			{Name: "comment", Type: ssot.AttrString},
		},
		ResourceHooks: []ssot.ResourceHookOption{ssot.WithApplyCreateOptionals(ssot.Generated())},
	}
	model := ModelFromInputObject(ResourceObject{Object: obj}, nil, nil)

	got := renderTemplate(t, "generatedApplyCreateOptionals", model)
	require.Contains(t, got, `"comment"`)
	require.NotContains(t, got, `"kind"`)
}

func Test_SdkMethods_describeDetailsMethod(t *testing.T) {
	obj := ssot.Object{
		Name:       "Gadget",
		NamePlural: "Gadgets",
		IdType:     "AccountObjectIdentifier",
		Generators: []ssot.GeneratorOption{ssot.WithSdk(ssot.SdkDescribe(ssot.SdkDescribeDetails(ssot.SdkDescribeDetailsMethod())))},
	}
	require.Equal(t, "DescribeDetails", ModelFromInputObject(ResourceObject{Object: obj}, nil, nil).SdkMethods.Describe)

	obj.Generators = []ssot.GeneratorOption{ssot.WithSdk(ssot.SdkDescribe(ssot.SdkDescribeDetails()))}
	require.Equal(t, "Describe", ModelFromInputObject(ResourceObject{Object: obj}, nil, nil).SdkMethods.Describe)
}
