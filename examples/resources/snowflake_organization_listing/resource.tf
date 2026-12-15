# basic resource with inlined manifest
resource "snowflake_organization_listing" "basic_inlined" {
  name = "ORGANIZATION_LISTING"
  manifest {
    from_string = <<-EOT
title: title
subtitle: subtitle
description: description
organization_profile: INTERNAL
organization_targets:
  access:
  - all_internal_accounts: true
locations:
  access_regions:
  - name: PUBLIC.AWS_US_WEST_2
EOT
  }
}

# basic resource with manifest in a stage
resource "snowflake_organization_listing" "basic_staged" {
  name = "ORGANIZATION_LISTING"
  manifest {
    from_stage {
      stage = snowflake_stage.test_stage.fully_qualified_name
    }
  }
}

# complete resource with inlined manifest
resource "snowflake_organization_listing" "complete_inlined" {
  name = "ORGANIZATION_LISTING"
  manifest {
    from_string = <<-EOT
title: title
subtitle: subtitle
description: description
organization_profile: INTERNAL
organization_targets:
  access:
  - all_internal_accounts: true
locations:
  access_regions:
  - name: PUBLIC.AWS_US_WEST_2
EOT
  }

  share = snowflake_share.test_share.fully_qualified_name
  # or
  application_package = "test_application_package"

  publish = true
}

# complete resource with manifest in a stage
resource "snowflake_organization_listing" "complete_staged" {
  name = "ORGANIZATION_LISTING"
  manifest {
    from_stage {
      stage           = snowflake_stage.test_stage.fully_qualified_name
      location        = "path/to/manifest"
      version_name    = "v1.0.0"
      version_comment = "Initial version of the manifest"
    }
  }

  share = snowflake_share.test_share.fully_qualified_name
  # or
  application_package = "test_application_package"

  publish = true
}
