package model

func S3StorageIntegration(resourceName string, name string, awsRoleArn string) *StorageIntegrationModel {
	return StorageIntegration(resourceName, name, []string{"s3://foo/"}, "S3").
		WithStorageAwsRoleArn(awsRoleArn)
}
