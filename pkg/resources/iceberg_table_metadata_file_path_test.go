package resources

import (
	"testing"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"
	"github.com/stretchr/testify/assert"
)

func TestMetadataFilePathRelativeToStorageBaseUrl(t *testing.T) {
	tests := []struct {
		name             string
		storageBaseUrl   string
		metadataLocation string
		expected         string
		expectedOk       bool
	}{
		{
			name:             "same scheme",
			storageBaseUrl:   "s3://bucket/",
			metadataLocation: "s3://bucket/iceberg/metadata/v1.metadata.json",
			expected:         "iceberg/metadata/v1.metadata.json",
			expectedOk:       true,
		},
		{
			name:             "base url without a trailing slash",
			storageBaseUrl:   "s3://bucket/prefix",
			metadataLocation: "s3://bucket/prefix/metadata/v1.metadata.json",
			expected:         "metadata/v1.metadata.json",
			expectedOk:       true,
		},
		{
			name:             "base url with a path",
			storageBaseUrl:   "s3://bucket/gluedb/",
			metadataLocation: "s3://bucket/gluedb/metadata/00012-37be5279.metadata.json",
			expected:         "metadata/00012-37be5279.metadata.json",
			expectedOk:       true,
		},
		{
			name:             "different scheme",
			storageBaseUrl:   "s3compat://bucket/",
			metadataLocation: "s3://bucket/iceberg_test_table/metadata/v1.metadata.json",
			expected:         "iceberg_test_table/metadata/v1.metadata.json",
			expectedOk:       true,
		},
		{
			name:             "metadata location with an endpoint host",
			storageBaseUrl:   "s3compat://bucket/",
			metadataLocation: "https://s3.us-west-2.amazonaws.com/bucket/iceberg_test_table/metadata/v1.metadata.json",
			expected:         "iceberg_test_table/metadata/v1.metadata.json",
			expectedOk:       true,
		},
		{
			name:             "gcs",
			storageBaseUrl:   "gcs://bucket/path/",
			metadataLocation: "gs://bucket/path/metadata/v1.metadata.json",
			expected:         "metadata/v1.metadata.json",
			expectedOk:       true,
		},
		{
			name:             "azure",
			storageBaseUrl:   "azure://account.blob.core.windows.net/container/path/",
			metadataLocation: "azure://account.blob.core.windows.net/container/path/metadata/v1.metadata.json",
			expected:         "metadata/v1.metadata.json",
			expectedOk:       true,
		},
		{
			name:             "bucket name that is a prefix of another bucket",
			storageBaseUrl:   "s3://bucket/",
			metadataLocation: "s3://bucket-other/metadata/v1.metadata.json",
			expectedOk:       false,
		},
		{
			name:             "metadata location outside of the storage location",
			storageBaseUrl:   "s3://bucket/path/",
			metadataLocation: "s3://bucket/other/metadata/v1.metadata.json",
			expectedOk:       false,
		},
		{
			name:             "metadata location equal to the storage location",
			storageBaseUrl:   "s3://bucket/path/",
			metadataLocation: "s3://bucket/path/",
			expectedOk:       false,
		},
		{
			name:             "empty storage base url",
			storageBaseUrl:   "",
			metadataLocation: "s3://bucket/path/metadata/v1.metadata.json",
			expectedOk:       false,
		},
		{
			name:             "empty metadata location",
			storageBaseUrl:   "s3://bucket/",
			metadataLocation: "",
			expectedOk:       false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			actual, ok := metadataFilePathRelativeToStorageBaseUrl(tt.storageBaseUrl, tt.metadataLocation)
			assert.Equal(t, tt.expectedOk, ok)
			assert.Equal(t, tt.expected, actual)
		})
	}
}

func TestActiveStorageLocationBaseUrl(t *testing.T) {
	first := sdk.ExternalVolumeStorageLocationDetails{Name: "first", StorageBaseUrl: "s3://first/"}
	second := sdk.ExternalVolumeStorageLocationDetails{Name: "second", StorageBaseUrl: "s3://second/"}

	t.Run("active storage location is selected by name", func(t *testing.T) {
		baseUrl, ok := activeStorageLocationBaseUrl(&sdk.ExternalVolumeDetails{StorageLocations: []sdk.ExternalVolumeStorageLocationDetails{first, second}, Active: "second"})
		assert.True(t, ok)
		assert.Equal(t, "s3://second/", baseUrl)
	})

	t.Run("the only storage location is used when there is no active one", func(t *testing.T) {
		baseUrl, ok := activeStorageLocationBaseUrl(&sdk.ExternalVolumeDetails{StorageLocations: []sdk.ExternalVolumeStorageLocationDetails{first}})
		assert.True(t, ok)
		assert.Equal(t, "s3://first/", baseUrl)
	})

	t.Run("unknown when there is no active storage location and there are many", func(t *testing.T) {
		_, ok := activeStorageLocationBaseUrl(&sdk.ExternalVolumeDetails{StorageLocations: []sdk.ExternalVolumeStorageLocationDetails{first, second}})
		assert.False(t, ok)
	})

	t.Run("unknown when there are no storage locations", func(t *testing.T) {
		_, ok := activeStorageLocationBaseUrl(&sdk.ExternalVolumeDetails{})
		assert.False(t, ok)
	})
}
