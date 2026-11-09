# ListCassandraSlowLogs

Query slow logs of the GeminiDB Cassandra database. You can search for logs by keyword.

- Service: GaussDBforNoSQL (GaussDBforNoSQL)
- API Version: v3
- Request: `POST /v3/{{project_id}}/cassandra/instances/{{instance_id}}/slow-logs`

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
    required    string    body    End time. The format is yyyy-mm-ddThh:mm:ssZ.
    Where T refers to the beginning of a time; Z indicates the time zone offset. For example, the Beijing time offset is +0800. Note: The end time cannot be later than the current time.
  --limit
    required    integer    body    Indicates the number of logs to be queried each time. A maximum of 100 logs can be queried.
  --start_time
    required    string    body    Start time. The format is yyyy-mm-ddThh:mm:ssZ.
    Where T refers to the beginning of a time; Z indicates the time zone offset. For example, the Beijing time offset is +0800. Note: The start time must not be earlier than 30 days from the current time.
  --keyspace_keywords.[N]
    optional    array<string>    body    Fuzzy search logs based on multiple key space keywords, indicating that at least one keyword is matched.
    - Only keyword prefix fuzzy search is supported. A maximum of 10 keywords are supported.
    - Each keyword contains a maximum of 48 characters.
  --keywords.[N]
    optional    array<string>    body    Search logs based on multiple keywords, which indicates that all keywords are matched at the same time.
    - A maximum of 10 keywords are supported.
    - Each keyword contains a maximum of 512 characters.
  --line_num
    optional    string    body    Serial number of a single log row. This parameter is not required for the first query but is required for the next query. You can obtain it from the return information of the last query.
    Note: This query starts with the next line_num log and does not include the current line_num log.
  --max_cost_time
    optional    integer    body    Search logs based on the maximum execution time range. Unit: ms
  --min_cost_time
    optional    integer    body    Search logs based on the minimum execution time range. Unit: ms
  --node_id
    optional    string    body    Node ID. The value is null, indicating all nodes that can be queried in the query instance.
    For details, see id in the data structure description of nodes field in the Query Instance List and Details interface "ListInstances".
  --operate_type
    optional    string    body    Statement type. The value is null, indicating that all statement types are queried.
    Value: select
  --table_keywords.[N]
    optional    array<string>    body    Fuzzy search logs based on keywords of multiple database table names, indicating that at least one keyword is matched.
    - Only keyword prefix fuzzy search is supported. A maximum of 10 keywords are supported.
    - Each keyword contains a maximum of 48 characters.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GaussDBforNoSQL ListCassandraSlowLogs --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDBforNoSQL ListCassandraSlowLogs --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "end_time": "string",
    "keyspace_keywords": [
      {}
    ],
    "keywords": [
      {}
    ],
    "limit": 0,
    "line_num": "string",
    "max_cost_time": 0,
    "min_cost_time": 0,
    "node_id": "string",
    "operate_type": "string",
    "start_time": "string",
    "table_keywords": [
      {}
    ]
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
hcloud GaussDBforNoSQL ListCassandraSlowLogs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  slow_logs.[N].cost_time
    integer    Execution time. Unit: ms
  slow_logs.[N].keyspace
    string    Database key space
  slow_logs.[N].line_num
    string    Serial number of a log line
  slow_logs.[N].log_time
    string    Log generation time (UTC time).
    The format is yyyy-mm-ddThh:mm:ssZ. Where T refers to the beginning of a time; Z indicates the time zone offset. For example, the Beijing time offset is +0800.
  slow_logs.[N].node_id
    string    ID of a node.
  slow_logs.[N].node_name
    string    Node name.
  slow_logs.[N].operate_type
    string    Statement type.
  slow_logs.[N].table
    string    Database table name
  slow_logs.[N].whole_message
    string    Execute the statement.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "slow_logs": [
    {
      "cost_time": 60,
      "keyspace": "system",
      "line_num": "1595659490239433659",
      "log_time": "2023-01-09T05:42:32.000+0000",
      "node_id": "8b76c35e91eb4c9d82fe25417d750cb5no06",
      "node_name": "test_priam_node_1",
      "operate_type": "select",
      "table": "test",
      "whole_message": "GqKc6_S"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
