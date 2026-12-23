package model

import (
	tfconfig "github.com/hashicorp/terraform-plugin-testing/config"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/collections"
)

func (p *PostgresMirrorModel) WithPostgresTables(tables ...string) *PostgresMirrorModel {
	p.PostgresTables = postgresMirrorNameSet(tables)
	return p
}

func (p *PostgresMirrorModel) WithPostgresSchemas(schemas ...string) *PostgresMirrorModel {
	p.PostgresSchemas = postgresMirrorNameSet(schemas)
	return p
}

func postgresMirrorNameSet(names []string) tfconfig.Variable {
	return tfconfig.SetVariable(collections.Map(names, func(name string) tfconfig.Variable { return tfconfig.StringVariable(name) })...)
}
