# CreateLogStream

This interface is used to create log streams in a specified log group.

- Service: LTS (LTS)
- API Version: v2
- Request: `POST /v2/{{project_id}}/groups/{{log_group_id}}/streams`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --log_group_id
    required    string    path    Indicates the group ID of the log group to which the log stream to be created belongs. Generally, the value is a string of 36 characters.
  --log_stream_name
    required    string    body    Name of the log stream to be created.
  --enterprise_project_name
    optional    string    body    enterpriseProjectName
    >The value can contain only letters, digits, underscores (_), and hyphens (-), and cannot be default.
     The description contains a maximum of 512 characters.
  --log_stream_name_alias
    optional    string    body    logStreamNameAlias
  --tags.[N].key
    optional    string    body    Label key
  --tags.[N].value
    optional    string    body    Tag Value
  --ttl_in_days
    optional    integer    body    Log storage duration
    Description:
    This parameter is available only for users in CN East-Shanghai1, CN North-Beijing4, and CN South-Guangzhou.
```

## Examples

1. Run `hcloud LTS CreateLogStream --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud LTS CreateLogStream --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "enterprise_project_name": "value",
    "log_stream_name": "value",
    "log_stream_name_alias": "value",
    "tags": [
      {
        "key": "value",
        "value": "value"
      }
    ],
    "ttl_in_days": 1
  },
  "path": {
    "log_group_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud LTS CreateLogStream --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 201) fields:

```text
  log_stream_id
    string    ID of the created log stream.
```

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "log_stream_id": "string"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "LTS.0009",
  "error_msg": "Failed to validate the request body"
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
  "error_code": "LTS.0202",
  "error_msg": "Failed to create log stream"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
