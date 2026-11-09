# ShowErrorLog

This API is used to query error logs of an instance. Searching for error logs by keyword is not supported.

- Service: GaussDBforNoSQL (GaussDBforNoSQL)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/error-log`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID, which can be obtained by calling the API described in Querying Instances and Details. 
    If there are no instances available, call the API described in Creating an Instance to create one.
  --end_time
    required    string    query    End time in the yyyy-mm-ddThh:mm:ssZ format. T is the separator between the calendar and the hourly notation of time. Z indicates the time zone offset.             Only error logs generated in the past month can be queried.             The end time cannot be later than the current time.
  --start_time
    required    string    query    Start time in the yyyy-mm-ddThh:mm:ssZ format. T is the separator between the calendar and the hourly notation of time. Z indicates the time zone offset. The start time is at most 30 days earlier than the current time.
  --limit
    optional    integer    query    Number of records to be queried.
    - The value ranges from 1 to 100. The default value is 10, indicating that 10 records are returned by default.
    - The sum of limit and offset values must be less than or equal to 2000.
  --node_id
    optional    string    query    Node ID. If this parameter is left blank, all nodes in the instance can be queried.
  --offset
    optional    integer    query    Index offset.
    - Its value ranges from 0 to 1999. If offset is set to N, the query starts from the N+1 piece of data. The default value is 0, which indicates that the query starts from the first piece of data.
    - The value must be a positive integer.
  --type
    optional    string    query    Statement type. If this parameter is left empty, all statement types are queried. The following log types are supported:
    - Warning
    - Error
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GaussDBforNoSQL ShowErrorLog --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDBforNoSQL ShowErrorLog --skeleton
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
    "end_time": "value",
    "limit": 1,
    "node_id": "value",
    "offset": 1,
    "start_time": "value",
    "type": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud GaussDBforNoSQL ShowErrorLog --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  error_log_list.[N].content
    string    Log content.
  error_log_list.[N].level
    string    Log level.
  error_log_list.[N].node_name
    string    Node name.
  error_log_list.[N].time
    string    UTC time when logs are generated.
  total_count
    integer    Total number of records.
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
  "total_count": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
