package resourceassert

import (
	"fmt"
	"strconv"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"
)

// ExpectedTableColumn describes the fields of a single `column` block to assert on.
// An empty DefaultExpression means that the column has no `default` block.
type ExpectedTableColumn struct {
	Name string
	Type string
	// Comment is not asserted when it is empty.
	Comment string
	// NotNull is asserted always, so false means that the column is nullable.
	NotNull           bool
	DefaultExpression string
	// MaskingPolicy is nil when the column has no `masking_policy` block.
	MaskingPolicy      *sdk.SchemaObjectIdentifier
	MaskingPolicyUsing []string
	// ProjectionPolicy is nil when the column has no `projection_policy` block.
	ProjectionPolicy *sdk.SchemaObjectIdentifier
	// Virtual is the expression of a virtual column. An empty value means that the column is not asserted to be virtual.
	Virtual string
	// Identity is nil when the column has no `identity` block.
	Identity *ExpectedTableColumnIdentity
}

// ExpectedTableColumnIdentity describes the `identity` block of a column.
type ExpectedTableColumnIdentity struct {
	StartNum int
	StepNum  int
	// Order is nil when it was not configured: Snowflake reports ORDER or NOORDER either way, so only its presence is asserted.
	Order *bool
}

// HasColumns asserts all the columns, in the order of the configuration.
func (t *TableResourceAssert) HasColumns(columns ...ExpectedTableColumn) *TableResourceAssert {
	t.CollectionLength("column", len(columns))
	for index, column := range columns {
		prefix := fmt.Sprintf("column.%d.", index)
		t.ValueSet(prefix+"name", column.Name)
		t.ValueSet(prefix+"type", column.Type)
		t.ValueSet(prefix+"not_null", strconv.FormatBool(column.NotNull))

		if column.Comment != "" {
			t.ValueSet(prefix+"comment", column.Comment)
		}

		if column.DefaultExpression != "" {
			t.CollectionLength(prefix+"default", 1)
			t.ValueSet(prefix+"default.0.expression", column.DefaultExpression)
		} else {
			t.CollectionLength(prefix+"default", 0)
		}

		if column.Virtual != "" {
			t.ValueSet(prefix+"as", column.Virtual)
		}

		if column.Identity != nil {
			t.CollectionLength(prefix+"identity", 1)
			t.ValueSet(prefix+"identity.0.start_num", strconv.Itoa(column.Identity.StartNum))
			t.ValueSet(prefix+"identity.0.step_num", strconv.Itoa(column.Identity.StepNum))
			if column.Identity.Order != nil {
				t.ValueSet(prefix+"identity.0.order", strconv.FormatBool(*column.Identity.Order))
			} else {
				t.ValuePresent(prefix + "identity.0.order")
			}
		} else {
			t.CollectionLength(prefix+"identity", 0)
		}

		if column.MaskingPolicy != nil {
			t.CollectionLength(prefix+"masking_policy", 1)
			t.ValueSet(prefix+"masking_policy.0.policy_name", column.MaskingPolicy.FullyQualifiedName())
			t.CollectionLength(prefix+"masking_policy.0.using", len(column.MaskingPolicyUsing))
			for using, columnName := range column.MaskingPolicyUsing {
				t.ValueSet(fmt.Sprintf("%smasking_policy.0.using.%d", prefix, using), columnName)
			}
		} else {
			t.CollectionLength(prefix+"masking_policy", 0)
		}

		if column.ProjectionPolicy != nil {
			t.CollectionLength(prefix+"projection_policy", 1)
			t.ValueSet(prefix+"projection_policy.0.policy_name", column.ProjectionPolicy.FullyQualifiedName())
		} else {
			t.CollectionLength(prefix+"projection_policy", 0)
		}
	}
	return t
}

func (t *TableResourceAssert) HasRowAccessPolicy(rowAccessPolicy sdk.SchemaObjectIdentifier, on ...string) *TableResourceAssert {
	t.ValueSet("row_access_policy.0.policy_name", rowAccessPolicy.FullyQualifiedName())
	t.CollectionLength("row_access_policy.0.on", len(on))
	for _, column := range on {
		t.SetContainsElem("row_access_policy.0.on", column)
	}
	return t
}

