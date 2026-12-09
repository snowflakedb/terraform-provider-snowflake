package objectassert

import (
	"fmt"
	"testing"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"
)

// HasQueueNamed checks the queue with the given name. DESCRIBE returns the queues in an order that is not the one of CREATE, so HasQueuesWith, which matches by position, cannot check their fields.
func (n *NotificationIntegrationInboundMultiQueueDetailsAssert) HasQueueNamed(name string, subAssert *NotificationIntegrationInboundMultiQueueQueueDetailsAssert) *NotificationIntegrationInboundMultiQueueDetailsAssert {
	for _, assertion := range subAssert.GetAssertions() {
		n.AddAssertion(func(t *testing.T, o *sdk.NotificationIntegrationInboundMultiQueueDetails) error {
			t.Helper()
			for i := range o.Queues {
				if o.Queues[i].Name == name {
					if err := assertion(t, &o.Queues[i]); err != nil {
						return fmt.Errorf("queue %s: %w", name, err)
					}
					return nil
				}
			}
			return fmt.Errorf("expected a queue named %s; got: %v", name, o.Queues)
		})
	}
	return n
}
