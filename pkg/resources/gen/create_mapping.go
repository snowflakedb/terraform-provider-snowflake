package gen

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/collections"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/genhelpers"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/ssot"
)

// CreateConstructorArg is one constructor argument of a create request, after the id for the object request.
// Var is the local variable, Get is the d.Get expression, and a non-empty EnumName converts the value with sdk.To<EnumName>.
// A non-empty Parser converts the value with that function, for an identifier the constructor takes as a typed value.
type CreateConstructorArg struct {
	Var      string
	Get      string
	EnumName string
	Parser   string
}

// CreateOptionalCall is one create helper call on a request.
// Key is the Go expression for the config key. Target is the request expression passed after the key.
type CreateOptionalCall struct {
	Helper string
	Key    string
	Target string
}

// CreateRequestBuild is how one create request is built: the object request in NewCreateRequest and
// ApplyCreateOptionals, or a block request in its parse function.
// ErrZero is the request value returned with a constructor argument error.
type CreateRequestBuild struct {
	Args    []CreateConstructorArg
	Calls   []CreateOptionalCall
	ErrZero string
}

// CreateRequestFunc is one generated function that builds an SDK request.
// The object function sets IdType, takes id sdk.<IdType>, returns the constructor pointer, and leaves optionals to ApplyCreateOptionals.
// A block function leaves IdType empty, takes the config prefix, applies optionals, and returns the request value.
type CreateRequestFunc struct {
	Name           string
	IdType         string
	ResultType     string
	NewFunc        string
	Leading        []string
	ReturnExpr     string
	ApplyOptionals bool
	CreateRequestBuild
}

// CallArgs is the constructor argument list, including any leading values such as the object id.
func (f CreateRequestFunc) CallArgs() string {
	return f.ConstructorCallArgs(f.Leading...)
}

// IdConfigFields are the config keys for a generated ParseIdFromConfig, in New<IdType> argument order.
// Account objects use name. Database objects also use database. Schema objects also use schema.
func (m ResourceModel) IdConfigFields() []string {
	return collections.Map(m.Identity, func(field ssot.ClassifiedField) string {
		return field.Name
	})
}

func (m ResourceModel) CreateRequestBuild() CreateRequestBuild {
	return newCreateRequestBuild(m.Attributes, "nil")
}

// CreateRequestFunc is the generated object create function. Optionals stay in ApplyCreateOptionals.
func (m ResourceModel) CreateRequestFunc() CreateRequestFunc {
	name := m.EffectiveSdkCreateRequestObjectName()
	return CreateRequestFunc{
		Name:               m.Prefix() + "NewCreateRequest",
		IdType:             m.IdType,
		ResultType:         "*sdk.Create" + name + "Request",
		NewFunc:            "sdk.NewCreate" + name + "Request",
		Leading:            []string{"id"},
		CreateRequestBuild: m.CreateRequestBuild(),
	}
}

// CreateBlockFuncs is every generated block parse function, each parent before the blocks under it.
func (m ResourceModel) CreateBlockFuncs() []CreateRequestFunc {
	funcs := make([]CreateRequestFunc, 0)
	var walk func([]ResourceAttribute)
	walk = func(attrs []ResourceAttribute) {
		for _, attr := range attrs {
			if attr.CreateBlock != nil {
				funcs = append(funcs, *attr.CreateBlock)
			}
			walk(attr.Children)
		}
	}
	walk(m.Attributes)
	return funcs
}

// ConstructorCallArgs is the constructor argument list: leading, then each argument variable.
func (b CreateRequestBuild) ConstructorCallArgs(leading ...string) string {
	return strings.Join(append(leading, collections.Map(b.Args, func(arg CreateConstructorArg) string { return arg.Var })...), ", ")
}

func newCreateRequestBuild(fields []ResourceAttribute, errZero string) CreateRequestBuild {
	build := CreateRequestBuild{ErrZero: errZero}
	for _, field := range fields {
		if field.CreateConstructorArg != nil {
			build.Args = append(build.Args, *field.CreateConstructorArg)
		}
		if field.CreateOptionalCall != nil {
			build.Calls = append(build.Calls, *field.CreateOptionalCall)
		}
	}
	return build
}

// createScope is the request a field belongs to. stem is the object name, or the block request stem inside a parse function.
// A field inside a block is read through the parse function prefix.
type createScope struct {
	stem    string
	inBlock bool
}

func (s createScope) key(name string) string {
	if s.inBlock {
		return fmt.Sprintf("prefix+%q", name)
	}
	return strconv.Quote(name)
}

func attachCreateMappings(objectName string, pairs []attributePair) {
	scope := createScope{stem: objectName}
	for _, pair := range pairs {
		attachFieldCreate(scope, pair)
	}
}

