package datatypes

// UuidDataType is based on https://docs.snowflake.com/en/sql-reference/data-types-uuid
// It does not have synonyms. It does not have any attributes.
type UuidDataType struct {
	plainDataType
}

func NewUuidDataType() DataType {
	return newUuidDataType(UuidLegacyDataType)
}

func newUuidDataType(underlyingType string) *UuidDataType {
	return &UuidDataType{plainDataType{underlyingType, UuidLegacyDataType}}
}

var UuidDataTypeSynonyms = []string{UuidLegacyDataType}

func parseUuidDataTypeRaw(raw sanitizedDataTypeRaw) (*UuidDataType, error) {
	return newUuidDataType(raw.matchedByType), nil
}
