package testint

import (
	"testing"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"
	"github.com/stretchr/testify/require"
)

type intTestMissingCase[ID sdk.ObjectIdentifierConstraint] struct {
	intTestCaseName
	call    func(t *testing.T, id ID) error
	wantErr error
}

func newIntTestMissingCase[
	ID sdk.ObjectIdentifierConstraint,
	Call intTestMissingCall,
	Operation intTestCaller[ID, Call],
](
	key intTestCaseKey[*intTestMissingCase[ID]],
	operation func(t *testing.T) Operation,
	call Call,
) *intTestMissingCase[ID] {
	return &intTestMissingCase[ID]{
		intTestCaseName: intTestCaseName(key),
		call: func(t *testing.T, id ID) error {
			t.Helper()

			return operation(t).call(t, call, id)
		},
		wantErr: call.missingErr(),
	}
}

//nolint:thelper // A sub-test body reports its own lines, so it is not a helper.
func (c *intTestMissingCase[ID]) Run(t *testing.T) {
	err := c.call(t, missingIntTestID[ID]())

	if c.wantErr == nil {
		require.NoError(t, err)
	} else {
		require.ErrorIs(t, err, c.wantErr)
	}
}
