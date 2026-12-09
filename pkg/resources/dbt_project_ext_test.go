package resources

import (
	"testing"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"
	"github.com/stretchr/testify/require"
)

func Test_toDbtProjectFrom(t *testing.T) {
	id := `"db"."schema"."name"`
	from := func(options map[string][]any) []any {
		block := map[string]any{"stage": []any{}, "git_repository": []any{}, "workspace": []any{}, "dbt_project": []any{}}
		for name, option := range options {
			block[name] = option
		}
		return []any{block}
	}

	for _, tc := range []struct {
		name     string
		from     []any
		expected string
	}{
		{name: "stage", from: from(map[string][]any{"stage": {map[string]any{"id": id, "path": ""}}}), expected: `@"db"."schema"."name"`},
		{name: "stage with a path", from: from(map[string][]any{"stage": {map[string]any{"id": id, "path": "project"}}}), expected: `@"db"."schema"."name"/project`},
		{name: "git repository", from: from(map[string][]any{"git_repository": {map[string]any{"id": id, "path": "branches/main/models"}}}), expected: `@"db"."schema"."name"/branches/main/models`},
		{name: "workspace", from: from(map[string][]any{"workspace": {map[string]any{"id": id, "version": "head", "path": ""}}}), expected: `snow://workspace/"db"."schema"."name"/versions/head/`},
		{name: "workspace with a path", from: from(map[string][]any{"workspace": {map[string]any{"id": id, "version": "version$2", "path": "inner"}}}), expected: `snow://workspace/"db"."schema"."name"/versions/version$2/inner`},
		{name: "dbt project", from: from(map[string][]any{"dbt_project": {map[string]any{"id": id, "version": "live", "path": "models"}}}), expected: `snow://dbt/"db"."schema"."name"/versions/live/models`},
		{name: "identifier without quotes", from: from(map[string][]any{"stage": {map[string]any{"id": "db.schema.name", "path": ""}}}), expected: `@"db"."schema"."name"`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := toDbtProjectFrom(tc.from)
			require.NoError(t, err)
			require.Equal(t, tc.expected, got)
		})
	}

	t.Run("errors", func(t *testing.T) {
		_, err := toDbtProjectFrom(nil)
		require.ErrorContains(t, err, "from has to be set")

		_, err = toDbtProjectFrom([]any{nil})
		require.ErrorContains(t, err, "from has to be set")

		_, err = toDbtProjectFrom(from(nil))
		require.ErrorContains(t, err, "one of stage, git_repository, workspace, or dbt_project has to be set")

		_, err = toDbtProjectFrom(from(map[string][]any{"stage": {map[string]any{"id": "not_an_identifier", "path": ""}}}))
		require.Error(t, err)
	})
}

func Test_dbtProjectFromToState(t *testing.T) {
	id := sdk.NewSchemaObjectIdentifier("db", "schema", "name")
	for _, source := range []sdk.DbtProjectSource{
		sdk.NewDbtProjectStageSource(id, ""),
		sdk.NewDbtProjectStageSource(id, "project"),
		sdk.NewDbtProjectGitRepositorySource(id, "branches/main/models"),
		sdk.NewDbtProjectWorkspaceSource(id, "version$2", "inner"),
		sdk.NewDbtProjectDbtProjectSource(id, "live", ""),
	} {
		t.Run(string(source.Kind)+" "+source.String(), func(t *testing.T) {
			blocks := dbtProjectFromToState(source)

			got, err := dbtProjectSourceFromConfig(blocks)
			require.NoError(t, err)
			require.Equal(t, source, got)

			block := blocks[0].(map[string]any)
			set := 0
			for _, option := range []string{"stage", "git_repository", "workspace", "dbt_project"} {
				if len(block[option].([]any)) > 0 {
					set++
				}
			}
			require.Equal(t, 1, set, "exactly one option is set")
		})
	}
}

func Test_dbtProjectSourceMatches(t *testing.T) {
	id := sdk.NewSchemaObjectIdentifier("db", "schema", "name")
	other := sdk.NewSchemaObjectIdentifier("db", "schema", "other")

	for _, tc := range []struct {
		name       string
		configured sdk.DbtProjectSource
		actual     sdk.DbtProjectSource
		matches    bool
	}{
		{name: "the same stage", configured: sdk.NewDbtProjectStageSource(id, "p"), actual: sdk.NewDbtProjectStageSource(id, "p"), matches: true},
		{name: "another stage", configured: sdk.NewDbtProjectStageSource(id, "p"), actual: sdk.NewDbtProjectStageSource(other, "p")},
		{name: "another path", configured: sdk.NewDbtProjectStageSource(id, "p"), actual: sdk.NewDbtProjectStageSource(id, "q")},
		{name: "another kind", configured: sdk.NewDbtProjectStageSource(id, "p"), actual: sdk.NewDbtProjectGitRepositorySource(id, "p")},
		{name: "head matches the version it resolved", configured: sdk.NewDbtProjectWorkspaceSource(id, "head", ""), actual: sdk.NewDbtProjectWorkspaceSource(id, "version$3", ""), matches: true},
		{name: "head matches the live version", configured: sdk.NewDbtProjectWorkspaceSource(id, "head", ""), actual: sdk.NewDbtProjectWorkspaceSource(id, "live", ""), matches: true},
		{name: "last matches the version it resolved", configured: sdk.NewDbtProjectDbtProjectSource(id, "last", ""), actual: sdk.NewDbtProjectDbtProjectSource(id, "version$1", ""), matches: true},
		{name: "head of another workspace", configured: sdk.NewDbtProjectWorkspaceSource(id, "head", ""), actual: sdk.NewDbtProjectWorkspaceSource(other, "version$3", "")},
		{name: "the same committed version", configured: sdk.NewDbtProjectWorkspaceSource(id, "version$2", ""), actual: sdk.NewDbtProjectWorkspaceSource(id, "version$2", ""), matches: true},
		{name: "another committed version", configured: sdk.NewDbtProjectWorkspaceSource(id, "version$2", ""), actual: sdk.NewDbtProjectWorkspaceSource(id, "version$3", "")},
		{name: "live is not the committed version", configured: sdk.NewDbtProjectWorkspaceSource(id, "live", ""), actual: sdk.NewDbtProjectWorkspaceSource(id, "version$3", "")},
	} {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.matches, dbtProjectSourceMatches(tc.configured, tc.actual))
		})
	}
}
