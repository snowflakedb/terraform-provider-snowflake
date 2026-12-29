package gen

import (
	"fmt"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/genhelpers"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/ssot"
)

// ExternalChangeMapping is one outputMapping argument.
// OutputKey is the show or describe state key. ConfigKey is the resource attribute.
// Compare matches the value stored in that output. Set is the config value.
type ExternalChangeMapping struct {
	OutputKey string
	ConfigKey string
	Compare   string
	Set       string
	// Normalize is the function that maps the saved output value before the comparison. Empty means none.
	Normalize string
}

// NormalizeExpr is the normalizeFunc argument of outputMapping.
func (m ExternalChangeMapping) NormalizeExpr() string {
	if m.Normalize == "" {
		return "nil"
	}
	return m.Normalize
}

// ExternalChangeBuild is the generated external-change function body.
// Prepare is the local declarations the mappings read.
type ExternalChangeBuild struct {
	Prepare  []string
	Mappings []ExternalChangeMapping
}

// ShowExternalChanges is the SHOW mappings for a generated HandleExternalChanges.
// An object that keeps the ext call gets an empty build.
func (m ResourceModel) ShowExternalChanges() ExternalChangeBuild {
	if !m.Hooks.HandleExternalChanges.Generate {
		return ExternalChangeBuild{}
	}
	if !m.Hooks.ShowByIdSafelyInSdk.Present {
		panic(fmt.Sprintf("object %q: HandleExternalChanges requires ShowByIdSafelyInSdk", m.Name))
	}
	build := m.externalChanges(m.ShowColumns, m.Prefix())
	for _, derived := range m.derivedAttributesWithDefault() {
		build.Mappings = append(build.Mappings, derived.externalChange(m.Prefix(), &build))
	}
	return build
}

// DescribeExternalChanges is the DESCRIBE mappings for a generated HandleExternalChangesInDescribe.
// An object that keeps the ext call gets an empty build.
func (m ResourceModel) DescribeExternalChanges() ExternalChangeBuild {
	if !m.Hooks.HandleExternalChangesInDescribe.Generate {
		return ExternalChangeBuild{}
	}
	if !m.Hooks.DescribeInSdk.Present {
		panic(fmt.Sprintf("object %q: HandleExternalChangesInDescribe requires DescribeInSdk", m.Name))
	}
	return m.externalChanges(m.DescribeColumns, "details")
}

func (m ResourceModel) externalChanges(columns []ssot.Column, receiver string) ExternalChangeBuild {
	attrs := make(map[string]ResourceAttribute, len(m.Attributes))
	for _, attr := range m.Attributes {
		attrs[attr.Name] = attr
	}
	identity := m.identityNames()
	var build ExternalChangeBuild
	for _, col := range columns {
		if !m.includeExternalChange(col, identity, attrs) {
			continue
		}
		build.Mappings = append(build.Mappings, m.mappingFor(col, attrs[col.Attr.Name], receiver, &build))
	}
	return build
}

// applyDerivedOutputDiffSuppress adds the show or describe output suppressor for every
// drift-tracked scalar. SHOW wins.
// An explicit SuppressShow or SuppressDescribe on the attribute is left as written.
func (m ResourceModel) applyDerivedOutputDiffSuppress(pairs []attributePair) {
	identity := m.identityNames()
	for _, pair := range pairs {
		attr, out := pair.def, pair.out
		if !scalarDriftCandidate(attr, out.ReadFromShow, identity) {
			continue
		}
		if derived, ok := m.derivedAttribute(attr.Name); ok && attr.HasSnowflakeDefault {
			if !hasSuppressKind(attr.DiffSuppress, ssot.SuppressShow) {
				out.DiffSuppressExpr = composeDiffSuppress(out.DiffSuppressExpr, derived.diffSuppress())
			}
			continue
		}
		if col, ok := findColumn(m.ShowColumns, attr.Name); ok {
			if hasSuppressKind(attr.DiffSuppress, ssot.SuppressShow) {
				continue
			}
			expr := fmt.Sprintf("IgnoreChangeToCurrentSnowflakeValueInShow(%q)", col.OutputKey())
			out.DiffSuppressExpr = composeDiffSuppress(out.DiffSuppressExpr, expr)
			continue
		}
		col, ok := findColumn(m.DescribeColumns, attr.Name)
		if !ok || !attr.HasSnowflakeDefault || hasSuppressKind(attr.DiffSuppress, ssot.SuppressDescribe) {
			continue
		}
		expr := fmt.Sprintf("IgnoreChangeToCurrentSnowflakeValueInDescribe(%q)", col.OutputKey())
		out.DiffSuppressExpr = composeDiffSuppress(out.DiffSuppressExpr, expr)
	}
}

func (m ResourceModel) identityNames() map[string]struct{} {
	fields := m.Identity
	names := make(map[string]struct{}, len(fields))
	for _, field := range fields {
		names[field.Name] = struct{}{}
	}
	return names
}

func scalarDriftCandidate(attr ssot.Attribute, readFromShow bool, identity map[string]struct{}) bool {
	if attr.Required || attr.IsFixed() || attr.CreateOnly || attr.Readonly || attr.SqlOnly || readFromShow {
		return false
	}
	if _, skip := identity[attr.Name]; skip {
		return false
	}
	return len(attr.Children) == 0 && attr.Type != ssot.AttrList && attr.Type != ssot.AttrSet && attr.Type != ssot.AttrObject
}

