# Iceberg table test fields

This directory serves as preloaded data for iceberg tables (on files and delta types). This directory cannot be uploaded to the external stage in test setup because of the following limitation:
```
091003 (22000): Failure using stage area. Cause: [GMDFOYIT_CDEECDC2_69C2_E6B3_0B0C_B6B39DFA61C8 GET and PUT commands are not supported with external stage]
```
This is why they are uploaded outside of the test workflow. You can use `aws` cli to view and upload the needed files. The structure on the S3 stage mimics the directory structure.

## Delta format creation
```python
import pandas as pd
from deltalake.writer import write_deltalake

df = pd.DataFrame({
    'id': [1, 2, 3],
    'name': ['Alice', 'Bob', 'Carol'],
    'amount': [100.0, 200.0, 150.0],
})

write_deltalake('/tmp/sample_delta_table', df)
```

## Iceberg format creation

```python
  from pyiceberg.catalog import load_catalog
  from pyiceberg.schema import Schema
  from pyiceberg.types import NestedField, LongType, StringType

  catalog = load_catalog("local", **{"type": "sql", "uri": "sqlite:////tmp/iceberg.db", "warehouse": "/tmp/iceberg_warehouse"})

  catalog.create_namespace("ns")

  schema = Schema(
      NestedField(1, "id", LongType(), required=False),
      NestedField(2, "name", StringType(), required=False),
  )

  table = catalog.create_table("ns.iceberg_test_table", schema=schema)
  print(table.metadata_location)
```

## External catalog fixtures (AWS Glue and Iceberg REST)

The tests that create Iceberg tables from an AWS Glue catalog or an Iceberg REST catalog (`TestInt_IcebergTables_WithAdditionalDependencies`, `TestAcc_IcebergTableFromAwsGlue_*`, `TestAcc_IcebergTableFromRest_*`) cannot create their dependencies dynamically.
Snowflake generates the IAM user and external ID for each catalog integration and external volume, and the trust policy of the IAM role must be updated with them.
That is why these objects are created once, outside the test workflow, and reused by name. The tests only read the shared catalog table and create their own tables under random names, so parallel runs are safe.

Each test is skipped when the variables below are not set (`testenvs.GetOrSkipTest`).

| Environment variable | Meaning |
|---|---|
| `TEST_SF_TF_ICEBERG_EXTERNAL_VOLUME` | Name of the external volume that points at the S3 location used by the catalog table. |
| `TEST_SF_TF_ICEBERG_AWS_GLUE_CATALOG_INTEGRATION` | Name of a `CATALOG_SOURCE = GLUE` catalog integration for the Glue catalog. |
| `TEST_SF_TF_ICEBERG_REST_CATALOG_INTEGRATION` | Name of a `CATALOG_SOURCE = ICEBERG_REST` catalog integration for the REST catalog (for example the AWS Glue Iceberg REST endpoint). |
| `TEST_SF_TF_ICEBERG_CATALOG_TABLE_NAME` | Name of an existing Iceberg table in the catalog (`TEST`). |
| `TEST_SF_TF_ICEBERG_CATALOG_NAMESPACE` | Namespace (Glue database) that contains the table (`glue_iceberg_schema`). |

Set up, once per test account:

1. In AWS, create an S3 bucket location, a Glue database (the namespace) with an Iceberg table (the catalog table), and an IAM role with access to both S3 and Glue.
2. In Snowflake, create the external volume, the Glue catalog integration and the REST catalog integration with `ACCOUNTADMIN`.
3. Run `DESCRIBE EXTERNAL VOLUME` and `DESCRIBE CATALOG INTEGRATION` and add the returned IAM user ARN and external ID to the trust policy of the IAM role.
4. Verify the setup by creating an Iceberg table from the catalog table by hand, then drop it.
5. Store the object names in the variables above (in CI they are repository secrets, see `.github/workflows/snowflake-test-job.yml`; locally put them in `test.env`).

Do not name these objects with the test suffix, and set the env vars to the names exactly as stored in Snowflake (unquoted identifiers are stored upper-cased; the sweepers protect both the given and the upper-cased form). The sweepers drop external volumes and catalog integrations by suffix and age, so the fixture names are listed in `protectedNames` in `pkg/sdk/sweepers_test.go`.
