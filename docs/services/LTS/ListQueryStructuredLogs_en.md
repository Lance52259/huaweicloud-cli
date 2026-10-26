# ListQueryStructuredLogs

This interface is used to query structured logs in a specified log stream.

- Service: LTS (LTS)
- API Version: v2
- Request: `POST /v2/{{project_id}}/groups/{{log_group_id}}/streams/{{log_stream_id}}/struct-content/query`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --log_group_id
    required    string    path    Log group ID.
  --log_stream_id
    required    string    path    Log stream ID.
  --end_time
    required    string    body    Search end time (UTC time, in milliseconds).
  --start_time
    required    string    body    Search start time (UTC time, in milliseconds).
  --original_content
    optional    boolean    body    Indicates whether the returned content contains original logs. The default value is false.
  --sql_expression
    optional    string    body    SQL statement search is supported. Currently, the options are GROUP BY, LIKE, and WHERE.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud LTS ListQueryStructuredLogs --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud LTS ListQueryStructuredLogs --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "end_time": "value",
    "original_content": true,
    "sql_expression": "value",
    "start_time": "value"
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
hcloud LTS ListQueryStructuredLogs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  struct_logs
    array    Log information.
  struct_logs.line_num
    string    Sequence number of a log line.
  struct_logs.log_content
    string    Original log data.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "struct_logs": [
    {
      "line_num": "1590455999512234081",
      "log_content": "2020-05-26/09:19:59 this log is Error NO 83523\\n"
    }
  ]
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
  "error_msg": "Failed to query lts struct log"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
