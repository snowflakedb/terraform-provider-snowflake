package resources

import (
	"context"
	"fmt"
	"log"
	"strings"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"
)

// trimUrlScheme removes the scheme (for example, s3://, s3gov://, s3compat://, gcs://, azure://, or https://) from a URL.
func trimUrlScheme(url string) string {
	if _, after, found := strings.Cut(url, "://"); found {
		return after
	}
	return url
}

// metadataFilePathRelativeToStorageBaseUrl returns the part of metadataLocation that follows storageBaseUrl.
// SYSTEM$GET_ICEBERG_TABLE_INFORMATION returns the metadata location as a full cloud URL, while the table is
// created with a path relative to the storage location of the external volume. The scheme is ignored in the
// comparison because it can differ between the two (for example, s3compat:// in the external volume and s3:// in
// the metadata location). When the storage location is not at the beginning of the metadata location (for example,
// when the metadata location also contains the endpoint host), the first occurrence after a "/" is used.
// It returns false when the relative path cannot be determined.
func metadataFilePathRelativeToStorageBaseUrl(storageBaseUrl string, metadataLocation string) (string, bool) {
	base := strings.TrimSuffix(trimUrlScheme(storageBaseUrl), "/")
	if base == "" {
		return "", false
	}
	base += "/"
	location := trimUrlScheme(metadataLocation)

	var relative string
	if after, found := strings.CutPrefix(location, base); found {
		relative = after
	} else if _, after, found := strings.Cut(location, "/"+base); found {
		relative = after
	}
	if relative == "" {
		return "", false
	}
	return relative, true
}

// activeStorageLocationBaseUrl returns the storage base URL of the active storage location of the external volume.
func activeStorageLocationBaseUrl(details *sdk.ExternalVolumeDetails) (string, bool) {
	for _, location := range details.StorageLocations {
		if location.Name == details.Active {
			return location.StorageBaseUrl, true
		}
	}
	// The active storage location is not returned when the external volume has only one.
	if len(details.StorageLocations) == 1 {
		return details.StorageLocations[0].StorageBaseUrl, true
	}
	return "", false
}

// readIcebergTableMetadataFilePath reads the metadata file path (relative to the active storage location of the
// external volume) of the Iceberg table created from files. SHOW and DESCRIBE do not return it, so it is derived from
// SYSTEM$GET_ICEBERG_TABLE_INFORMATION. It returns false when the path cannot be determined; in that case, the value in
// the state should be left untouched.
func readIcebergTableMetadataFilePath(ctx context.Context, client *sdk.Client, id sdk.SchemaObjectIdentifier, table *sdk.IcebergTable) (string, bool) {
	if table.ExternalVolumeName == nil {
		return "", false
	}
	path, err := getIcebergTableMetadataFilePath(ctx, client, id, *table.ExternalVolumeName)
	if err != nil {
		// The read must not fail because of this best-effort lookup (for example, when the role cannot describe the external volume).
		log.Printf("[WARN] Could not read the metadata file path of the Iceberg table %s: %v", id.FullyQualifiedName(), err)
		return "", false
	}
	return path, path != ""
}

func getIcebergTableMetadataFilePath(ctx context.Context, client *sdk.Client, id sdk.SchemaObjectIdentifier, externalVolumeId sdk.AccountObjectIdentifier) (string, error) {
	information, err := client.SystemFunctions.GetIcebergTableInformation(ctx, sdk.NewGetIcebergTableInformationRequest(*sdk.NewGetIcebergTableInformationArgumentsRequest(id)))
	if err != nil {
		return "", fmt.Errorf("getting the Iceberg table information: %w", err)
	}

	externalVolume, err := client.ExternalVolumes.DescribeDetails(ctx, externalVolumeId)
	if err != nil {
		return "", fmt.Errorf("describing the external volume %s: %w", externalVolumeId.FullyQualifiedName(), err)
	}
	storageBaseUrl, ok := activeStorageLocationBaseUrl(externalVolume)
	if !ok {
		return "", fmt.Errorf("the active storage location of the external volume %s is unknown", externalVolumeId.FullyQualifiedName())
	}

	path, ok := metadataFilePathRelativeToStorageBaseUrl(storageBaseUrl, information.MetadataLocation)
	if !ok {
		return "", fmt.Errorf("the metadata location %q is not under the storage location %q", information.MetadataLocation, storageBaseUrl)
	}
	return path, nil
}
