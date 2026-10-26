# ListErrorLogs

This API is used to query database error logs.

- Service: DDS (DDS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/errorlog`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Specifies the instance ID, which can be obtained by calling the API for querying instances and details. If you do not have an instance, you can call the API used for creating an instance.
  --end_date
    required    string    query    Specifies the end time in the "yyyy-mm-ddThh:mm:ssZ" format.
    T is the separator between the calendar and the hourly notation of time. Z indicates the time zone offset. For example, in the Beijing time zone, the time zone offset is shown as +0800.
    Only error logs generated within the last month can be queried.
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
    - mongos, shard, and config nodes in a cluster instance.
    - All nodes in a replica set or single node instance.
  --offset
    optional    integer    query    Specifies the index position. Its value range is [0, 1999].
    If offset is set to N, the resource query starts from the N+1 piece of data. The value is 0 by default, indicating that the query starts from the first piece of data. The value cannot be a negative number.
  --type
    optional    string    query    Specifies the statement type. If it is left blank, all statement types are queried. Valid value:
    - WARNING
    - ERROR
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DDS ListErrorLogs --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DDS ListErrorLogs --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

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

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DDS ListErrorLogs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  error_log_list.[N].node_name
    string    Indicates the node name.
  error_log_list.[N].level
    string    Indicates the log level.
  error_log_list.[N].time
    string    Indicates the time in the UTC format.
  error_log_list.[N].content
    string    Indicates the log content.
  total_record
    integer    Indicates the total number of records.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "error_log_list": [
    {
      "content": "W NETWORK  [LogicalSessionCacheReap] Unable to reach primary for set replica",
      "level": "WARNING",
      "node_name": "Test_replica_node_2",
      "time": "2020-12-15T08:53:01.868+0000"
    }
  ],
  "total_record": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
