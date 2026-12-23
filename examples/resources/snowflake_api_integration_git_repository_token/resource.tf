# basic resource - no authentication secrets (none allowed)
resource "snowflake_api_integration_git_repository_token" "basic" {
  name                              = "git_repository_token_integration"
  no_allowed_authentication_secrets = true
  api_allowed_prefixes              = ["https://github.com/my-org/"]
  enabled                           = true
}

# with specific allowed secrets
resource "snowflake_api_integration_git_repository_token" "with_secrets" {
  name                           = "git_repository_token_integration_secrets"
  allowed_authentication_secrets = ["my_db.my_schema.my_secret"]
  api_allowed_prefixes           = ["https://github.com/my-org/"]
  enabled                        = true
}

# complete resource - all secrets allowed
resource "snowflake_api_integration_git_repository_token" "complete" {
  name                               = "git_repository_token_integration_complete"
  all_allowed_authentication_secrets = true
  api_allowed_prefixes               = ["https://github.com/my-org/"]
  api_blocked_prefixes               = ["https://github.com/my-org/private-repo/"]
  enabled                            = true
  comment                            = "Example Git Repository Token integration"
}

# with Private Link and trusted TLS certificates
resource "snowflake_api_integration_git_repository_token" "private_link" {
  name                               = "git_repository_token_integration_private_link"
  all_allowed_authentication_secrets = true
  api_allowed_prefixes               = ["https://github.example.com/my-org/"]
  enabled                            = true
  use_privatelink_endpoint           = "true"
  tls_trusted_certificates           = ["my_db.my_schema.my_certificate_secret"]
}
