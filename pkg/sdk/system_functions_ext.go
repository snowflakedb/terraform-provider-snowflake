package sdk

import (
	"bytes"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/collections"
)

type BehaviorChangeBundleInfo struct {
	Name      string `json:"name"`
	IsDefault bool   `json:"isDefault"`
	IsEnabled bool   `json:"isEnabled"`
}

type clusteringInformationDbStruct struct {
	ClusterByKeys               string                         `json:"cluster_by_keys"`
	Version                     string                         `json:"version"`
	TotalPartitionCount         int                            `json:"total_partition_count"`
	TotalConstantPartitionCount int                            `json:"total_constant_partition_count"`
	AverageOverlaps             float64                        `json:"average_overlaps"`
	AverageDepth                float64                        `json:"average_depth"`
	PartitionDepthHistogram     map[string]int                 `json:"partition_depth_histogram"`
	ClusteringErrors            []clusteringErrorEntryDbStruct `json:"clustering_errors"`
}

type clusteringErrorEntryDbStruct struct {
	Timestamp string `json:"timestamp"`
	Error     string `json:"error"`
}

type icebergTableInformationDbStruct struct {
	MetadataLocation string `json:"metadataLocation"`
	Status           string `json:"status"`
}

type catalogLinkedDatabaseConfigDbStruct struct {
	CatalogIntegration        string   `json:"catalog_integration"`
	CatalogName               *string  `json:"catalog_name"`
	ExternalVolume            *string  `json:"external_volume"`
	SyncIntervalSeconds       *int     `json:"sync_interval_seconds"`
	NamespaceMode             *string  `json:"namespace_mode"`
	NamespaceFlattenDelimiter *string  `json:"namespace_flatten_delimiter"`
	AllowedWriteOperations    *string  `json:"allowed_write_operations"`
	CatalogCaseSensitivity    *string  `json:"catalog_case_sensitivity"`
	IsSuspended               *bool    `json:"is_suspended"`
	AllowedNamespaces         []string `json:"allowed_namespaces"`
	BlockedNamespaces         []string `json:"blocked_namespaces"`
}

type catalogLinkFailureDetailDbStruct struct {
	QualifiedEntityName string `json:"qualifiedEntityName"`
	EntityDomain        string `json:"entityDomain"`
	Operation           string `json:"operation"`
	ErrorCode           string `json:"errorCode"`
	ErrorMessage        string `json:"errorMessage"`
}

type catalogLinkStatusDbStruct struct {
	ExecutionState                string                             `json:"executionState"`
	FailedExecutionStateReason    *string                            `json:"failedExecutionStateReason"`
	FailedExecutionStateErrorCode *string                            `json:"failedExecutionStateErrorCode"`
	LastLinkAttemptStartTime      *time.Time                         `json:"lastLinkAttemptStartTime"`
	FailureDetails                []catalogLinkFailureDetailDbStruct `json:"failureDetails"`
}

type snowflakeEgressIpRangeDbStruct struct {
	Ipv4Prefix string   `json:"ipv4_prefix"`
	Effective  *string  `json:"effective"`
	Expires    *string  `json:"expires"`
	Published  *string  `json:"published"`
	Usage      []string `json:"usage"`
}

// snowflakeEgressIpRangesDbStruct accepts a single object as well as an array. Snowflake returns an array,
// but the SYSTEM$GET_SNOWFLAKE_EGRESS_IP_RANGES documentation shows a single object.
type snowflakeEgressIpRangesDbStruct []snowflakeEgressIpRangeDbStruct

func (r *snowflakeEgressIpRangesDbStruct) UnmarshalJSON(b []byte) error {
	if b = bytes.TrimSpace(b); len(b) > 0 && b[0] == '{' {
		var one snowflakeEgressIpRangeDbStruct
		if err := json.Unmarshal(b, &one); err != nil {
			return err
		}
		*r = snowflakeEgressIpRangesDbStruct{one}
		return nil
	}
	type plain snowflakeEgressIpRangesDbStruct // avoids infinite recursion
	return json.Unmarshal(b, (*plain)(r))
}

func (r *GetTagRequest) adjust() {
	r.Arguments.ObjectType = normalizeGetTagObjectType(r.Arguments.ObjectType)
}

// Snowflake SYSTEM$GET_TAG domains that differ from the DDL object type.
// DDL uses AGENT (CREATE/ALTER AGENT); GET_TAG expects CORTEX AGENT.
const getTagDomainCortexAgent ObjectType = "CORTEX AGENT"

