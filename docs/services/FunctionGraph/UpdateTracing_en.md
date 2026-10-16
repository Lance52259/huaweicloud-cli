# UpdateTracing

This API is used to modify the tracing configuration of a function. You can enable or modify the AK/SK or disable the AK/SK.

- Service: FunctionGraph (FunctionGraph)
- API Version: v2
- Request: `PUT /v2/{{project_id}}/fgs/functions/{{function_urn}}/tracing`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --function_urn
    required    string    path    Function URN. For details, see the function model description.
  --tracing_ak
    optional    string    body    AK of APM.
  --tracing_sk
    optional    string    body    SK of APM.
```

## Examples

```bash
hcloud FunctionGraph UpdateTracing --cli-profile=profileName --project_id=value --function_urn=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Error response example (HTTP 400)

```json
{
  "error_code": "FSS.1128",
  "error_msg": "function[xxx] not existed"
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "FSS.0403",
  "error_msg": "invalid token"
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "FSS.0500",
  "error_msg": "xxx"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
