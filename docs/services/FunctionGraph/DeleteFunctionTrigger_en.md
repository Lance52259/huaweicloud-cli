# DeleteFunctionTrigger

This API is used to delete a trigger.

- Service: FunctionGraph (FunctionGraph)
- API Version: v2
- Request: `DELETE /v2/{{project_id}}/fgs/triggers/{{function_urn}}/{{trigger_type_code}}/{{trigger_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --function_urn
    required    string    path    Function URN. For details, see the function model description.
  --trigger_id
    required    string    path    trigger id.
  --trigger_type_code
    required    string    path    trigger type.
```

## Examples

```bash
hcloud FunctionGraph DeleteFunctionTrigger --cli-profile=profileName --project_id=value --function_urn=value --trigger_id=value --trigger_type_code=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
