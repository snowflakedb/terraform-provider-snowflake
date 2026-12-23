package ssot

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func Test_DefaultResourceExtHooks_options(t *testing.T) {
	hooks := DefaultResourceExtHooks(
		WithBeforeCreate(Generated()),
		WithFqnSet(Omitted()),
	)

	require.Equal(t, Generated(), hooks.BeforeCreate)
	require.Equal(t, Omitted(), hooks.FqnSet)
	require.Equal(t, ExtCall(), hooks.ParseId)
	require.Equal(t, Omitted(), hooks.DropSafelyInSdk)
	require.Equal(t, Generated(), DefaultResourceExtHooks(WithDropSafelyInSdk(Generated())).DropSafelyInSdk)
	require.Equal(t, Omitted(), hooks.StateUpgraders)
	require.Equal(t, Generated(), DefaultResourceExtHooks(WithStateUpgraders(Generated())).StateUpgraders)
	require.Equal(t, Omitted(), hooks.AfterCreate)
	require.Equal(t, Omitted(), hooks.AfterAlter)
	require.Equal(t, Omitted(), hooks.AfterShowById)
	require.Equal(t, Omitted(), hooks.AfterSetConfigFields)
	require.Equal(t, Omitted(), hooks.AfterSetFieldsNotSetByRead)
	require.Equal(t, Omitted(), hooks.AfterHandleExternalChanges)
	require.Equal(t, ExtCall(), hooks.CustomizeDiff)
	require.Equal(t, Generated(), DefaultResourceExtHooks(WithCustomizeDiff(Generated())).CustomizeDiff)
}

func Test_DefaultResourceExtHooks_afterHooks(t *testing.T) {
	hooks := DefaultResourceExtHooks(
		WithAfterCreate(ExtCall()),
		WithAfterAlter(ExtCall()),
		WithAfterShowById(ExtCall()),
		WithAfterSetConfigFields(ExtCall()),
	)

	require.Equal(t, ExtCall(), hooks.AfterCreate)
	require.Equal(t, ExtCall(), hooks.AfterAlter)
	require.Equal(t, ExtCall(), hooks.AfterShowById)
	require.Equal(t, ExtCall(), hooks.AfterSetConfigFields)
}

func Test_DefaultResourceExtHooks_outputSetDefaults(t *testing.T) {
	hooks := DefaultResourceExtHooks()
	require.Equal(t, Generated(), hooks.ShowOutputSet)
	require.Equal(t, Generated(), hooks.DescribeOutputSet)
	require.Equal(t, Generated(), hooks.FqnSet)

	t.Run("show output is omitted without a show output schema", func(t *testing.T) {
		hooks := DefaultResourceExtHooks(WithShowOutputSchema(Omitted()))
		require.Equal(t, Omitted(), hooks.ShowOutputSet)
		require.Equal(t, Generated(), hooks.DescribeOutputSet)
	})

	t.Run("describe output is omitted without the describe step", func(t *testing.T) {
		require.Equal(t, Omitted(), DefaultResourceExtHooks(WithDescribeInSdk(Omitted())).DescribeOutputSet)
	})

	t.Run("describe output is omitted without its schema", func(t *testing.T) {
		require.Equal(t, Omitted(), DefaultResourceExtHooks(WithDescribeOutputSchema(Omitted())).DescribeOutputSet)
	})

	t.Run("a hand-written set describe output keeps the generated set", func(t *testing.T) {
		require.Equal(t, Generated(), DefaultResourceExtHooks(WithSetDescribeOutput(ExtCall())).DescribeOutputSet)
	})

	t.Run("a custom describe schema keeps the generated set", func(t *testing.T) {
		require.Equal(t, Generated(), DefaultResourceExtHooks(WithDescribeOutputSchema(ExtCall())).DescribeOutputSet)
	})

	t.Run("explicit ext call stays", func(t *testing.T) {
		hooks := DefaultResourceExtHooks(
			WithShowOutputSchema(Omitted()),
			WithShowOutputSet(ExtCall()),
			WithDescribeInSdk(Omitted()),
			WithDescribeOutputSet(ExtCall()),
		)
		require.Equal(t, ExtCall(), hooks.ShowOutputSet)
		require.Equal(t, ExtCall(), hooks.DescribeOutputSet)
	})
}

