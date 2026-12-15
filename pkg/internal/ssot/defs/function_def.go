package defs

import "github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/ssot"

// ReturnResultsBehavior is the volatility of a function.
var ReturnResultsBehavior = ssot.NewEnum("ReturnResultsBehavior", "ReturnResultsBehaviors", "VOLATILE", "IMMUTABLE")
