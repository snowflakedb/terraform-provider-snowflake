package resources

import (
	"context"
	"errors"
	"reflect"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/collections"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/provider"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/schemas"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/schemas/parameterschemas"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk/datatypes"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// procedureJavascriptRecreateWhenLanguageChanged recreates the procedure that was replaced outside of Terraform with one in another language.
var procedureJavascriptRecreateWhenLanguageChanged = RecreateWhenResourceStringFieldChangedExternally("language", "JAVASCRIPT")

// procedureJavascriptParseIdFromConfigExt builds the identifier from the name and the argument data types, because a procedure is identified by both.
func procedureJavascriptParseIdFromConfigExt(d *schema.ResourceData) (sdk.SchemaObjectIdentifierWithArguments, error) {
	arguments, err := parseProcedureArgumentsCommon(d)
	if err != nil {
		return sdk.SchemaObjectIdentifierWithArguments{}, err
	}
	argumentDataTypes := collections.Map(arguments, func(r sdk.ProcedureArgumentRequest) datatypes.DataType { return r.ArgDataType })
	return sdk.NewSchemaObjectIdentifierWithArguments(d.Get("database").(string), d.Get("schema").(string), d.Get("name").(string), argumentDataTypes...), nil
}

// procedureJavascriptNewCreateRequestExt parses the arguments and the returns block, which are not plain values.
// The procedure definition is wrapped in $$ by the SDK request constructor.
func procedureJavascriptNewCreateRequestExt(d *schema.ResourceData, id sdk.SchemaObjectIdentifierWithArguments) (*sdk.CreateJavascriptProcedureRequest, error) {
	arguments, err := parseProcedureArgumentsCommon(d)
	if err != nil {
		return nil, err
	}
	returns, err := procedureJavascriptReturnsRequest(d)
	if err != nil {
		return nil, err
	}
	return sdk.NewCreateJavascriptProcedureRequestDefinitionWrapped(id.SchemaObjectId(), *returns, d.Get("procedure_definition").(string)).
		WithArguments(arguments), nil
}

func procedureJavascriptReturnsRequest(d *schema.ResourceData) (*sdk.ProcedureJavascriptReturnsRequest, error) {
	returns := d.Get("returns").([]any)[0].(map[string]any)
	dataType, err := datatypes.ParseDataType(returns["result_data_type"].(string))
	if err != nil {
		return nil, err
	}
	request := sdk.NewProcedureJavascriptReturnsRequest(dataType)
	// NULL is the Snowflake default, so only not_null is sent.
	if value := returns["not_null"].(string); value != BooleanDefault {
		notNull, err := booleanStringToBool(value)
		if err != nil {
			return nil, err
		}
		request.WithNotNull(notNull)
	}
	return request, nil
}

// procedureJavascriptAfterCreateExt sets the parameters, because CREATE PROCEDURE ignores them (the statement succeeds and they stay unchanged).
func procedureJavascriptAfterCreateExt(ctx context.Context, d *schema.ResourceData, meta any, id sdk.SchemaObjectIdentifierWithArguments) diag.Diagnostics {
	set := sdk.NewProcedureSetRequest()
	if diags := handleProcedureParametersCreate(d, set); len(diags) > 0 {
		return diags
	}
	if reflect.DeepEqual(*set, *sdk.NewProcedureSetRequest()) {
		return nil
	}
	if err := meta.(*provider.Context).Client.Procedures.Alter(ctx, sdk.NewAlterProcedureRequest(id).WithSet(*set)); err != nil {
		return diag.FromErr(err)
	}
	return nil
}

// procedureJavascriptAfterAlterExt runs ALTER PROCEDURE ... EXECUTE AS, which is a statement of its own.
// There is no UNSET for it, so a removed execute_as sets the Snowflake default (OWNER).
func procedureJavascriptAfterAlterExt(ctx context.Context, d *schema.ResourceData, meta any, id sdk.SchemaObjectIdentifierWithArguments) diag.Diagnostics {
	if !d.HasChange("execute_as") {
		return nil
	}
	executeAs := sdk.ExecuteAsOwner
	if v, ok := d.GetOk("execute_as"); ok {
		parsed, err := sdk.ToExecuteAs(v.(string))
		if err != nil {
			return diag.FromErr(err)
		}
		executeAs = parsed
	}
	if err := meta.(*provider.Context).Client.Procedures.Alter(ctx, sdk.NewAlterProcedureRequest(id).WithExecuteAs(executeAs)); err != nil {
		return diag.FromErr(err)
	}
	return nil
}

// procedureJavascriptAfterHandleExternalChangesInDescribeExt reads the attributes that are not output columns of a flat DESCRIBE:
// the arguments and the returns block come from the parsed signature, and the definition from the body.
// All of them are ForceNew, so a difference recreates the procedure.
func procedureJavascriptAfterHandleExternalChangesInDescribeExt(_ context.Context, d *schema.ResourceData, _ any, details *sdk.ProcedureDetails, _ bool) diag.Diagnostics {
	if details == nil {
		return nil
	}
	return diag.FromErr(errors.Join(
		readFunctionOrProcedureArguments(d, details.Signature),
		procedureJavascriptReadReturns(d, details.Returns),
		setOptionalFromStringPtr(d, "procedure_definition", details.Body),
	))
}

// procedureJavascriptReadReturns keeps the configured result data type unless Snowflake reports a definitely different one.
// not_null is kept from the configuration, and read from Snowflake only when the state has no returns block (an import).
func procedureJavascriptReadReturns(d *schema.ResourceData, returns sdk.NormalizedReturns) error {
	item := map[string]any{
		"result_data_type": returns.DataType.ToSqlWithoutUnknowns(),
		"not_null":         BooleanDefault,
	}
	if returns.NotNull {
		item["not_null"] = BooleanTrue
	}
	if current, ok := d.Get("returns").([]any); ok && len(current) > 0 {
		item = current[0].(map[string]any)
		currentDataType, err := datatypes.ParseDataType(item["result_data_type"].(string))
		if err != nil {
			return err
		}
		if datatypes.AreDefinitelyDifferent(currentDataType, returns.DataType) {
			item["result_data_type"] = returns.DataType.ToSqlWithoutUnknowns()
		}
	}
	return d.Set("returns", []map[string]any{item})
}

var procedureJavascriptParametersOutputSchemaExt = schemas.ParametersOutputListSchema(sdk.ObjectTypeProcedure, parameterschemas.ShowProcedureParametersSchema)

func procedureJavascriptParametersOutputSetExt(d *schema.ResourceData, parameters []*sdk.Parameter, meta any) error {
	return d.Set(ParametersAttributeName, []map[string]any{parameterschemas.ProcedureParametersToSchema(parameters, meta.(*provider.Context))})
}

// procedureJavascriptDefaultComment is what Snowflake reports for a procedure without a comment.
// The previous schema defaulted comment to it, while the attribute has no schema default now.
const procedureJavascriptDefaultComment = "user-defined procedure"

// procedureJavascriptStateUpgrader upgrades the state of the resource from the version before the resource was defined with SSOT:
//   - removes show_output, see functionAndProcedureShowOutputStateUpgrader,
//   - moves return_type to the result_data_type of the returns block,
//   - renames procedure_language to language and is_secure to secure,
//   - removes the comment that Snowflake sets by default, so the plan does not try to unset it.
//
// describe_output is computed only, so the next read fills it in.
func procedureJavascriptStateUpgrader(ctx context.Context, rawState map[string]any, meta any) (map[string]any, error) {
	if rawState == nil {
		return rawState, nil
	}
	rawState, err := functionAndProcedureShowOutputStateUpgrader(ctx, rawState, meta)
	if err != nil {
		return nil, err
	}
	if returnType, ok := rawState["return_type"]; ok {
		delete(rawState, "return_type")
		if returnTypeString, ok := returnType.(string); ok && returnTypeString != "" {
			rawState["returns"] = []any{map[string]any{
				"result_data_type": returnTypeString,
				"not_null":         BooleanDefault,
			}}
		}
	}
	if isSecure, ok := rawState["is_secure"]; ok {
		delete(rawState, "is_secure")
		rawState["secure"] = isSecure
	}
	if language, ok := rawState["procedure_language"]; ok {
		delete(rawState, "procedure_language")
		rawState["language"] = language
	}
	if comment, ok := rawState["comment"]; ok && comment == procedureJavascriptDefaultComment {
		delete(rawState, "comment")
	}
	return rawState, nil
}
