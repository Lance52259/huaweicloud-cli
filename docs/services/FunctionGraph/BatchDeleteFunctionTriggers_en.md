# BatchDeleteFunctionTriggers

This API is used to delete all triggers of a function.

If a non-latest function version is specified, all triggers corresponding to the version will be deleted.

If an alias is specified, all triggers corresponding to the alias will be deleted.

If neither function versions nor aliases are specified or the latest version is specified, all triggers of the function (including all versions and aliases) will be deleted.

- Service: FunctionGraph (FunctionGraph)
- API Version: v2
- Request: `DELETE /v2/{{project_id}}/fgs/triggers/{{function_urn}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --function_urn
    required    string    path    Function URN. For details, see the function model description.
```

## Examples

```bash
hcloud FunctionGraph BatchDeleteFunctionTriggers --cli-profile=profileName --project_id=value --function_urn=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
