# ListLtsSlowLogs

This API is used to query slow logs by keyword or database table name.

- Service: DDS (DDS)
- API Version: v3
- Request: `POST /v3.1/{{project_id}}/instances/{{instance_id}}/slow-logs`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    **Definition**
    Instance ID, which can be obtained by calling the API described in "Querying Instances and Details". If you do not have an instance, call the API described in "Creating a DB Instance" to create one.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --end_time
    required    string    body    End time in the "yyyy-mm-ddThh:mm:ssZ" format.
    **T** is the separator between the calendar and the hourly notation of time. **Z** indicates the time zone offset.
    **NOTE:**
    The end time cannot be later than the current time.
  --limit
    required    integer    body    Number of logs to be queried each time. The maximum value is **100**.
  --start_time
    required    string    body    Start time in the "yyyy-mm-ddThh:mm:ssZ" format.
    **T** is the separator between the calendar and the hourly notation of time. **Z** indicates the time zone offset.
    **CAUTION:**
    The start time cannot be 30 days earlier than the current time.
  --collection_keywords.[N]
    optional    array<string>    body    Fuzzy search for logs based on multiple database table name keywords, indicating that at least one keyword is matched.
    - Only fuzzy search by keyword prefix is supported. A maximum of 10 keywords are supported.
    - Each keyword can contain a maximum of 128 characters.
  --database_keywords.[N]
    optional    array<string>    body    Fuzzy search for logs based on multiple database keywords, indicating that at least one keyword is matched.
    - Only fuzzy search by keyword prefix is supported. A maximum of 10 keywords are supported.
    - Each keyword can contain a maximum of 64 characters.
  --keywords.[N]
    optional    array<string>    body    Full-text log search based on multiple keywords, indicating that all keywords are matched.
    - Only fuzzy search by keyword prefix is supported. A maximum of 10 keywords are supported.
    - Each keyword can contain a maximum of 512 characters.
  --line_num
    optional    string    body    Sequence number of a log event. This parameter is not required for the first query, but is required for the next page query. The value can be obtained from the response of the last query.
    **NOTE:**
    The current query starts from the next log of line_num, excluding the log of line_num.
  --max_cost_time
    optional    integer    body    Logs can be searched based on the maximum execution duration.
    Unit: ms
  --min_cost_time
    optional    integer    body    Logs can be searched based on the minimum execution duration.
    Unit: ms
  --node_id
    optional    string    body    Node ID. 
    If this parameter is left blank, all nodes in the instance can be queried.
    Nodes that can be queried:
    - Shard nodes in a cluster instance.
    - All nodes in a replica set or single node instance.
  --operate_type
    optional    string    body    Statement type. If this parameter is left empty, all statement types are queried.
    Its value can be any of the following:
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DDS ListLtsSlowLogs --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DDS ListLtsSlowLogs --skeleton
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
hcloud DDS ListLtsSlowLogs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  slow_logs.[N].node_name
    string    Node name.
  slow_logs.[N].node_id
    string    Node ID.
  slow_logs.[N].whole_message
    string    Statement.
  slow_logs.[N].operate_type
    string    Statement type.
  slow_logs.[N].cost_time
    integer    Execution time. Unit: ms
  slow_logs.[N].lock_time
    integer    Lock wait time. Unit: μs
  slow_logs.[N].docs_returned
    integer    Number of returned documents.
  slow_logs.[N].docs_scanned
    integer    Number of scanned documents.
  slow_logs.[N].database
    string    Name of the database which the log belongs to.
  slow_logs.[N].collection
    string    Name of the database table which the log belongs to.
  slow_logs.[N].log_time
    string    UTC time when a log is generated. 
    The format is yyyy-mm-ddThh:mm:ssZ. **T** is the separator between the calendar and the hourly notation of time. **Z** indicates the time zone offset.
  slow_logs.[N].line_num
    string    Sequence number of a log event.
  slow_logs.[N].index_recommendation
    string    Recommended command for creating an index. You can run this command to create an index to optimize the slow statement. If the result is empty, no index is recommended, or AI has not identified any indexes that can be optimized.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "slow_logs": [
    {
      "collection": "testCollection",
      "cost_time": 60,
      "database": "testDb",
      "docs_returned": 0,
      "docs_scanned": 0,
      "line_num": "1595659490239433659",
      "lock_time": 10,
      "log_time": "2022-09-15T22:49:38.643000Z",
      "node_id": "dbd0b65ed0c34125a0b04d4e5ba67e66no02",
      "node_name": "Test_replica_node_2",
      "operate_type": "query",
      "whole_message": "{\"responseLength\": 230, \"ts\": {\"$date\": 1605480486800}, \"ninserted\": 1, \"locks\": {\"oplog\": {\"acquireCount\": {\"w\": 1}}, \"Global\": {\"acquireCount\": {\"r\": 3, \"w\": 2}}, \"Collection\": {\"acquireCount\": {\"w\": 2}}, \"Database\": {\"acquireCount\": {\"w\": 3}}}, \"numYield\": 0, \"ns\": \"geographySpace.tiles\"}"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
