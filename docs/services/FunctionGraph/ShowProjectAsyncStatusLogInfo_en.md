# ShowProjectAsyncStatusLogInfo

This API is used to query details about asynchronous invocation logs.

- Service: FunctionGraph (FunctionGraph)
- API Version: v2
- Request: `GET /v2/{{project_id}}/fgs/functions/async-status-log-detail`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
```

## Examples

```bash
hcloud FunctionGraph ShowProjectAsyncStatusLogInfo --cli-profile=profileName --project_id=value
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
  "group_name": "xxx",
  "stream_id": "xxx",
  "stream_name": "xxx"
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "FSS.0401",
  "error_msg": "invalid token"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
