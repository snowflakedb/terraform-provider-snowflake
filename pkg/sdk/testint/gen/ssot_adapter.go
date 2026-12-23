package gen

import (
	"fmt"
	"log"
	"maps"
	"slices"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/genhelpers"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/ssot"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/ssot/defs"
)

// GetAllObjects returns the objects that opt in to generated integration tests. A variant is generated with its base.
func GetAllObjects() []ssot.Object {
	return defs.SelectObjects(func(g ssot.Generators) bool { return g.IntegrationTests.Enabled }, func(obj ssot.Object) bool { return obj.VariantBase() == nil })
}

// ModelFromInputObject is the generator's model provider: the model of the object and of its variants.
func ModelFromInputObject(obj ssot.Object, preamble *genhelpers.PreambleModel, _ *log.Logger) Model {
	model := modelFromSsot(obj, defs.VariantsOf(obj))
	model.PreambleModel = preamble
	return model
}

// uniqueFixtures are the fixtures of the variants, once per field and type, in the order the variants send them.
func uniqueFixtures(variants []Variant) []Fixture {
	var fixtures []Fixture
	add := func(candidates []Fixture) {
		for _, c := range candidates {
			if !slices.ContainsFunc(fixtures, func(f Fixture) bool { return f.Field == c.Field && f.Type == c.Type && f.Slice == c.Slice }) {
				fixtures = append(fixtures, c)
			}
		}
	}
	for _, variant := range variants {
		add(variant.CompleteCreate.Fixtures())
		if variant.Alter != nil {
			add(variant.Alter.Set.Fixtures())
		}
	}
	return fixtures
}

// supportedIdTypes are the identifier types the test helpers can produce at random and as non-existing.
var supportedIdTypes = []string{"AccountObjectIdentifier", "DatabaseObjectIdentifier", "SchemaObjectIdentifier"}

// modelFromSsot fills the model of one object, and of the given variants that opt in, from their SSOT definitions. The
// SDK operations and request names come from the same definitions, so the tests follow the SDK they generate.
func modelFromSsot(obj ssot.Object, variants []ssot.Object) Model {
	g := ssot.ObjectGenerators(obj.Generators...)
	if !g.IntegrationTests.Enabled {
		panic(fmt.Sprintf("object %q is not enabled for integration tests generation", obj.Name))
	}
	if obj.VariantBase() != nil {
		panic(fmt.Sprintf("object %q is a variant; it is generated with its base", obj.Name))
	}
	if !slices.Contains(supportedIdTypes, obj.IdType) {
		panic(fmt.Sprintf("object %q: identifier type %q is not supported by the integration tests generator", obj.Name, obj.IdType))
	}
	cfg := obj.SdkConfig()
	if !cfg.Create {
		panic(fmt.Sprintf("object %q: integration tests need the SDK CREATE", obj.Name))
	}

	m := Model{
		Name:           obj.Name,
		NamePlural:     obj.NamePlural,
		Prefix:         genhelpers.FirstLetterLowercase(obj.NamePlural),
		BuildTag:       "non_account_level_tests",
		IdType:         obj.IdType,
		DescribeAssert: g.ObjectAssert.Describe,
		Operations:     operations(obj, cfg),
	}
	if g.IntegrationTests.AccountLevel {
		m.BuildTag = "account_level_tests"
	}

	exclusions := maps.Clone(g.IntegrationTests.Exclusions)
	if exclusions == nil {
		exclusions = map[ssot.IntegrationTestCase]string{}
	}
	skips := fieldSkips(obj, g.IntegrationTests)
	m.Variants = []Variant{newVariant(obj, g.IntegrationTests, skips, cfg.Create, cfg.Alter)}
	for _, variant := range variants {
		settings := ssot.ObjectGenerators(variant.Generators...).IntegrationTests
		if !settings.Enabled {
			continue
		}
		variantSkips := fieldSkips(variant, settings)
		m.Variants = append(m.Variants, newVariant(variant, settings, variantSkips, variant.HasCreateSpec(), variant.HasAlterSpec()))
		variantSkips.requireApplied()
		for name, reason := range settings.Exclusions {
			exclusions[name.ForVariant(variant.VariantSuffix())] = reason
		}
	}

	if m.DescribeAssert {
		required, _ := createFields(obj, skips)
		m.Describe = createStep(obj, outputColumns(obj, ssot.DescribeOutput), required).coverage()
	}
	skips.requireApplied()
	for _, r := range m.Variants {
		if r.Alter != nil && len(r.Alter.UnsetParameters) > 0 && !cfg.ShowParameters {
			panic(fmt.Sprintf("object %q: the generated UNSET of parameters needs the SDK ShowParameters", obj.Name))
		}
	}
	m.Fixtures = uniqueFixtures(m.Variants)
	addCases(&m, exclusions, g.IntegrationTests.ManualCases)
	m.OperationTypes = operationTypes(m)
	return m
}

// operations are the SDK operations of the object, other than CREATE and ALTER.
func operations(obj ssot.Object, cfg ssot.SdkGenerator) Operations {
	o := Operations{Rename: obj.SupportsRenameTo && cfg.Alter}
	if cfg.Drop {
		o.DropRequest = obj.SdkRequestName("Drop")
	}
	if cfg.Show {
		o.Show = &Show{Request: obj.SdkRequestName("Show"), Like: cfg.ShowOptionalLike, StartsWith: cfg.ShowOptionalStartsWith, LimitFrom: cfg.ShowOptionalLimitFrom}
	}
	if cfg.Describe {
		// A DESCRIBE with raw rows returns the list of its properties, see ssot.Object.DescribePlainName.
		rows := len(obj.DescribeRows.Columns) > 0
		o.Describe = &TypeRef{Package: "sdk", Name: obj.DescribePlainName(), Pointer: !rows, Slice: rows}
	}
	return o
}

// newVariant fills the model of the base variant, which is the object itself, or of one of its variants.
func newVariant(obj ssot.Object, settings ssot.IntegrationTestsGenerator, skips *skips, hasCreate, hasAlter bool) Variant {
	if !hasCreate {
		panic(fmt.Sprintf("object %q: integration tests need CREATE", obj.Name))
	}
	suffix := obj.VariantSuffix()
	cols := outputColumns(obj, ssot.ShowOutput)
	required, optional := createFields(obj, skips)
	r := Variant{
		Name:            suffix,
		ShowAssert:      obj.Name,
		CreateRequest:   obj.SdkRequestName("Create"),
		CreateMethod:    method(settings, ssot.IntegrationTestOperationCreate, suffix),
		CreateArguments: createArguments(obj, required),
	}
	r.BasicCreate, r.CompleteCreate = createRequests(obj, cols, required, optional)
	if hasAlter {
		r.AlterRequest = obj.SdkRequestName("Alter")
		r.AlterMethod = method(settings, ssot.IntegrationTestOperationAlter, suffix)
		r.Alter = alterModel(obj, skips, cols, required)
	}
	if r.sendsParameters() && !ssot.ObjectGenerators(obj.Generators...).ObjectParametersAssert.Enabled {
		panic(fmt.Sprintf("object %q: the generated requests send parameters, so the object needs WithObjectParametersAssert", obj.Name))
	}
	return r
}

// method is the SDK method an operation calls: the custom method of the settings, or the generated one.
func method(settings ssot.IntegrationTestsGenerator, operation ssot.IntegrationTestOperation, suffix string) string {
	if custom, ok := settings.Methods[operation]; ok {
		return custom
	}
	return string(operation) + suffix
}
