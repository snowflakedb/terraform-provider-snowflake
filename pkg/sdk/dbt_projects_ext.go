package sdk

import (
	"fmt"
	"strings"
)

// ParseDbtProjectExternalAccessIntegrations parses the external_access_integrations column of SHOW and DESCRIBE DBT PROJECT,
// which Snowflake returns as a JSON array of quoted names. A project with no integrations reports SQL NULL when it never had
// any and the literal string `null` after the last one was unset. Both mean empty, and the shared parser would turn the
// second into one integration named "null".
//
// TODO [next PRs]: a generic parser for collections that report an empty value as `null`. Extend ParseCommaSeparatedStringArray
// instead of adding another one (see ParseOpenflowRuntimeExternalAccessIntegrations and ParseOpenflowConnectorDefinitionCategories).
func ParseDbtProjectExternalAccessIntegrations(value string) ([]AccountObjectIdentifier, error) {
	switch strings.TrimSpace(value) {
	case "", "null", "[]":
		return nil, nil
	}
	return ParseCommaSeparatedAccountObjectIdentifierArray(value)
}

func (r *CreateDbtProjectRequest) GetName() SchemaObjectIdentifier {
	return r.name
}

// DbtProjectSourceKind is where the files of a dbt project come from: the four kinds of locations that FROM and DEPLOY FROM accept.
type DbtProjectSourceKind string

const (
	DbtProjectSourceKindStage         DbtProjectSourceKind = "STAGE"
	DbtProjectSourceKindGitRepository DbtProjectSourceKind = "GIT_REPOSITORY"
	DbtProjectSourceKindWorkspace     DbtProjectSourceKind = "WORKSPACE"
	DbtProjectSourceKindDbtProject    DbtProjectSourceKind = "DBT_PROJECT"
)

const (
	dbtProjectWorkspaceSourcePrefix  = "snow://workspace/"
	dbtProjectDbtProjectSourcePrefix = "snow://dbt/"
	dbtProjectSourceVersionsSegment  = "versions/"
)

// DbtProjectSource is a parsed source location of a dbt project. The SDK sends and reads it as one string, like the alert schedule.
//
//   - Stage:         @<stage>[/<path>]
//   - GitRepository: @<repository>/<path>, where Path starts with branches/<name>. Snowflake rejects tags and commits, and a
//     branch name with a slash has to be quoted in the path.
//   - Workspace:     snow://workspace/<workspace>/versions/<version>/[<path>]
//   - DbtProject:    snow://dbt/<dbt project>/versions/<version>/[<path>]
//
// Path has no slash at the ends: Snowflake adds a trailing slash to a path and keeps the text as written otherwise, so the
// parsed Path is the same for both. Version is head, last, live, or a committed version like version$2, and it is set for the
// last two kinds only. Snowflake replaces head and last with the version they resolve to, and the identifier is returned as
// it was written, so a name written without quotes is parsed with the case it was written in.
type DbtProjectSource struct {
	Kind    DbtProjectSourceKind
	Id      SchemaObjectIdentifier
	Version string
	Path    string
}

func NewDbtProjectStageSource(id SchemaObjectIdentifier, path string) DbtProjectSource {
	return DbtProjectSource{Kind: DbtProjectSourceKindStage, Id: id, Path: strings.Trim(path, "/")}
}

func NewDbtProjectGitRepositorySource(id SchemaObjectIdentifier, path string) DbtProjectSource {
	return DbtProjectSource{Kind: DbtProjectSourceKindGitRepository, Id: id, Path: strings.Trim(path, "/")}
}

func NewDbtProjectWorkspaceSource(id SchemaObjectIdentifier, version string, path string) DbtProjectSource {
	return DbtProjectSource{Kind: DbtProjectSourceKindWorkspace, Id: id, Version: version, Path: strings.Trim(path, "/")}
}

func NewDbtProjectDbtProjectSource(id SchemaObjectIdentifier, version string, path string) DbtProjectSource {
	return DbtProjectSource{Kind: DbtProjectSourceKindDbtProject, Id: id, Version: version, Path: strings.Trim(path, "/")}
}

