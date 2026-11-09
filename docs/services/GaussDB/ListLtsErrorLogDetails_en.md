# ListLtsErrorLogDetails

This API is used to obtain the error log details list of a specified DB instance.

- Service: GaussDB (GaussDB)
- API Version: v3
- Request: `POST /v3.1/{{project_id}}/instances/{{instance_id}}/error-logs`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Language.
  --instance_id
    required    string    path    Instance ID.
  --end_time
    required    string    body    End time in the "yyyy-mm-ddThh:mm:ssZ" format.
    T indicates the beginning of a time. Z indicates the time zone offset. For example, if the time zone offset is one hour, +0100 is displayed.
  --limit
    required    integer    body    The number of query records.
  --node_id
    required    string    body    Node ID.
  --start_time
    required    string    body    Start time in the "yyyy-mm-ddThh:mm:ssZ" format.
    T indicates the beginning of a time. Z indicates the time zone offset. For example, if the time zone offset is one hour, +0100 is displayed.
  --level
    optional    string    body    Log level. The default value is **ALL**.
              Value range:
    - ALL
    - INFO
    - LOG
    - WARNING
    - ERROR
    - FATAL
    - PANIC
    - NOTE
  --line_num
    optional    string    body    Sequence number of the final log in the last query result. This parameter is not required for the first query, but is required for subsequent pagination queries.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GaussDB ListLtsErrorLogDetails --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDB ListLtsErrorLogDetails --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "end_time": "string",
    "level": "string",
    "limit": 0,
    "line_num": "string",
    "node_id": "string",
    "start_time": "string"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud GaussDB ListLtsErrorLogDetails --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  error_log_list.[N].node_id
    string    Node ID.
  error_log_list.[N].time
    string    Execution time.
  error_log_list.[N].level
    string    Specifies the logging level, which determines the information to be logged.
  error_log_list.[N].content
    string    Error log content.
  error_log_list.[N].line_num
    string    Sequence number of a log line.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "error_log_list": [
    {
      "content": "[MY013508] [Repl] do failed: 1",
      "level": "ERROR",
      "line_num": 1669344916000,
      "node_id": "cc07c60e94ec4575989840e648fb4f66no07",
      "time": "2022-11-25T10:55:16.000"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
