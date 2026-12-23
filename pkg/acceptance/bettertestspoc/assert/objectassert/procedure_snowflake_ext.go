package objectassert

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk/datatypes"
)

func (p *ProcedureAssert) HasExternalAccessIntegrationsInAnyOrder(expected ...sdk.AccountObjectIdentifier) *ProcedureAssert {
	p.AddAssertion(func(t *testing.T, o *sdk.Procedure) error {
		t.Helper()
		if !assert.ElementsMatch(t, expected, o.ExternalAccessIntegrations) {
			return fmt.Errorf("expected external access integrations (in any order): %v; got: %v", expected, o.ExternalAccessIntegrations)
		}
		return nil
	})
	return p
}

func (p *ProcedureAssert) HasArguments(expected ...sdk.ShowArgument) *ProcedureAssert {
	p.AddAssertion(func(t *testing.T, o *sdk.Procedure) error {
		t.Helper()
		if len(o.Arguments) != len(expected) {
			return fmt.Errorf("expected %d arguments; got: %d", len(expected), len(o.Arguments))
		}
		for i, e := range expected {
			a := o.Arguments[i]
			if !datatypes.AreTheSame(e.DataType, a.DataType) {
				return fmt.Errorf("expected argument %d data type: %v; got: %v", i, e.DataType, a.DataType)
			}
			switch {
			case e.Mode == nil && a.Mode != nil:
				return fmt.Errorf("expected argument %d to have no mode; got: %v", i, *a.Mode)
			case e.Mode != nil && a.Mode == nil:
				return fmt.Errorf("expected argument %d mode: %v; got none", i, *e.Mode)
			case e.Mode != nil && *e.Mode != *a.Mode:
				return fmt.Errorf("expected argument %d mode: %v; got: %v", i, *e.Mode, *a.Mode)
			}
		}
		return nil
	})
	return p
}

func (p *ProcedureAssert) HasNoArguments() *ProcedureAssert {
	p.AddAssertion(func(t *testing.T, o *sdk.Procedure) error {
		t.Helper()
		if len(o.Arguments) > 0 {
			return fmt.Errorf("expected arguments to be empty; got: %v", o.Arguments)
		}
		return nil
	})
	return p
}
