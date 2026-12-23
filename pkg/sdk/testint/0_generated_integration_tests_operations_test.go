package testint

import (
	"context"
	"fmt"
	"testing"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/helpers"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"
	"github.com/stretchr/testify/require"
)

func newIntTestID[ID sdk.ObjectIdentifierConstraint]() ID {
	var id any
	switch any(*new(ID)).(type) {
	case sdk.AccountObjectIdentifier:
		id = testClientHelper().Ids.RandomAccountObjectIdentifier()
	case sdk.DatabaseObjectIdentifier:
		id = testClientHelper().Ids.RandomDatabaseObjectIdentifier()
	case sdk.SchemaObjectIdentifier:
		id = testClientHelper().Ids.RandomSchemaObjectIdentifier()
	default:
		panic(fmt.Sprintf("integration tests cannot create a random %T", *new(ID)))
	}
	return id.(ID)
}

func newIntTestIDWithPrefix[ID sdk.ObjectIdentifierConstraint](prefix string) ID {
	var id any
	switch any(*new(ID)).(type) {
	case sdk.AccountObjectIdentifier:
		id = testClientHelper().Ids.RandomAccountObjectIdentifierWithPrefix(prefix)
	case sdk.DatabaseObjectIdentifier:
		id = testClientHelper().Ids.RandomDatabaseObjectIdentifierWithPrefix(prefix)
	case sdk.SchemaObjectIdentifier:
		id = testClientHelper().Ids.RandomSchemaObjectIdentifierWithPrefix(prefix)
	default:
		panic(fmt.Sprintf("integration tests cannot create a random %T with a prefix", *new(ID)))
	}
	return id.(ID)
}

func missingIntTestID[ID sdk.ObjectIdentifierConstraint]() ID {
	var id any
	switch any(*new(ID)).(type) {
	case sdk.AccountObjectIdentifier:
		id = NonExistingAccountObjectIdentifier
	case sdk.DatabaseObjectIdentifier:
		id = NonExistingDatabaseObjectIdentifier
	case sdk.SchemaObjectIdentifier:
		id = NonExistingSchemaObjectIdentifier
	default:
		panic(fmt.Sprintf("integration tests have no missing %T", *new(ID)))
	}
	return id.(ID)
}

type intTestCreator[Request any] interface {
	withSDK(t *testing.T, req Request)
}

type intTestHelperOperation[ID sdk.ObjectIdentifierConstraint] interface {
	createBasic(t *testing.T, id ID) ID
	dropSafelyOnCleanup(t *testing.T, id ID)
}

type intTestHelperCreator[ID sdk.ObjectIdentifierConstraint, Request any] interface {
	create(t *testing.T, req Request) ID
}

type intTestAlterer[ID sdk.ObjectIdentifierConstraint, Set, Unset any] interface {
	set(t *testing.T, id ID, set *Set)
	unset(t *testing.T, id ID, unset *Unset)
	showParameters(t *testing.T, id ID, names []string) []*sdk.Parameter
	requireParametersRestored(t *testing.T, id ID, names []string, created []*sdk.Parameter)
}

type intTestRenamer[ID sdk.ObjectIdentifierConstraint] interface {
	rename(t *testing.T, id ID, newID ID)
}

type intTestLister[ID sdk.ObjectIdentifierConstraint] interface {
	ids(t *testing.T, filter intTestShowFilter) []ID
}

type intTestCaller[ID sdk.ObjectIdentifierConstraint, Call any] interface {
	call(t *testing.T, call Call, id ID) error
}

type intTestMissingCall interface {
	missingErr() error
}

// intTestCreate creates an object or a variant with the SDK: the CREATE a create case tests.
type intTestCreate[Request any] struct {
	Create func(ctx context.Context, req Request) error
}

func (o intTestCreate[Request]) withSDK(t *testing.T, req Request) {
	t.Helper()

	require.NoError(t, o.Create(testContext(t), req))
}

// intTestHelper creates the objects a case needs with the helper client, and drops them when the test ends.
type intTestHelper[ID sdk.ObjectIdentifierConstraint, Request any, Object interface{ ID() ID }] struct {
	NewRequest     func(id ID) Request
	Create         func(t *testing.T, req Request) (Object, func())
	DropSafelyFunc func(t *testing.T, id ID) func()
}

func (h intTestHelper[ID, Request, Object]) create(t *testing.T, req Request) ID {
	t.Helper()

	object, cleanup := h.Create(t, req)
	t.Cleanup(cleanup)
	return object.ID()
}

func (h intTestHelper[ID, Request, Object]) createBasic(t *testing.T, id ID) ID {
	t.Helper()

	return h.create(t, h.NewRequest(id))
}

func (h intTestHelper[ID, Request, Object]) dropSafelyOnCleanup(t *testing.T, id ID) {
	t.Helper()

	t.Cleanup(h.DropSafelyFunc(t, id))
}

// intTestAlter alters an object or a variant with SET, UNSET, and RENAME, and shows its parameters to check them.
type intTestAlter[ID sdk.ObjectIdentifierConstraint, Request, Set, Unset any] struct {
	New            func(id ID) Request
	WithSet        func(req Request, set Set) Request
	WithUnset      func(req Request, unset Unset) Request
	WithRenameTo   func(req Request, newID ID) Request
	Alter          func(ctx context.Context, req Request) error
	ShowParameters func(ctx context.Context, id ID) ([]*sdk.Parameter, error)
}

func (a intTestAlter[ID, Request, Set, Unset]) set(t *testing.T, id ID, set *Set) {
	t.Helper()

	require.NoError(t, a.Alter(testContext(t), a.WithSet(a.New(id), *set)))
}