// normalize object types for some values because of errors like below
// SQL compilation error: Invalid value VIEW for argument OBJECT_TYPE. Please use object type TABLE for all kinds of table-like objects.
// TODO [SNOW-1022645]: discuss how we handle situation like this in the SDK
func normalizeGetTagObjectType(objectType ObjectType) ObjectType {
	if slices.Contains([]ObjectType{ObjectTypeView, ObjectTypeMaterializedView, ObjectTypeExternalTable, ObjectTypeEventTable}, objectType) {
		return ObjectTypeTable
	}
	if objectType == ObjectTypeExternalFunction {
		return ObjectTypeFunction
	}
	// ObjectTypeIcebergTableColumn is a dedicated type for handling iceberg table column tags.
	// However, Snowflake expects just the column type.
	if objectType == ObjectTypeIcebergTableColumn {
		return ObjectTypeColumn
	}
	if objectType == ObjectTypeAgent {
		return getTagDomainCortexAgent
	}
	return objectType
}

func (opts *GetTagOptions) additionalValidations() error {
	if err := validateUserInput(opts.Arguments.ObjectType.String()); err != nil {
		return fmt.Errorf("invalid object type: %w", err)
	}
	return nil
}

func parsePipeExecutionState(raw string) (PipeExecutionState, error) {
	var pipeStatus map[string]any
	if err := json.Unmarshal([]byte(raw), &pipeStatus); err != nil {
		return "", err
	}
	executionState, ok := pipeStatus["executionState"]
	if !ok {
		return "", NewError(fmt.Sprintf("executionState key not found in: %s", pipeStatus))
	}
	return PipeExecutionState(executionState.(string)), nil
}

func parseIcebergTableMetadataLocation(raw string) (string, error) {
	var info icebergTableInformationDbStruct
	if err := json.Unmarshal([]byte(raw), &info); err != nil {
		return "", err
	}
	if !strings.EqualFold(info.Status, "success") {
		return "", fmt.Errorf("getting iceberg table information failed: %s", info.Status)
	}
	return info.MetadataLocation, nil
}

func (r clusteringInformationRow) additionalConvert(result *ClusteringInformation) error {
	parsed, err := parseClusteringInformation(r.ClusteringInformation)
	if err != nil {
		return err
	}
	*result = *parsed
	return nil
}

func (r snowflakeEgressIpRangesRow) additionalConvert(result *SnowflakeEgressIpRanges) error {
	parsed, err := parseSnowflakeEgressIpRanges(r.Ranges)
	if err != nil {
		return err
	}
	*result = *parsed
	return nil
}

func (r catalogLinkedDatabaseConfigRow) additionalConvert(result *CatalogLinkedDatabaseConfig) error {
	parsed, err := parseCatalogLinkedDatabaseConfig(r.Config)
	if err != nil {
		return err
	}
	*result = *parsed
	return nil
}

func (r catalogLinkStatusRow) additionalConvert(result *CatalogLinkStatus) error {
	parsed, err := parseCatalogLinkStatus(r.Status)
	if err != nil {
		return err
	}
	*result = *parsed
	return nil
}

func parseClusteringInformation(raw string) (*ClusteringInformation, error) {
	var info clusteringInformationDbStruct
	if err := json.Unmarshal([]byte(raw), &info); err != nil {
		return nil, err
	}

	return &ClusteringInformation{
		ClusterByKeys:               info.ClusterByKeys,
		Version:                     info.Version,
		TotalPartitionCount:         info.TotalPartitionCount,
		TotalConstantPartitionCount: info.TotalConstantPartitionCount,
		AverageOverlaps:             info.AverageOverlaps,
		AverageDepth:                info.AverageDepth,
		PartitionDepthHistogram:     info.PartitionDepthHistogram,
		ClusteringErrors: collections.Map(info.ClusteringErrors, func(entry clusteringErrorEntryDbStruct) ClusteringError {
			return ClusteringError{
				Timestamp: entry.Timestamp,
				Error:     entry.Error,
			}
		}),
	}, nil
}

// SYSTEM$GET_CATALOG_LINKED_DATABASE_CONFIG embeds single quotes in the namespace values (e.g. "'ns1'"),
// unlike the values passed to CREATE/ALTER.
func unquoteCatalogLinkedDatabaseNamespace(namespace string) string {
	return strings.TrimSuffix(strings.TrimPrefix(namespace, "'"), "'")
}