func (t *TableResourceAssert) HasAggregationPolicy(aggregationPolicy sdk.SchemaObjectIdentifier, entityKey ...string) *TableResourceAssert {
	t.ValueSet("aggregation_policy.0.policy_name", aggregationPolicy.FullyQualifiedName())
	t.CollectionLength("aggregation_policy.0.entity_key", len(entityKey))
	for _, key := range entityKey {
		t.SetContainsElem("aggregation_policy.0.entity_key", key)
	}
	return t
}

func (t *TableResourceAssert) HasJoinPolicy(joinPolicy sdk.SchemaObjectIdentifier, allowedJoinKeys ...string) *TableResourceAssert {
	t.ValueSet("join_policy.0.policy_name", joinPolicy.FullyQualifiedName())
	t.CollectionLength("join_policy.0.allowed_join_keys", len(allowedJoinKeys))
	for _, key := range allowedJoinKeys {
		t.SetContainsElem("join_policy.0.allowed_join_keys", key)
	}
	return t
}

func (t *TableResourceAssert) HasNoRowAccessPolicy() *TableResourceAssert {
	t.ValueNotSet("row_access_policy.#")
	return t
}

func (t *TableResourceAssert) HasNoAggregationPolicy() *TableResourceAssert {
	t.ValueNotSet("aggregation_policy.#")
	return t
}

func (t *TableResourceAssert) HasNoJoinPolicy() *TableResourceAssert {
	t.ValueNotSet("join_policy.#")
	return t
}

// ExpectedTableConstraint describes an element of `primary_key_constraint`, `unique_constraint`, or
// `foreign_key_constraint`. An empty Name is an unnamed constraint, and an empty Rely is "default".
type ExpectedTableConstraint struct {
	Name    string
	Columns []string
	Rely    string
	Comment string
	// ReferencedTable and ReferencedColumns are the references of a foreign key.
	ReferencedTable   *sdk.SchemaObjectIdentifier
	ReferencedColumns []string
}

// HasPrimaryKeyConstraint asserts the `primary_key_constraint` block.
func (t *TableResourceAssert) HasPrimaryKeyConstraint(constraint ExpectedTableConstraint) *TableResourceAssert {
	return t.hasConstraints("primary_key_constraint", constraint)
}

// HasUniqueConstraints asserts all the `unique_constraint` blocks, in the order of the configuration.
func (t *TableResourceAssert) HasUniqueConstraints(constraints ...ExpectedTableConstraint) *TableResourceAssert {
	return t.hasConstraints("unique_constraint", constraints...)
}

// HasForeignKeyConstraints asserts all the `foreign_key_constraint` blocks, in the order of the configuration.
func (t *TableResourceAssert) HasForeignKeyConstraints(constraints ...ExpectedTableConstraint) *TableResourceAssert {
	return t.hasConstraints("foreign_key_constraint", constraints...)
}

func (t *TableResourceAssert) hasConstraints(key string, constraints ...ExpectedTableConstraint) *TableResourceAssert {
	t.CollectionLength(key, len(constraints))
	for index, constraint := range constraints {
		prefix := fmt.Sprintf("%s.%d.", key, index)
		t.ValueSet(prefix+"name", constraint.Name)
		t.CollectionLength(prefix+"columns", len(constraint.Columns))
		for i, column := range constraint.Columns {
			t.ValueSet(fmt.Sprintf("%scolumns.%d", prefix, i), column)
		}
		rely := constraint.Rely
		if rely == "" {
			rely = "default"
		}
		t.ValueSet(prefix+"rely", rely)
		t.ValueSet(prefix+"comment", constraint.Comment)
		if constraint.ReferencedTable != nil {
			t.ValueSet(prefix+"table_name", constraint.ReferencedTable.FullyQualifiedName())
			t.CollectionLength(prefix+"ref_columns", len(constraint.ReferencedColumns))
			for i, column := range constraint.ReferencedColumns {
				t.ValueSet(fmt.Sprintf("%sref_columns.%d", prefix, i), column)
			}
		}
	}
	return t
}
