package resourceshowoutputassert

import (
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/collections"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"
)

func (f *FeaturePolicyDescribeOutputAssert) HasBlockedObjectTypesForCreation(expected ...sdk.FeaturePolicyObjectType) *FeaturePolicyDescribeOutputAssert {
	f.SetContainsExactlyStringValues("blocked_object_types_for_creation", collections.Map(expected, func(v sdk.FeaturePolicyObjectType) string { return string(v) })...)
	return f
}
