# DeleteLogStream

This interface is used to delete a specified log stream from a specified log group. If log dump is configured for the log stream, you need to cancel the log dump before deleting the log stream.

- Service: LTS (LTS)
- API Version: v2
- Request: `DELETE /v2/{{project_id}}/groups/{{log_group_id}}/streams/{{log_stream_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --log_group_id
    required    string    path    Indicates the group ID of the log group to which the log stream to be deleted belongs. Generally, the value is a string of 36 characters.
  --log_stream_id
    required    string    path    ID of the log stream to be deleted. For details about how to obtain the ID, project ID, log group ID, and log stream ID, see Obtaining the Account ID, Project ID, Log Group ID, and Log Stream ID.（https://support.huaweicloud.com/api-lts/lts_api_0006.html）。
```

## Examples

```bash
hcloud LTS DeleteLogStream --cli-profile=profileName --project_id=value --log_group_id=value --log_stream_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 204)

```json
"string"
```
### Error response example (HTTP 400)

```json
{
  "error_code": "LTS.0011",
  "error_msg": "The resource id is invalid or missing"
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "LTS.0414",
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
  "error_code": "LTS.0203",
  "error_msg": "Failed to delete log stream"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