func parseCatalogLinkedDatabaseConfig(raw string) (*CatalogLinkedDatabaseConfig, error) {
	var config catalogLinkedDatabaseConfigDbStruct
	if err := json.Unmarshal([]byte(raw), &config); err != nil {
		return nil, err
	}

	result := &CatalogLinkedDatabaseConfig{
		CatalogName:               config.CatalogName,
		SyncIntervalSeconds:       config.SyncIntervalSeconds,
		NamespaceFlattenDelimiter: config.NamespaceFlattenDelimiter,
		IsSuspended:               config.IsSuspended,
		AllowedNamespaces:         collections.Map(config.AllowedNamespaces, unquoteCatalogLinkedDatabaseNamespace),
		BlockedNamespaces:         collections.Map(config.BlockedNamespaces, unquoteCatalogLinkedDatabaseNamespace),
	}
	mapStringWithMapping(&result.CatalogIntegration, config.CatalogIntegration, ParseAccountObjectIdentifier)
	if config.ExternalVolume != nil {
		externalVolume, err := ParseAccountObjectIdentifier(*config.ExternalVolume)
		if err != nil {
			return nil, err
		}
		result.ExternalVolume = new(externalVolume)
	}
	if config.NamespaceMode != nil {
		namespaceMode, err := ToCatalogLinkedDatabaseNamespaceMode(*config.NamespaceMode)
		if err != nil {
			return nil, err
		}
		result.NamespaceMode = new(namespaceMode)
	}
	if config.AllowedWriteOperations != nil {
		allowedWriteOperations, err := ToCatalogLinkedDatabaseAllowedWriteOperations(*config.AllowedWriteOperations)
		if err != nil {
			return nil, err
		}
		result.AllowedWriteOperations = new(allowedWriteOperations)
	}
	if config.CatalogCaseSensitivity != nil {
		catalogCaseSensitivity, err := ToDatabaseCatalogCaseSensitivity(*config.CatalogCaseSensitivity)
		if err != nil {
			return nil, err
		}
		result.CatalogCaseSensitivity = new(catalogCaseSensitivity)
	}
	return result, nil
}

func parseCatalogLinkStatus(raw string) (*CatalogLinkStatus, error) {
	var status catalogLinkStatusDbStruct
	if err := json.Unmarshal([]byte(raw), &status); err != nil {
		return nil, err
	}

	return &CatalogLinkStatus{
		ExecutionState:                status.ExecutionState,
		FailedExecutionStateReason:    status.FailedExecutionStateReason,
		FailedExecutionStateErrorCode: status.FailedExecutionStateErrorCode,
		LastLinkAttemptStartTime:      status.LastLinkAttemptStartTime,
		FailureDetails: collections.Map(status.FailureDetails, func(entry catalogLinkFailureDetailDbStruct) CatalogLinkFailureDetail {
			return CatalogLinkFailureDetail{
				QualifiedEntityName: entry.QualifiedEntityName,
				EntityDomain:        entry.EntityDomain,
				Operation:           entry.Operation,
				ErrorCode:           entry.ErrorCode,
				ErrorMessage:        entry.ErrorMessage,
			}
		}),
	}, nil
}

// parseSnowflakeEgressIpRanges parses the output of SYSTEM$GET_SNOWFLAKE_EGRESS_IP_RANGES. With the extended metadata
// (Azure by default), Snowflake adds `//` comments after the effective and published fields. The function accepts the
// hideAnnotations argument only where Snowflake enables it, so the comments are removed here instead.
func parseSnowflakeEgressIpRanges(raw string) (*SnowflakeEgressIpRanges, error) {
	var ranges snowflakeEgressIpRangesDbStruct
	if err := json.Unmarshal([]byte(stripJsonLineComments(raw)), &ranges); err != nil {
		return nil, err
	}

	return &SnowflakeEgressIpRanges{
		Ranges: collections.Map(ranges, func(entry snowflakeEgressIpRangeDbStruct) SnowflakeEgressIpRange {
			return SnowflakeEgressIpRange{
				Ipv4Prefix: entry.Ipv4Prefix,
				Effective:  entry.Effective,
				Expires:    entry.Expires,
				Published:  entry.Published,
				Usage:      entry.Usage,
			}
		}),
	}, nil
}

// stripJsonLineComments removes `//` comments that start outside a JSON string, up to the end of the line.
// A `//` inside a string value, such as a URL, is kept.
func stripJsonLineComments(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	inString, escaped := false, false
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch {
		case inString:
			b.WriteByte(c)
			switch {
			case escaped:
				escaped = false
			case c == '\\':
				escaped = true
			case c == '"':
				inString = false
			}
		case c == '"':
			inString = true
			b.WriteByte(c)
		case c == '/' && i+1 < len(s) && s[i+1] == '/':
			for i+1 < len(s) && s[i+1] != '\n' {
				i++
			}
		default:
			b.WriteByte(c)
		}
	}
	return b.String()
}
