# ListLtsErrorLogs

Query database error logs.

- Service: DDS (DDS)
- API Version: v3
- Request: `POST /v3.1/{{project_id}}/instances/{{instance_id}}/error-logs`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Specifies the instance ID, which can be obtained by calling the API for querying instances and details.  If you do not have an instance, you can call the API used for creating an instance.
  --end_time
    required    string    body    End time. The format is yyyy-mm-ddThh:mm:ssZ.
    where T refers to the start of a certain time; Z indicates the time zone offset. For example, the Beijing time offset is displayed as + 0800. 
    Note: The end time cannot be later than the current time.
  --limit
    required    integer    body    Indicates the number of logs to be queried each time. A maximum of 100 logs can be queried.
  --start_time
    required    string    body    Start time, in yyyy-mm-ddThh:mm:ssZ format.
    where T refers to the start of a certain time; Z indicates the time zone offset. For example, the Beijing time offset is displayed as + 0800. 
    Note: The start time cannot be 30 days earlier than the current time.
  --keywords.[N]
    optional    array<string>    body    If you search for logs by multiple keywords, all keywords are matched.
    - Fuzzy search by keyword prefix is supported. A maximum of 10 keywords are supported.
    - Each keyword contains a maximum of 512 characters.
  --line_num
    optional    string    body    Sequence number of a single log line. This parameter is not required for the first query and is required for the next query. You can obtain the value from the result of the last query.
    Note: The current query starts from the next log of line_num, excluding the current log of line_num.
  --node_id
    optional    string    body    Node ID. If this parameter is left blank, all nodes that can be queried in the instance are queried.
    For details, see the id value in "nodes data structure description" in "Querying the Instance List and Details" Response in the DDS API Reference. The following nodes can be queried:
    - shard node of sharding instance.
    - every node of replica or single instance.
  --search_type
    optional    string    body    Log query mode, which must be used together with line_num. The log of line_num is used as the start point.
    - If the value is backwards, logs of the limit size on the previous page are queried.
    - If the value is forwards, logs of the limit size on the next page are queried.
    - the default value is forwards when it's empty.
  --severity
    optional    string    body    Log level. If this parameter is left blank, all log levels are queried.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DDS ListLtsErrorLogs --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DDS ListLtsErrorLogs --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "end_time": "string",
    "keywords": [
      {}
    ],
    "limit": 0,
    "line_num": "string",
    "node_id": "string",
    "search_type": "backwards",
    "severity": "Warning",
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
hcloud DDS ListLtsErrorLogs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  error_logs.[N].node_name
    string    Node name.
  error_logs.[N].node_id
    string    Node ID.
  error_logs.[N].raw_message
    string    Description.
  error_logs.[N].severity
    string    Log level.
  error_logs.[N].log_time
    string    Time when a log is generated, in UTC time.
    The format is yyyy-mm-ddThh:mm:ssZ . where T refers to the start of a certain time; Z indicates the time zone offset. For example, the Beijing time offset is displayed as + 0800.
  error_logs.[N].line_num
    string    Sequence number of a log line.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "error_logs": [
    {
      "line_num": "1595659490239433659",
      "log_time": "2023-01-09T12:55:39.398+0000",
      "node_id": "dbd0b65ed0c34125a0b04d4e5ba67e66no02",
      "node_name": "Test_replica_node_2",
      "raw_message": "W NETWORK  [ShardServerCatalogCacheLoader-214] Unable to reach primary for set shard_2",
      "severity": "Warning"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