func Test_DefaultResourceExtHooks_constructor(t *testing.T) {
	t.Run("default is ext call and leaves delete as it is", func(t *testing.T) {
		hooks := DefaultResourceExtHooks()
		require.Equal(t, ExtCall(), hooks.Constructor)
		require.Equal(t, Omitted(), hooks.DropSafelyInSdk)
	})

	t.Run("an explicit delete setting stays without a generated constructor", func(t *testing.T) {
		require.Equal(t, ExtCall(), DefaultResourceExtHooks(WithDropSafelyInSdk(ExtCall())).DropSafelyInSdk)
		require.Equal(t, Generated(), DefaultResourceExtHooks(WithDropSafelyInSdk(Generated())).DropSafelyInSdk)
	})

	t.Run("generated constructor", func(t *testing.T) {
		hooks := DefaultResourceExtHooks(WithConstructor(Generated()))
		require.Equal(t, Generated(), hooks.Constructor)
		require.Equal(t, Generated(), hooks.DropSafelyInSdk)
	})

	t.Run("generated constructor overrides an explicit delete setting", func(t *testing.T) {
		for name, hook := range map[string]ResourceHook{"ext call": ExtCall(), "omitted": Omitted()} {
			t.Run(name, func(t *testing.T) {
				hooks := DefaultResourceExtHooks(WithDropSafelyInSdk(hook), WithConstructor(Generated()))
				require.Equal(t, Generated(), hooks.DropSafelyInSdk)
			})
		}
	})
}

func Test_Object_Hooks_alterUnset(t *testing.T) {
	comment := Attribute{Name: "comment", Type: AttrString}
	withSet := Object{Alter: AlterSpec{Clauses: []AlterClause{AlterSet(&comment)}}}
	withUnset := Object{Alter: AlterSpec{Clauses: []AlterClause{AlterSet(&comment), AlterUnset(&comment)}}}

	t.Run("omitted without an UNSET block", func(t *testing.T) {
		require.Equal(t, Omitted(), withSet.Hooks().AlterUnsetInSdk)
	})

	t.Run("ext call with an UNSET block", func(t *testing.T) {
		require.Equal(t, ExtCall(), withUnset.Hooks().AlterUnsetInSdk)
	})

	t.Run("explicit ext call stays without an UNSET block", func(t *testing.T) {
		obj := withSet
		obj.ResourceHooks = []ResourceHookOption{WithAlterUnsetInSdk(ExtCall())}
		require.Equal(t, ExtCall(), obj.Hooks().AlterUnsetInSdk)
	})

	t.Run("explicit generated stays without an UNSET block", func(t *testing.T) {
		obj := withSet
		obj.ResourceHooks = []ResourceHookOption{WithAlterUnsetInSdk(Generated())}
		require.Equal(t, Generated(), obj.Hooks().AlterUnsetInSdk)
	})
}

func Test_DefaultResourceExtHooks_afterSetFieldsNotSetByRead(t *testing.T) {
	hooks := DefaultResourceExtHooks(WithSetFieldsNotSetByRead(Generated()), WithAfterSetFieldsNotSetByRead(ExtCall()))
	require.Equal(t, ExtCall(), hooks.AfterSetFieldsNotSetByRead)

	require.Panics(t, func() {
		DefaultResourceExtHooks(WithAfterSetFieldsNotSetByRead(ExtCall()))
	})
}

func Test_DefaultResourceExtHooks_afterHandleExternalChanges(t *testing.T) {
	hooks := DefaultResourceExtHooks(WithHandleExternalChanges(Generated()), WithAfterHandleExternalChanges(ExtCall()))
	require.Equal(t, ExtCall(), hooks.AfterHandleExternalChanges)

	require.Panics(t, func() {
		DefaultResourceExtHooks(WithAfterHandleExternalChanges(ExtCall()))
	})
}

func Test_DefaultResourceExtHooks_afterHandleExternalChangesInDescribe(t *testing.T) {
	require.Equal(t, Omitted(), DefaultResourceExtHooks().AfterHandleExternalChangesInDescribe)

	hooks := DefaultResourceExtHooks(WithHandleExternalChangesInDescribe(Generated()), WithAfterHandleExternalChangesInDescribe(ExtCall()))
	require.Equal(t, ExtCall(), hooks.AfterHandleExternalChangesInDescribe)

	require.Panics(t, func() {
		DefaultResourceExtHooks(WithAfterHandleExternalChangesInDescribe(ExtCall()))
	})
}