func (a intTestAlter[ID, Request, Set, Unset]) unset(t *testing.T, id ID, unset *Unset) {
	t.Helper()

	require.NoError(t, a.Alter(testContext(t), a.WithUnset(a.New(id), *unset)))
}

func (a intTestAlter[ID, Request, Set, Unset]) rename(t *testing.T, id ID, newID ID) {
	t.Helper()

	require.NoError(t, a.Alter(testContext(t), a.WithRenameTo(a.New(id), newID)))
}

func (a intTestAlter[ID, Request, Set, Unset]) showParameters(t *testing.T, id ID, names []string) []*sdk.Parameter {
	t.Helper()

	if len(names) == 0 {
		return nil
	}
	parameters, err := a.ShowParameters(testContext(t), id)
	require.NoError(t, err)
	return parameters
}

func (a intTestAlter[ID, Request, Set, Unset]) requireParametersRestored(t *testing.T, id ID, names []string, created []*sdk.Parameter) {
	t.Helper()

	after := a.showParameters(t, id, names)
	for _, name := range names {
		expected, actual := helpers.FindParameter(t, created, name), helpers.FindParameter(t, after, name)
		require.Equal(t, expected.Value, actual.Value, "value of %s after UNSET", name)
		require.Equal(t, expected.Level, actual.Level, "level of %s after UNSET", name)
	}
}

// intTestDrop drops an object, with the request or with DropSafely.
type intTestDrop[ID sdk.ObjectIdentifierConstraint, Request any] struct {
	NewRequest   func(id ID) Request
	WithIfExists func(req Request, ifExists bool) Request
	Drop         func(ctx context.Context, req Request) error
	DropSafely   func(ctx context.Context, id ID) error
}

type intTestDropCall string

const (
	intTestDropByRequest intTestDropCall = "DROP"
	intTestDropIfExists  intTestDropCall = "DROP IF EXISTS"
	intTestDropSafely    intTestDropCall = "DropSafely"
)

func (c intTestDropCall) missingErr() error {
	if c == intTestDropByRequest {
		return sdk.ErrObjectNotExistOrAuthorized
	}
	return nil
}

func (d intTestDrop[ID, Request]) call(t *testing.T, call intTestDropCall, id ID) error {
	t.Helper()

	switch call {
	case intTestDropByRequest:
		return d.Drop(testContext(t), d.NewRequest(id))
	case intTestDropIfExists:
		return d.Drop(testContext(t), d.WithIfExists(d.NewRequest(id), true))
	case intTestDropSafely:
		return d.DropSafely(testContext(t), id)
	}
	panic(fmt.Sprintf("integration tests cannot call %q", call))
}

// intTestShow lists objects with SHOW, and shows one by its identifier.
type intTestShow[
	ID sdk.ObjectIdentifierConstraint,
	Request, Row any,
	RowPtr interface {
		*Row
		ID() ID
	},
] struct {
	New            func() Request
	WithLike       func(req Request, like sdk.Like) Request
	WithStartsWith func(req Request, startsWith string) Request
	WithLimit      func(req Request, limit sdk.LimitFrom) Request
	Show           func(ctx context.Context, req Request) ([]Row, error)
	ShowByID       func(ctx context.Context, id ID) (RowPtr, error)
	ShowByIDSafely func(ctx context.Context, id ID) (RowPtr, error)
}

type intTestShowCall string

const (
	intTestShowByID       intTestShowCall = "ShowByID"
	intTestShowByIDSafely intTestShowCall = "ShowByIDSafely"
)

func (c intTestShowCall) missingErr() error {
	return sdk.ErrObjectNotFound
}

func (s intTestShow[ID, Request, Row, RowPtr]) call(t *testing.T, call intTestShowCall, id ID) error {
	t.Helper()

	var err error
	switch call {
	case intTestShowByID:
		_, err = s.ShowByID(testContext(t), id)
	case intTestShowByIDSafely:
		_, err = s.ShowByIDSafely(testContext(t), id)
	default:
		panic(fmt.Sprintf("integration tests cannot call %q", call))
	}
	return err
}

type intTestShowFilter struct {
	Like       string
	StartsWith string
	Limit      int
}

func (s intTestShow[ID, Request, Row, RowPtr]) ids(t *testing.T, filter intTestShowFilter) []ID {
	t.Helper()

	req := s.New()
	if filter.Like != "" {
		req = s.WithLike(req, sdk.Like{Pattern: new(filter.Like)})
	}
	if filter.StartsWith != "" {
		req = s.WithStartsWith(req, filter.StartsWith)
	}
	if filter.Limit > 0 {
		req = s.WithLimit(req, sdk.LimitFrom{Rows: new(filter.Limit)})
	}
	rows, err := s.Show(testContext(t), req)
	require.NoError(t, err)
	ids := make([]ID, len(rows))
	for i := range rows {
		ids[i] = RowPtr(&rows[i]).ID()
	}
	return ids
}

// intTestDescribe describes an object.
type intTestDescribe[ID sdk.ObjectIdentifierConstraint, Details any] struct {
	Describe func(ctx context.Context, id ID) (Details, error)
}

type intTestDescribeCall string

const intTestDescribeByID intTestDescribeCall = "DESCRIBE"

func (c intTestDescribeCall) missingErr() error {
	return sdk.ErrObjectNotExistOrAuthorized
}

func (d intTestDescribe[ID, Details]) call(t *testing.T, call intTestDescribeCall, id ID) error {
	t.Helper()

	if call != intTestDescribeByID {
		panic(fmt.Sprintf("integration tests cannot call %q", call))
	}
	_, err := d.Describe(testContext(t), id)
	return err
}
