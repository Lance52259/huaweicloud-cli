# ListMongodbSlowLogs

Query slow logs of the GeminiDB Mongo database. You can search for logs by keyword.

- Service: GaussDBforNoSQL (GaussDBforNoSQL)
- API Version: v3
- Request: `POST /v3/{{project_id}}/mongodb/instances/{{instance_id}}/slow-logs`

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
  --collection_keywords.[N]
    optional    array<string>    body    Fuzzy search logs by keyword based on multiple database collection names, indicating that at least one keyword matches.
    - Only keyword prefix fuzzy search is supported. A maximum of 10 keywords are supported.
    - Each keyword contains a maximum of 128 characters.
  --database_keywords.[N]
    optional    array<string>    body    Fuzzy search logs based on keywords of multiple database names, indicating that at least one keyword is matched.
    - Only keyword prefix fuzzy search is supported. A maximum of 10 keywords are supported.
    - Each keyword contains a maximum of 64 characters.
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
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GaussDBforNoSQL ListMongodbSlowLogs --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDBforNoSQL ListMongodbSlowLogs --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "collection_keywords": [
      {}
    ],
    "database_keywords": [
      {}
    ],
    "end_time": "string",
    "keywords": [
      {}
    ],
    "limit": 0,
    "line_num": "string",
    "max_cost_time": 0,
    "min_cost_time": 0,
    "node_id": "string",
    "operate_type": "insert",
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
hcloud GaussDBforNoSQL ListMongodbSlowLogs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  slow_logs.[N].collection
    string    Database set name
  slow_logs.[N].cost_time
    integer    Execution time. Unit: ms
  slow_logs.[N].database
    string    Database name
  slow_logs.[N].docs_returned
    integer    The number of documents returned by the slow query.
  slow_logs.[N].docs_scanned
    integer    Slow query number of documents scanned.
  slow_logs.[N].line_num
    string    Serial number of a log line
  slow_logs.[N].lock_time
    integer    Wait for lock time. Unit: us
  slow_logs.[N].log_time
    string    Log generation time (UTC time).
    The format is yyyy-mm-ddThh:mm:ssZ. Where T refers to the beginning of a time; Z indicates the time zone offset. For example, the Beijing time offset is +0800.
  slow_logs.[N].node_id
    string    ID of a node.
  slow_logs.[N].node_name
    string    Node name.
  slow_logs.[N].operate_type
    string    Statement type.
  slow_logs.[N].whole_message
    string    Execute the statement.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "slow_logs": [
    {
      "collection": "testCollection",
      "cost_time": 60,
      "database": "testDB",
      "docs_returned": 0,
      "docs_scanned": 0,
      "line_num": "1595659490239433659",
      "lock_time": 10,
      "log_time": "2023-01-09T06:42:32.000+0000",
      "node_id": "dfe41edcb2a1483c96ddf61cc0cee237no10",
      "node_name": "test_replica_node_1",
      "operate_type": "query",
      "whole_message": "{\\\"responseLength\\\": 230, \\\"ts\\\": {\\\"$date\\\": 1605480486800}, \\\"ninserted\\\": 1, \\\"locks\\\": {\\\"oplog\\\": {\\\"acquireCount\\\": {\\\"w\\\": 1}}, \\\"Global\\\": {\\\"acquireCount\\\": {\\\"r\\\": 3, \\\"w\\\": 2}}, \\\"Collection\\\": {\\\"acquireCount\\\": {\\\"w\\\": 2}}, \\\"Database\\\": {\\\"acquireCount\\\": {\\\"w\\\": 3}}}, \\\"numYield\\\": 0, \\\"ns\\\": \\\"geographySpace.tiles\\\"}"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
