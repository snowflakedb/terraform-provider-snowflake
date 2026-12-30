package gen

import "github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/ssot"

// SchemaValueType is the plugin-sdk schema.ValueType name without the package prefix.
type SchemaValueType string

const (
	SchemaTypeString SchemaValueType = "TypeString"
	SchemaTypeInt    SchemaValueType = "TypeInt"
	SchemaTypeBool   SchemaValueType = "TypeBool"
	SchemaTypeList   SchemaValueType = "TypeList"
	SchemaTypeSet    SchemaValueType = "TypeSet"
)

// ResourceAttribute is schema chrome after applying resource attribute rules.
type ResourceAttribute struct {
	Name   string
	TfType SchemaValueType
	// Classified is how Terraform holds the value, such as a boolean string or an int with a sentinel default.
	Classified ssot.ClassifiedField
	// HasSnowflakeDefault is copied from the definition: Snowflake reports a value when the configuration omits it.
	HasSnowflakeDefault bool
	// ShowValueAdjusted is copied from the definition: the AfterSetConfigFields ext writes the attribute.
	ShowValueAdjusted bool
	// FixedValue is copied from the definition: the constant the resource always creates, so an import of another value is rejected.
	FixedValue string
	// ConvertsInPlace is true when the definition has an update mapping, so an object of another type is converted with ALTER.
	ConvertsInPlace bool
	// ShowKey is the SHOW and DESCRIBE key of the attribute, which differs from Name when the definition sets ShowName.
	ShowKey string
	// ReadFromShow is an attribute that Read takes from SHOW instead of the config, see readFromShow.
	ReadFromShow bool
	// CreateOnly is a top-level field applied only on create. Its changes are ignored afterwards.
	CreateOnly       bool
	Required         bool
	Optional         bool
	Computed         bool
	ForceNew         bool
	Sensitive        bool
	MinItems         *int
	MaxItems         *int
	DescriptionExpr  string
	DeprecatedExpr   string
	DefaultExpr      string
	ValidateDiagExpr string
	DiffSuppressExpr string
	ConflictsWith    []string
	AtLeastOneOf     []string
	ExactlyOneOf     []string
	Elem             *ResourceAttribute
	Children         []ResourceAttribute
	// SdkString marks a block that SQL and the outputs hold as one string. The recompute lists still watch it.
	SdkString            bool
	EnumName             string // SDK enum type name; empty when the attribute is not an enum
	CreateConstructorArg *CreateConstructorArg
	CreateOptionalCall   *CreateOptionalCall
	CreateBlock          *CreateRequestFunc
	UpdateCall           *UpdateCall
}