func hasSuppressKind(suppress ssot.DiffSuppress, kind ssot.DiffSuppressKind) bool {
	if suppress == nil {
		return false
	}
	for _, item := range suppress.Suppressors() {
		if item.Kind == kind {
			return true
		}
	}
	return false
}

// includeExternalChange reports a column that the generated external changes compare with the config.
func (m ResourceModel) includeExternalChange(column ssot.Column, identity map[string]struct{}, attrs map[string]ResourceAttribute) bool {
	if !m.comparesExternally(column, identity, attrs) {
		return false
	}
	col := column.Attr
	if len(col.Children) > 0 || col.Type == ssot.AttrList || col.Type == ssot.AttrSet {
		// The ext after the generated function handles the collections and the nested blocks.
		if m.Hooks.AfterHandleExternalChanges.Present {
			return false
		}
		m.panicExternal(col.Name, "nested blocks are not generated")
	}
	return true
}

// comparesExternally reports a column that external changes compare with the config, whether or not it can be generated.
func (m ResourceModel) comparesExternally(column ssot.Column, identity map[string]struct{}, attrs map[string]ResourceAttribute) bool {
	col := column.Attr
	describe := column.Kind == ssot.DescribeOutput
	if _, inShow := findColumn(m.ShowColumns, col.Name); describe && inShow {
		return false
	}
	attr, ok := attrs[col.Name]
	if !ok || attr.Required || attr.Computed {
		return false
	}
	if _, skip := identity[col.Name]; skip || attr.ReadFromShow || col.CreateOnly {
		return false
	}
	// A list is not copied from the configuration: SetConfigFields writes it from SHOW on every read.
	if !describe && attr.TfType == SchemaTypeList {
		return false
	}
	return !describe || col.HasSnowflakeDefault
}

// comparesNoShowColumn reports that no SHOW column is compared with the config, so HandleExternalChanges has nothing to do.
func (m ResourceModel) comparesNoShowColumn() bool {
	if len(m.derivedAttributesWithDefault()) > 0 {
		return false
	}
	attrs := make(map[string]ResourceAttribute, len(m.Attributes))
	for _, attr := range m.Attributes {
		attrs[attr.Name] = attr
	}
	identity := m.identityNames()
	for _, col := range m.ShowColumns {
		if m.comparesExternally(col, identity, attrs) {
			return false
		}
	}
	return true
}

func (m ResourceModel) mappingFor(col ssot.Column, resolved ResourceAttribute, receiver string, build *ExternalChangeBuild) ExternalChangeMapping {
	compare, set := m.outputValues(col.Attr, resolved, receiver+"."+col.GoName(), build)
	return ExternalChangeMapping{OutputKey: col.OutputKey(), ConfigKey: col.Attr.Name, Compare: compare, Set: set}
}

// outputValues is the compare and set expressions for one outputMapping.
// An OptionalInShow column prepares a local from the nullable SDK field.
func (m ResourceModel) outputValues(col *ssot.Attribute, resolved ResourceAttribute, goField string, build *ExternalChangeBuild) (string, string) {
	local := genhelpers.FirstLetterLowercaseParameterName(genhelpers.SnakeCaseToCamel(col.Name))
	switch col.Type {
	case ssot.AttrString, ssot.AttrEnum:
		if col.OptionalInShow {
			val, str := local+"Val", local+"Str"
			build.Prepare = append(build.Prepare, fmt.Sprintf("%s, %s := optionalStringOutputMapping(%s)", val, str, goField))
			return str, val
		}
		if col.Type == ssot.AttrEnum {
			return "string(" + goField + ")", goField
		}
		return goField, goField
	case ssot.AttrBool:
		if col.OptionalInShow {
			if !resolved.Classified.IsBoolString() {
				m.panicExternal(col.Name, "optional native bool is not generated")
			}
			val, str := local+"Val", local+"Str"
			build.Prepare = append(build.Prepare, fmt.Sprintf("%s, %s := optionalBooleanStringOutputMapping(%s)", val, str, goField))
			return val, str
		}
		if resolved.Classified.IsBoolString() {
			return goField, "booleanStringFromBool(" + goField + ")"
		}
		return goField, goField
	case ssot.AttrInt:
		if !col.OptionalInShow {
			return goField, goField
		}
		helper := "optionalIntOutputMapping"
		if resolved.Classified.IntDefault {
			helper = "optionalIntOutputMappingIntDefault"
		}
		build.Prepare = append(build.Prepare, fmt.Sprintf("%s := %s(%s)", local, helper, goField))
		return local, local
	case ssot.AttrIdentifier:
		if col.OptionalInShow {
			m.panicExternal(col.Name, "optional %q is not generated", col.Type)
		}
		expr := goField + ".Name()"
		if col.IdentifierType != "AccountObjectIdentifier" {
			expr = goField + ".FullyQualifiedName()"
		}
		return expr, expr
	default:
		if col.OptionalInShow {
			m.panicExternal(col.Name, "optional %q is not generated", col.Type)
		}
		m.panicExternal(col.Name, "unsupported type %q", col.Type)
	}
	return "", ""
}

func (m ResourceModel) panicExternal(attr, format string, args ...any) {
	panic(fmt.Sprintf("object %q: external change attribute %q: "+format, append([]any{m.Name, attr}, args...)...))
}
