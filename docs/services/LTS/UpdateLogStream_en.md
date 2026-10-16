# UpdateLogStream

This interface is used to change the log storage duration of a specified log stream.

- Service: LTS (LTS)
- API Version: v2
- Request: `PUT /v2/{{project_id}}/groups/{{log_group_id}}/streams-ttl/{{log_stream_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --log_group_id
    required    string    path    Log group ID. For details about how to obtain the ID, see Obtaining the Account ID, Project ID, Log Group ID, and Log Stream ID.Log group ID. For details about how to obtain the ID, see Obtaining the Account ID, Project ID, Log Group ID, and Log Stream ID.
    
    Default value: None
    Minimum length：36
    Maximum length：36
  --log_stream_id
    required    string    path    Log group ID. For details about how to obtain the ID, see Obtaining the Account ID, Project ID, Log Group ID, and Log Stream ID.Log group ID. For details about how to obtain the ID, see Obtaining the Account ID, Project ID, Log Group ID, and Log Stream ID.
    
    Default value: None
    Minimum length：36
    Maximum length：36
  --ttl_in_days
    required    integer    body    Log storage duration (days).
  --tags.[N].key
    optional    string    body    Label key
  --tags.[N].value
    optional    string    body    Tag Value
  --whether_log_storage
    optional    boolean    body    whether logs are stored.
```

## Examples

1. Run `hcloud LTS UpdateLogStream --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud LTS UpdateLogStream --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "tags": [
      {
        "key": "value",
        "value": "value"
      }
    ],
    "ttl_in_days": 1,
    "whether_log_storage": true
  },
  "path": {
    "log_group_id": "value",
    "log_stream_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud LTS UpdateLogStream --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "creation_time": "number",
  "log_topic_id": "string",
  "log_topic_name": "string",
  "ttl_in_days": 8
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
  "error_code": "LTS.0204",
  "error_msg": "Failed to update log stream"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
