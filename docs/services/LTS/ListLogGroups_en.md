# ListLogGroups

This interface is used to query all log groups under an account.

- Service: LTS (LTS)
- API Version: v2
- Request: `GET /v2/{{project_id}}/groups`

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
hcloud LTS ListLogGroups --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  log_groups
    array    Log group information.
  log_groups.creation_time
    integer    Creation time
  log_groups.log_group_id
    string    Log group ID
  log_groups.log_group_name
    string    Log Group Name
  log_groups.log_group_name_alias
    string    Log Group Alias
  log_groups.tag
    object    Tag to which a log stream belongs
  log_groups.tag.{*}
    string    -
  log_groups.ttl_in_days
    integer    Log storage duration (days)
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "log_groups": [
    {
      "creation_time": 0,
      "log_group_id": "string",
      "log_group_name": "string",
      "log_group_name_alias": "string",
      "tag": {
        "{*}": "string"
      },
      "ttl_in_days": 0
    }
  ]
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
  "error_code": "LTS.0010",
  "error_msg": "The system encountered an internal error"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
