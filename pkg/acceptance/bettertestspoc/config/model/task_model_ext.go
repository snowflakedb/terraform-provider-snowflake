package model

import (
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/bettertestspoc/config"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/provider/resources"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"
	tfconfig "github.com/hashicorp/terraform-plugin-testing/config"
)

func TaskWithId(resourceName string, id sdk.SchemaObjectIdentifier, started bool, sqlStatement string) *TaskModel {
	t := &TaskModel{ResourceModelMeta: config.Meta(resourceName, resources.Task)}
	t.WithDatabase(id.DatabaseName())
	t.WithSchema(id.SchemaName())
	t.WithName(id.Name())
	t.WithStarted(started)
	t.WithSqlStatement(sqlStatement)
	return t
}

func (t *TaskModel) WithScheduleMinutes(minutes int) *TaskModel {
	t.Schedule = tfconfig.MapVariable(map[string]tfconfig.Variable{
		"minutes": tfconfig.IntegerVariable(minutes),
	})
	return t
}

func (t *TaskModel) WithScheduleCron(cron string) *TaskModel {
	t.Schedule = tfconfig.MapVariable(map[string]tfconfig.Variable{
		"using_cron": tfconfig.StringVariable(cron),
	})
	return t
}

func (t *TaskModel) WithScheduleSeconds(seconds int) *TaskModel {
	t.Schedule = tfconfig.MapVariable(map[string]tfconfig.Variable{
		"seconds": tfconfig.IntegerVariable(seconds),
	})
	return t
}

func (t *TaskModel) WithScheduleHours(hours int) *TaskModel {
	t.Schedule = tfconfig.MapVariable(map[string]tfconfig.Variable{
		"hours": tfconfig.IntegerVariable(hours),
	})
	return t
}

func (t *TaskModel) WithEmptySchedule() *TaskModel {
	return t.WithScheduleValue(
		tfconfig.ObjectVariable(map[string]tfconfig.Variable{}),
	)
}

func (t *TaskModel) WithMultipleSchedules() *TaskModel {
	return t.WithScheduleValue(
		tfconfig.ObjectVariable(map[string]tfconfig.Variable{
			"hours":      tfconfig.IntegerVariable(1),
			"minutes":    tfconfig.IntegerVariable(1),
			"seconds":    tfconfig.IntegerVariable(1),
			"using_cron": tfconfig.StringVariable("*/5 * * * * UTC"),
		}),
	)
}

func (t *TaskModel) WithTargetCompletionIntervalSeconds(seconds int) *TaskModel {
	return t.WithTargetCompletionIntervalValue(
		tfconfig.ObjectVariable(map[string]tfconfig.Variable{
			"seconds": tfconfig.IntegerVariable(seconds),
		}),
	)
}

func (t *TaskModel) WithTargetCompletionIntervalMinutes(minutes int) *TaskModel {
	return t.WithTargetCompletionIntervalValue(
		tfconfig.ObjectVariable(map[string]tfconfig.Variable{
			"minutes": tfconfig.IntegerVariable(minutes),
		}),
	)
}

func (t *TaskModel) WithTargetCompletionIntervalHours(hours int) *TaskModel {
	return t.WithTargetCompletionIntervalValue(
		tfconfig.ObjectVariable(map[string]tfconfig.Variable{
			"hours": tfconfig.IntegerVariable(hours),
		}),
	)
}

func (t *TaskModel) WithEmptyTargetCompletionInterval() *TaskModel {
	return t.WithTargetCompletionIntervalValue(
		tfconfig.ObjectVariable(map[string]tfconfig.Variable{}),
	)
}

func (t *TaskModel) WithMultipleTargetCompletionIntervalValue() *TaskModel {
	return t.WithTargetCompletionIntervalValue(
		tfconfig.ObjectVariable(map[string]tfconfig.Variable{
			"hours":   tfconfig.IntegerVariable(1),
			"minutes": tfconfig.IntegerVariable(1),
			"seconds": tfconfig.IntegerVariable(1),
		}),
	)
}
