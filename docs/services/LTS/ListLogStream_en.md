# ListLogStream

This interface is used to query information about all log streams in a specified log group.

- Service: LTS (LTS)
- API Version: v2
- Request: `GET /v2/{{project_id}}/groups/{{log_group_id}}/streams`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --log_group_id
    required    string    path    Specifies the group ID of the log group to which the log stream to be queried belongs. Generally, the value is a string of 36 characters.
```

## Examples

```bash
hcloud LTS ListLogStream --cli-profile=profileName --project_id=value --log_group_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "log_streams": [
    {
      "creation_time": 1630549842955,
      "filter_count": 0,
      "log_stream_id": "c54dbc58-0fd8-48ed-b007-6d54981427a7",
      "log_stream_name": "lts-stream-02kh"
    }
  ]
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "LTS.0003",
  "error_msg": "Invalid token"
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "LTS.0001",
  "error_msg": "Invalid projectId"
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "LTS.0010",
  "error_msg": "The system encountered an internal error"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