// String builds the location for FROM and DEPLOY FROM with the identifier quoted. The path gets no trailing slash.
func (s DbtProjectSource) String() string {
	var location string
	switch s.Kind {
	case DbtProjectSourceKindWorkspace:
		location = fmt.Sprintf("%s%s/%s%s/", dbtProjectWorkspaceSourcePrefix, s.Id.FullyQualifiedName(), dbtProjectSourceVersionsSegment, s.Version)
	case DbtProjectSourceKindDbtProject:
		location = fmt.Sprintf("%s%s/%s%s/", dbtProjectDbtProjectSourcePrefix, s.Id.FullyQualifiedName(), dbtProjectSourceVersionsSegment, s.Version)
	default:
		location = "@" + s.Id.FullyQualifiedName()
		if s.Path != "" {
			location += "/"
		}
	}
	return location + s.Path
}

// ParseDbtProjectSource parses default_version_source_location_uri of SHOW and DESCRIBE DBT PROJECT. Snowflake gives no type
// of the source, so it is taken from the prefix: @ is a stage or a Git repository, snow://workspace/ a workspace, and snow://dbt/
// a dbt project. last_deployed_from separates the first two, because Snowflake fills it with a JSON object after a deployment
// from a Git repository only, also after a deployment from a stage that followed it.
func ParseDbtProjectSource(location string, lastDeployedFrom *string) (DbtProjectSource, error) {
	switch {
	case strings.HasPrefix(location, dbtProjectWorkspaceSourcePrefix):
		return parseDbtProjectVersionedSource(DbtProjectSourceKindWorkspace, location, dbtProjectWorkspaceSourcePrefix)
	case strings.HasPrefix(location, dbtProjectDbtProjectSourcePrefix):
		return parseDbtProjectVersionedSource(DbtProjectSourceKindDbtProject, location, dbtProjectDbtProjectSourcePrefix)
	case strings.HasPrefix(location, "@"):
		identifier, path := splitDbtProjectSourceIdentifier(strings.TrimPrefix(location, "@"))
		id, err := ParseSchemaObjectIdentifier(identifier)
		if err != nil {
			return DbtProjectSource{}, fmt.Errorf("invalid dbt project source %q: %w", location, err)
		}
		if lastDeployedFrom != nil && strings.TrimSpace(*lastDeployedFrom) != "" && strings.TrimSpace(*lastDeployedFrom) != "null" {
			return NewDbtProjectGitRepositorySource(id, path), nil
		}
		return NewDbtProjectStageSource(id, path), nil
	default:
		return DbtProjectSource{}, fmt.Errorf("invalid dbt project source %q: expected a location starting with @, %s, or %s", location, dbtProjectWorkspaceSourcePrefix, dbtProjectDbtProjectSourcePrefix)
	}
}

func parseDbtProjectVersionedSource(kind DbtProjectSourceKind, location string, prefix string) (DbtProjectSource, error) {
	identifier, rest := splitDbtProjectSourceIdentifier(strings.TrimPrefix(location, prefix))
	id, err := ParseSchemaObjectIdentifier(identifier)
	if err != nil {
		return DbtProjectSource{}, fmt.Errorf("invalid dbt project source %q: %w", location, err)
	}
	versionAndPath, ok := strings.CutPrefix(rest, dbtProjectSourceVersionsSegment)
	version, path, _ := strings.Cut(versionAndPath, "/")
	if !ok || version == "" {
		return DbtProjectSource{}, fmt.Errorf("invalid dbt project source %q: expected %s<version> after the name", location, dbtProjectSourceVersionsSegment)
	}
	return DbtProjectSource{Kind: kind, Id: id, Version: version, Path: strings.Trim(path, "/")}, nil
}

// splitDbtProjectSourceIdentifier splits at the first slash outside double quotes, because a quoted name can contain slashes.
func splitDbtProjectSourceIdentifier(value string) (identifier string, path string) {
	inQuotes := false
	for i, r := range value {
		switch {
		case r == '"':
			inQuotes = !inQuotes
		case r == '/' && !inQuotes:
			return value[:i], value[i+1:]
		}
	}
	return value, ""
}

func NewCreateDbtProjectRequestFromSource(name SchemaObjectIdentifier, source DbtProjectSource) *CreateDbtProjectRequest {
	return NewCreateDbtProjectRequest(name, source.String())
}

func NewAlterDeployDbtProjectRequestFromSource(name SchemaObjectIdentifier, source DbtProjectSource) *AlterDeployDbtProjectRequest {
	return NewAlterDeployDbtProjectRequest(name, source.String())
}
