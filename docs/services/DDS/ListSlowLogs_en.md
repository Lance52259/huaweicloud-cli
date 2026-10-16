# ListSlowLogs

This API is used to query database slow logs.

- Service: DDS (DDS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/slowlog`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Specifies the instance ID, which can be obtained by calling the API for querying instances and details. If you do not have an instance, you can call the API used for creating an instance.
  --end_date
    required    string    query    Specifies the end time in the "yyyy-mm-ddThh:mm:ssZ" format.
    T is the separator between the calendar and the hourly notation of time. Z indicates the time zone offset. For example, in the Beijing time zone, the time zone offset is shown as +0800.
    Only slow query logs generated within the last month can be queried.
    The end time cannot be later than the current time.
  --start_date
    required    string    query    Specifies the start time in the "yyyy-mm-ddThh:mm:ssZ" format.
    T is the separator between the calendar and the hourly notation of time. Z indicates the time zone offset. For example, in the Beijing time zone, the time zone offset is shown as +0800.
  --limit
    optional    integer    query    Specifies the number of resources to be queried. The value ranges from 1 to 100. The default value is 10, indicating that 10 records are returned by default.
     Note: The sum of limit and offset values must be less than or equal to 2000.
  --node_id
    optional    string    query    Specifies the node ID.
    If this parameter is left blank, all nodes in the instance can be queried.
    Nodes that can be queried:
    - Shard nodes in a cluster instance.
    - All nodes in a replica set or single node instance.
  --offset
    optional    integer    query    Specifies the index position. Its value range is [0, 1999].
    If offset is set to N, the resource query starts from the N+1 piece of data. The value is 0 by default, indicating that the query starts from the first piece of data. The value cannot be a negative number.
  --type
    optional    string    query    Specifies the statement type. If it is left blank, all statement types are queried. Valid value:
    - INSERT
    - QUERY
    - UPDATE
    - REMOVE
    - GETMORE
    - COMMAND
    - KILLCURSORS
```

## Examples

1. Run `hcloud DDS ListSlowLogs --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DDS ListSlowLogs --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "end_date": "value",
    "limit": 1,
    "node_id": "value",
    "offset": 1,
    "start_date": "value",
    "type": "value"
  }
}
```

```bash
hcloud DDS ListSlowLogs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  slow_log_list.[N].node_name
    string    Indicates the node name.
  slow_log_list.[N].query_sample
    string    Indicates the execution syntax.
  slow_log_list.[N].type
    string    Indicates the statement type.
  slow_log_list.[N].time
    string    Indicates the execution time.
  slow_log_list.[N].lock_time
    string    Indicates the lock wait time.
  slow_log_list.[N].rows_sent
    string    Indicates the number of sent rows.
  slow_log_list.[N].rows_examined
    string    Indicates the number of scanned rows.
  slow_log_list.[N].database
    string    Indicates the database which the slow log belongs to.
  slow_log_list.[N].start_time
    string    Indicates the time in the UTC format.
  total_record
    integer    Indicates the total number of records.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "slow_log_list": [
    {
      "database": "geography",
      "lock_time": "10 us",
      "node_name": "Test_replica_node_2",
      "query_sample": "{\"responseLength\": 230, \"ts\": {\"$date\": 1605480486800}, \"ninserted\": 1, \"locks\": {\"oplog\": {\"acquireCount\": {\"w\": 1}}, \"Global\": {\"acquireCount\": {\"r\": 3, \"w\": 2}}, \"Collection\": {\"acquireCount\": {\"w\": 2}}, \"Database\": {\"acquireCount\": {\"w\": 3}}}, \"numYield\": 0, \"ns\": \"geographySpace.tiles\"}",
      "rows_examined": "0",
      "rows_sent": "0",
      "start_time": "2020-11-15T22:49:38.643000Z",
      "time": "101 ms",
      "type": "REMOVE"
    }
  ],
  "total_record": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
