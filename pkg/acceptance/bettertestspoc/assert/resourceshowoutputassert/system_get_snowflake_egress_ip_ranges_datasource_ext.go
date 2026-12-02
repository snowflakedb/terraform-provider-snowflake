package resourceshowoutputassert

import (
	"fmt"
	"net"
	"testing"
	"time"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/assert"
)

const systemGetSnowflakeEgressIpRangesAttributeName = "ip_ranges"

// The egress IP ranges differ between regions and change over time, so they are asserted by format, not by value.

func isIpv4Cidr(value string) error {
	ip, _, err := net.ParseCIDR(value)
	if err != nil {
		return err
	}
	if ip.To4() == nil {
		return fmt.Errorf("%q is not an IPv4 CIDR", value)
	}
	return nil
}

func isRfc3339Timestamp(value string) error {
	_, err := time.Parse(time.RFC3339, value)
	return err
}

// SnowflakeEgressIpRangeAssert asserts a single entry of the ip_ranges list of the snowflake_system_get_snowflake_egress_ip_ranges data source.
type SnowflakeEgressIpRangeAssert struct {
	*assert.ResourceAssert
}

// SystemGetSnowflakeEgressIpRangesDatasourceIpRange creates an assertion for the ip_ranges entry at the given index.
func SystemGetSnowflakeEgressIpRangesDatasourceIpRange(t *testing.T, name string, rowIndex int) *SnowflakeEgressIpRangeAssert {
	t.Helper()

	return &SnowflakeEgressIpRangeAssert{
		ResourceAssert: assert.NewResourceShowOutputAssertAtRowWithPath(name, systemGetSnowflakeEgressIpRangesAttributeName, rowIndex),
	}
}

// SnowflakeEgressIpRangeListAssert asserts the whole ip_ranges list of the snowflake_system_get_snowflake_egress_ip_ranges data source.
type SnowflakeEgressIpRangeListAssert struct {
	*assert.ResourceAssert
}

// SystemGetSnowflakeEgressIpRangesDatasourceIpRanges creates an assertion for the ip_ranges list itself.
func SystemGetSnowflakeEgressIpRangesDatasourceIpRanges(t *testing.T, name string) *SnowflakeEgressIpRangeListAssert {
	t.Helper()

	return &SnowflakeEgressIpRangeListAssert{
		ResourceAssert: assert.NewResourceAssert(name),
	}
}

func (s *SnowflakeEgressIpRangeListAssert) HasIpRangesNotEmpty() *SnowflakeEgressIpRangeListAssert {
	s.CollectionNotEmpty(systemGetSnowflakeEgressIpRangesAttributeName)
	return s
}

func (s *SnowflakeEgressIpRangeAssert) HasIpv4PrefixInCidrFormat() *SnowflakeEgressIpRangeAssert {
	s.ValueSatisfies("ipv4_prefix", isIpv4Cidr)
	return s
}

func (s *SnowflakeEgressIpRangeAssert) HasEffectiveInRfc3339() *SnowflakeEgressIpRangeAssert {
	s.ValueSatisfies("effective", isRfc3339Timestamp)
	return s
}

func (s *SnowflakeEgressIpRangeAssert) HasExpiresInRfc3339() *SnowflakeEgressIpRangeAssert {
	s.ValueSatisfies("expires", isRfc3339Timestamp)
	return s
}

func (s *SnowflakeEgressIpRangeAssert) HasPublishedInRfc3339() *SnowflakeEgressIpRangeAssert {
	s.ValueSatisfies("published", isRfc3339Timestamp)
	return s
}
