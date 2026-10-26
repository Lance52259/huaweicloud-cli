# ListStructuredLogsWithTimeRange

This interface is used to query structured log content in a specified log stream (new version).

- Service: LTS (LTS)
- API Version: v2
- Request: `POST /v2/{{project_id}}/streams/{{log_stream_id}}/struct-content/query`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --log_stream_id
    required    string    path    Log stream ID. For details, see Obtaining the Account ID, Project ID, Log Group ID, and Log Stream ID.（https://support.huaweicloud.com/api-lts/lts_api_0006.html）。
  --format
    required    string    body    Format of the query result. Currently, only k-v is supported.
  --query
    required    string    body    SQL statement string.
  --time_range.end_time
    required    integer    body    Search end time (UTC, in ms).
  --time_range.start_time
    required    integer    body    Search start time (UTC, in ms).
  --time_range.end_time_lt
    optional    boolean    body    Indicates whether to include the search end time. The default value is false.
  --time_range.sql_time_zone
    optional    string    body    Time zone information. The default value is UTC.
  --time_range.start_time_gt
    optional    boolean    body    Indicates whether to include the start time. The default value is false.
  --whether_to_rows
    optional    boolean    body    Return data format. Whether the data is row data. The default value is false.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud LTS ListStructuredLogsWithTimeRange --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud LTS ListStructuredLogsWithTimeRange --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "format": "value",
    "query": "value",
    "time_range": {
      "end_time": 1,
      "end_time_lt": true,
      "sql_time_zone": "value",
      "start_time": 1,
      "start_time_gt": true
    },
    "whether_to_rows": true
  },
  "path": {
    "log_stream_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud LTS ListStructuredLogsWithTimeRange --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{}
```
### Error response example (HTTP 400)

```json
{
  "message": {
    "code": "LTS.0601",
    "details": "params validator error"
  }
}
```
### Error response example (HTTP 401)

```json
{
  "message": {
    "code": "LTS.0001",
    "details": "project verify error"
  }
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
