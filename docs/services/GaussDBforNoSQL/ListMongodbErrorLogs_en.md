# ListMongodbErrorLogs

Query error logs of the GeminiDB Mongo database. You can search for logs by keyword.

- Service: GaussDBforNoSQL (GaussDBforNoSQL)
- API Version: v3
- Request: `POST /v3/{{project_id}}/mongodb/instances/{{instance_id}}/error-logs`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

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
  --keywords.[N]
    optional    array<string>    body    Search logs based on multiple keywords, which indicates that all keywords are matched at the same time.
    - A maximum of 10 keywords are supported.
    - Each keyword contains a maximum of 512 characters.
  --line_num
    optional    string    body    Serial number of a single log row. This parameter is not required for the first query but is required for the next query. You can obtain it from the return information of the last query.
    Note: This query starts with the next line_num log and does not include the current line_num log.
  --node_id
    optional    string    body    Node ID. The value is null, indicating all nodes that can be queried in the query instance.
    For details, see id in the data structure description of nodes field in the Query Instance List and Details interface "ListInstances".
  --severity
    optional    string    body    Log level. The value is null, indicating that logs of all log levels are queried.
```

## Examples

1. Run `hcloud GaussDBforNoSQL ListMongodbErrorLogs --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDBforNoSQL ListMongodbErrorLogs --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "end_time": "value",
    "keywords": [
      {}
    ],
    "limit": 1,
    "line_num": "value",
    "node_id": "value",
    "severity": "value",
    "start_time": "value"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud GaussDBforNoSQL ListMongodbErrorLogs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "error_logs": [
    {
      "line_num": "1595659490239433659",
      "log_time": "2023-01-09T12:55:39.398+0000",
      "node_id": "dfe41edcb2a1483c96ddf61cc0cee237no10",
      "node_name": "test_replica_node_1",
      "raw_message": "W TEST [test001] test error log",
      "severity": "Warning"
    }
  ]
}
```
### Error response example (HTTP default)

```json
{
  "error_code": "DBS.200001",
  "error_msg": "Parameter error."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
