# ListLogs

This interface is used to query log content in a specified log stream.

- Service: LTS (LTS)
- API Version: v2
- Request: `POST /v2/{{project_id}}/groups/{{log_group_id}}/streams/{{log_stream_id}}/content/query`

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
  --__time__
    optional    string    body    If the time customization function is enabled, this field is required for pagination query.
  --highlight
    optional    boolean    body    Highlight log keywords. The default value is true (highlighting). false indicates that the keywords are not highlighted.
  --is_analysis_query
    optional    boolean    body    Indicates whether the SQL statement is an SQL statement with a pipe character. If this parameter is set to true, the query is performed based on the query parameter in the body. Parameters except start_time and end_time in the body are invalid. Functions such as pagination, sorting, and number of query results must be implemented according to the SQL syntax rules.The response body of the query result is different from the query mode when the query mode is not enabled. The query result is returned in the default column-store mode. This function is available only to internal test users. Example response:{"analysisLogs":[{"field1":"1","field2":"2","field3":"3"},{"field1":"1","field2":"2","field3":"3"},{"field1":"1","field2":"2","field3":"3"}]}
  --is_count
    optional    boolean    body    Indicates the number of logs. The default value is false, indicating that the number of logs is not collected. The value true indicates that the number of logs is collected.
  --is_desc
    optional    boolean    body    Sequential or reverse query. The default value is false (sequential query).
  --is_iterative
    optional    boolean    body    Log iteration query. The default value is false, indicating that iteration is disabled. The default value is true, indicating that iteration is enabled.
  --keywords
    optional    string    body    Supports precise search by keyword. A keyword refers to a word between two adjacent word separators, for example, error.
  --labels.{*}
    optional    string    body    Set of log filtering conditions. Different log sources require different fields.
  --limit
    optional    integer    body    Indicates the number of logs to be queried each time. If this parameter is left blank, the default value is 50. You are advised to set this parameter to 100.
  --line_num
    optional    string    body    Serial number of a log line. This parameter is not required for the first query. It is required for subsequent pagination query. You can obtain the value from the returned information of the last query. Line_num should be between start_time and end_time.
  --query
    optional    string    body    This parameter is valid only when the query parameter is_analysis_query is set to true.
  --scroll_id
    optional    string    body    -
  --search_type
    optional    string    body    The value is init for the first query and forwards or backwards for pagination query. The default value is init for the first query. This parameter is used together with the is_desc parameter for pagination query.
  --sql_timezone
    optional    string    body    -
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud LTS ListLogs --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud LTS ListLogs --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "__time__": "value",
    "end_time": "value",
    "highlight": true,
    "is_analysis_query": true,
    "is_count": true,
    "is_desc": true,
    "is_iterative": true,
    "keywords": "error",
    "labels": {
      "{*}": "value"
    },
    "limit": 1,
    "line_num": "value",
    "query": "value",
    "scroll_id": "value",
    "search_type": "value",
    "sql_timezone": "value",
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
hcloud LTS ListLogs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  analysisLogs
    array    Analyze the log and return the response body.
  count
    integer    Number of Logs
  isQueryComplete
    boolean    Indicates whether the query is complete.
  logs
    array    Log information.
  logs.content
    string    Original log data.
  logs.labels
    object    Label contained in a log.
  logs.labels.{*}
    string    -
  logs.line_num
    string    Sequence number of a log line.
  scrollId
    string    -
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "analysisLogs": [
    {}
  ],
  "count": 0,
  "isQueryComplete": true,
  "logs": [
    {
      "content": "warn:2020/04/09 06:57:01 helloworld.go:108: the main process is running now.",
      "labels": {
        "{*}": "string"
      },
      "line_num": "15390682339830002"
    }
  ],
  "scrollId": "string"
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
  "error_msg": "Failed to query lts log"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