// attachFieldCreate records how one field is created: a constructor argument, a helper call, or a parsed block.
// The bool is false when the field has no create mapping. An object field is then left out, and a block holding it is not parsed.
func attachFieldCreate(scope createScope, pair attributePair) bool {
	src, dst := pair.def, pair.out
	// A fixed attribute is a constant of the CREATE statement, so the request has no setter for it.
	if src.SkipCreate || src.IsFixed() {
		return false
	}
	if len(src.NestedFields()) > 0 && src.CreateMapping == nil && (src.Type == ssot.AttrList || src.Type == ssot.AttrObject) {
		return attachBlockCreate(scope, pair)
	}
	if arg, ok := constructorArg(scope, src, *dst); ok {
		dst.CreateConstructorArg = arg
		return true
	}
	call, ok := createCallFor(scope.stem, src)
	if !ok {
		return false
	}
	dst.CreateOptionalCall = &CreateOptionalCall{Helper: call.Helper, Key: scope.key(src.Name), Target: call.Target}
	return true
}

// attachBlockCreate parses an optional list block when every field in it has a create mapping.
// Its request stem is the parent stem plus the block name, so the fields are mapped like the object's own.
func attachBlockCreate(scope createScope, pair attributePair) bool {
	src, dst := pair.def, pair.out
	if src.Required {
		return false
	}
	blockScope := createScope{stem: scope.stem + genhelpers.SnakeCaseToCamel(src.Name), inBlock: true}
	children := append([]ResourceAttribute(nil), dst.Children...)
	for _, child := range pairAttributes(src.NestedFields(), children) {
		if !attachFieldCreate(blockScope, child) {
			return false
		}
	}
	dst.Children = children

	parseName := "parse" + blockScope.stem
	call := blockCreateCall(src, parseName)
	dst.CreateOptionalCall = &CreateOptionalCall{Helper: call.Helper, Key: scope.key(src.Name), Target: call.Target}
	requestType := "sdk." + blockScope.stem + "Request"
	dst.CreateBlock = &CreateRequestFunc{
		Name:               parseName,
		ResultType:         requestType,
		NewFunc:            "sdk.New" + blockScope.stem + "Request",
		ReturnExpr:         "*request",
		ApplyOptionals:     true,
		CreateRequestBuild: newCreateRequestBuild(children, requestType+"{}"),
	}
	return true
}

// constructorArg is the constructor argument for a required field with no CreateMapping.
// A required SdkString object is the exception: its AttributeMappedValueCreate mapper turns the block into the string that the constructor takes.
// A type the constructor cannot take panics for an object field. Inside a block it returns false, so the block is not parsed, except for identifiers the constructor can parse.
func constructorArg(scope createScope, src ssot.Attribute, resolved ResourceAttribute) (*CreateConstructorArg, bool) {
	if src.SdkString && src.Required {
		mapper, ok := src.CreateMapping.(ssot.AttributeMappedValueCreate)
		if !ok {
			panic(fmt.Sprintf("object %q: required SdkString attribute %q needs an AttributeMappedValueCreate mapper", scope.stem, src.Name))
		}
		return &CreateConstructorArg{
			Var:    genhelpers.FirstLetterLowercaseParameterName(genhelpers.SnakeCaseToCamel(src.Name)),
			Get:    fmt.Sprintf("d.Get(%s).([]any)", scope.key(src.Name)),
			Parser: string(mapper),
		}, true
	}
	if src.CreateMapping != nil || !src.Required {
		return nil, false
	}
	var cast, parser string
	switch src.Type {
	case ssot.AttrInt:
		cast = "int"
	case ssot.AttrString:
		cast = "string"
	case ssot.AttrIdentifier:
		// An account object name is one string. Another identifier is a typed constructor argument, parsed from the string.
		if src.IdentifierType == "AccountObjectIdentifier" {
			cast = "string"
		} else if src.IdentifierType != "" {
			cast = "string"
			parser = "sdk.Parse" + src.IdentifierType
		}
	case ssot.AttrBool:
		cast = "bool"
	case ssot.AttrEnum:
		if resolved.EnumName != "" {
			cast = "string"
		}
	}
	if cast == "" {
		if scope.inBlock {
			return nil, false
		}
		panic(fmt.Sprintf("object %q: required attribute %q has no CreateMapping", scope.stem, src.Name))
	}
	return &CreateConstructorArg{
		Var:      genhelpers.FirstLetterLowercaseParameterName(genhelpers.SnakeCaseToCamel(src.Name)),
		Get:      fmt.Sprintf("d.Get(%s).(%s)", scope.key(src.Name), cast),
		EnumName: resolved.EnumName,
		Parser:   parser,
	}, true
}

// createCallFor uses an explicit CreateMapping when one is set.
// Otherwise it picks the helper from the attribute type and the schema default the attribute rules already chose.
func createCallFor(objectName string, src ssot.Attribute) (ssot.CreateCall, bool) {
	if src.CreateMapping != nil {
		return src.CreateMapping.CreateCall(objectName, src), true
	}
	return src.DeducedCreateCall(objectName)
}

// blockCreateCall parses a block. A single block passes the value to request.With<Field>.
// Any other list assigns &request.<Field>.
func blockCreateCall(attr ssot.Attribute, parseName string) ssot.CreateCall {
	goName := genhelpers.SnakeCaseToCamel(attr.Name)
	if attr.IsSingleBlock() {
		return ssot.CreateCall{
			Helper: "singleBlockAttributeCreate",
			Target: fmt.Sprintf("request.With%s, %s", goName, parseName),
		}
	}
	return ssot.CreateCall{
		Helper: "listBlockAttributeCreate",
		Target: fmt.Sprintf("&request.%s, %s", goName, parseName),
	}
}
