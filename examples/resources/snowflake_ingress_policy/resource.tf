## Minimal
resource "snowflake_ingress_policy" "basic" {
  database          = "database_name"
  schema            = "schema_name"
  name              = "ingress_policy_name"
  policy_definition = <<-EOT
    conditions:
      - name: from_corp
        expression: $CLIENT_IP IN ('203.0.113.0/24')
    actions:
      - type: allow request
        when_any:
          - name: from_corp
  EOT
}

## Complete
resource "snowflake_ingress_policy" "complete" {
  database          = "database_name"
  schema            = "schema_name"
  name              = "ingress_policy_name"
  comment           = "My ingress policy"
  policy_definition = <<-EOT
    conditions:
      - name: from_corp
        expression: $CLIENT_IP IN ('203.0.113.0/24')
    actions:
      - type: allow request
        when_any:
          - name: from_corp
  EOT
}
