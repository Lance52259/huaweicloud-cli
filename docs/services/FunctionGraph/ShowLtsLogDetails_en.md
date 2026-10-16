# ShowLtsLogDetails

This API is used to query the LTS log group and stream settings of a function.

- Service: FunctionGraph (FunctionGraph)
- API Version: v2
- Request: `GET /v2/{{project_id}}/fgs/functions/{{function_urn}}/lts-log-detail`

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
hcloud FunctionGraph ShowLtsLogDetails --cli-profile=profileName --project_id=value --function_urn=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  group_name
    string    Log group name.
  group_id
    string    Log group ID.
  stream_id
    string    Log stream ID.
  stream_name
    string    Log stream name.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "group_id": "xxx",
  "stream_id": "xxx",
  "stream_name": "xxx"
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "FSS.0403",
  "error_msg": "invalid token"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
