# UpdateLogStream

This interface is used to change the log storage duration of a specified log stream.

- Service: LTS (LTS)
- API Version: v2
- Request: `PUT /v2/{{project_id}}/groups/{{log_group_id}}/streams-ttl/{{log_stream_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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
  --hot_cold_separation
    optional    boolean    body    -
  --hot_storage_days
    optional    integer    body    -
  --tags.[N].key
    optional    string    body    Label key
  --tags.[N].value
    optional    string    body    Tag Value
  --whether_log_storage
    optional    boolean    body    whether logs are stored.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud LTS UpdateLogStream --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud LTS UpdateLogStream --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "hot_cold_separation": true,
    "hot_storage_days": 1,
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

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud LTS UpdateLogStream --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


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
