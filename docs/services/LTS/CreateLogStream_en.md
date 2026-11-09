# CreateLogStream

This interface is used to create log streams in a specified log group.

- Service: LTS (LTS)
- API Version: v2
- Request: `POST /v2/{{project_id}}/groups/{{log_group_id}}/streams`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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
  --hot_cold_separation
    optional    boolean    body    -
  --hot_storage_days
    optional    integer    body    -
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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud LTS CreateLogStream --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud LTS CreateLogStream --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "enterprise_project_name": "value",
    "hot_cold_separation": true,
    "hot_storage_days": 1,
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

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud LTS CreateLogStream --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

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
