# UpdateLogGroup

This interface is used to modify the log storage duration in a specified log group.

- Service: LTS (LTS)
- API Version: v2
- Request: `POST /v2/{{project_id}}/groups/{{log_group_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --log_group_id
    required    string    path    Log group ID. For details, see Obtaining Account IDs, Project IDs, Log Group IDs, and Log Stream IDs.（https://support.huaweicloud.com/api-lts/lts_api_0006.html）
  --ttl_in_days
    required    integer    body    Logs are stored in days. The value ranges from 1 to 365.
  --tags.[N].key
    optional    string    body    Label key
  --tags.[N].value
    optional    string    body    Tag Value
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud LTS UpdateLogGroup --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud LTS UpdateLogGroup --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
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
hcloud LTS UpdateLogGroup --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  creation_time
    integer    Time when the log group is created, in milliseconds.
  log_group_id
    string    Log group ID.
  log_group_name
    string    Name of a log group.
  ttl_in_days
    integer    Log storage duration, in days.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "creation_time": 1628327321403,
  "log_group_id": "string",
  "log_group_name": "string",
  "ttl_in_days": 0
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
  "error_code": "LTS.0102",
  "error_msg": "Failed to create log group"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
