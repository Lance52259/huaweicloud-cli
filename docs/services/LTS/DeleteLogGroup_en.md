# DeleteLogGroup

This interface is used to delete a specified log group. If log dumping is configured for log stream in a log group, you need to cancel log dumping before deleting the log stream.

- Service: LTS (LTS)
- API Version: v2
- Request: `DELETE /v2/{{project_id}}/groups/{{log_group_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --log_group_id
    required    string    path    Log group ID. For details, see Obtaining Account IDs, Project IDs, Log Group IDs, and Log Stream IDs.（https://support.huaweicloud.com/api-lts/lts_api_0006.html）
```

## Examples

```bash
hcloud LTS DeleteLogGroup --cli-profile=profileName --project_id=value --log_group_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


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
  "error_code": "LTS.0103",
  "error_msg": "Failed to delete log group"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
