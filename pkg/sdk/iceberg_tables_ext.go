package sdk

import (
	"context"
	"encoding/json"
	"log"
)

func (r *CreateIcebergTableRequest) GetName() SchemaObjectIdentifier {
	return r.name
}

func (v *icebergTables) ShowParameters(ctx context.Context, id SchemaObjectIdentifier) ([]*Parameter, error) {
	return v.client.Parameters.ShowParameters(ctx, &ShowParametersOptions{
		In: &ParametersIn{
			Table: id,
		},
	})
}

// additionalConvert handles fields declared with WithManualConvert() in iceberg_tables_def.go.
//
// partition_specs is a JSON document, but SHOW ICEBERG TABLES returns a non-JSON placeholder
// ("Error fetching partition specs for this table") together with current_partition_spec_id = -1 when
// Snowflake cannot build the specs, e.g. for an unmanaged table whose non-identity partition field
// (DAY, MONTH, ...) is named like a table column. The table itself is still usable, so such a row must not
// fail the whole SHOW (SNOW-4757913). In that case PartitionSpecs stays empty and the unparsed value is set in
// PartitionSpecsRaw, which is empty otherwise.
func (r icebergTableRow) additionalConvert(result *IcebergTable) error {
	var partitionSpecs []IcebergTablePartitionSpec
	if err := json.Unmarshal([]byte(r.PartitionSpecs), &partitionSpecs); err != nil {
		log.Printf("[DEBUG] Could not parse partition specs of Iceberg table %s (current partition spec id: %d), keeping only the raw value %q: %v",
			NewSchemaObjectIdentifier(r.DatabaseName, r.SchemaName, r.Name).FullyQualifiedName(), r.CurrentPartitionSpecId, r.PartitionSpecs, err)
		result.PartitionSpecsRaw = r.PartitionSpecs
		return nil
	}
	result.PartitionSpecs = partitionSpecs
	return nil
}

// TypeString returns the best available textual representation of the column's data type:
// the parsed form when available, otherwise the raw DESC output.
func (d IcebergTableDetails) TypeString() string {
	if d.Type != nil {
		return d.Type.ToSql()
	}
	return d.DataTypeRaw
}

type IcebergTablePartitionSpec struct {
	SpecId int                              `json:"spec-id"`
	Fields []IcebergTablePartitionSpecField `json:"fields"`
}

type IcebergTablePartitionSpecField struct {
	Name      string `json:"name"`
	Transform string `json:"transform"`
	SourceId  int    `json:"source-id"`
	FieldId   int    `json:"field-id"`
}

// IcebergTableAutoRefreshStatus is the parsed form of the auto_refresh_status JSON column returned by
// SHOW ICEBERG TABLES. It is empty (the column is "") for tables without auto-refresh configured.
type IcebergTableAutoRefreshStatus struct {
	CurrentSnapshotId    int     `json:"currentSnapshotId"`
	LastSnapshotTime     *string `json:"lastSnapshotTime"`
	PendingSnapshotCount int     `json:"pendingSnapshotCount"`
	ExecutionState       string  `json:"executionState"`
	LastUpdatedTime      string  `json:"lastUpdatedTime"`
}
