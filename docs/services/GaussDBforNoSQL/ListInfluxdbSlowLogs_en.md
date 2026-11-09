# ListInfluxdbSlowLogs

This API is used to query slow query logs of GeminiDB Influx instances. Searching for slow query logs by keyword is supported.

- Service: GaussDBforNoSQL (GaussDBforNoSQL)
- API Version: v3
- Request: `POST /v3/{{project_id}}/influxdb/instances/{{instance_id}}/slow-logs`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID.
  --end_time
    required    string    body    End time in the yyyy-mm-ddThh:mm:ssZ format.
    T is the separator between calendar and hourly notation of time. Z indicates the time zone offset. The end time cannot be later than the current time.
  --limit
    required    integer    body    Number of logs to be queried each time. The maximum value is 100.
  --start_time
    required    string    body    Start time in the yyyy-mm-ddThh:mm:ssZ format.
    T is the separator between calendar and hourly notation of time. Z indicates the time zone offset. The start time cannot be 30 days earlier than the current time.
  --database
    optional    string    body    Database name.
  --keywords
    optional    string    body    Full-text log search based on multiple keywords, indicating that all keywords are matched. A maximum of 10 keywords are supported. Each keyword can contain up to 512 characters.
  --line_num
    optional    string    body    Sequence number of a log event. This parameter is not required for the first query, but is required for the next query. The value can be obtained from the response of the last query. The current query starts from the next log of line_num, excluding the log of line_num.
  --max_cost_time
    optional    integer    body    Logs can be searched based on the maximum execution duration. Unit: ms
  --min_cost_time
    optional    integer    body    Logs can be searched based on the minimum execution duration. Unit: ms
  --node_id
    optional    string    body    Node ID. If this parameter is left blank, all nodes in the instance can be queried. For details about the value, see field id in Table 7-43.
  --operate_type
    optional    string    body    Statement type. If this parameter is left empty, all statement types are queried.
    Value options: SELECT, DELETE, SHOW, DROP, CREATE, ALTER
  --retention_policy
    optional    string    body    Retention policy.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GaussDBforNoSQL ListInfluxdbSlowLogs --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDBforNoSQL ListInfluxdbSlowLogs --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "database": "string",
    "end_time": "string",
    "keywords": "string",
    "limit": 0,
    "line_num": "string",
    "max_cost_time": 0,
    "min_cost_time": 0,
    "node_id": "string",
    "operate_type": "string",
    "retention_policy": "string",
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
hcloud GaussDBforNoSQL ListInfluxdbSlowLogs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  slow_logs.[N].cost_time
    integer    Execution time. Unit: ms
  slow_logs.[N].database
    string    Database name.
  slow_logs.[N].line_num
    string    Sequence number of a log event.
  slow_logs.[N].log_time
    string    UTC time when a log is generated.
    The format is yyyy-mm-ddThh:mm:ssZ. T is the separator between calendar and hourly notation of time. Z indicates the time zone offset.
  slow_logs.[N].node_id
    string    Node ID.
  slow_logs.[N].node_name
    string    Node name.
  slow_logs.[N].operate_type
    string    SQL statement type. Enumerated values: SELECT, DELETE, SHOW, DROP, CREATE, ALTER
  slow_logs.[N].retention_policy
    string    Retention policy.
  slow_logs.[N].whole_message
    string    Statement.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "slow_logs": [
    {
      "cost_time": 60.12,
      "line_num": "1595659490239433659",
      "log_time": "2022-09-15T22:49:38.643000Z",
      "node_id": "dbd0b65ed0c34125a0b04d4e5ba67e66no02",
      "node_name": "test_worker_node_1",
      "operate_type": "set",
      "whole_message": "GqKc6_S"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
