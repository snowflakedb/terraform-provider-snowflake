data "snowflake_system_get_snowflake_egress_ip_ranges" "current" {}

# Allow HTTPS from Snowflake to a server you host, for example a Git server used by a Snowflake Git repository.
resource "aws_security_group_rule" "allow_snowflake_egress" {
  type              = "ingress"
  security_group_id = var.security_group_id
  from_port         = 443
  to_port           = 443
  protocol          = "tcp"
  cidr_blocks       = [for r in data.snowflake_system_get_snowflake_egress_ip_ranges.current.ip_ranges : r.ipv4_prefix]
}
