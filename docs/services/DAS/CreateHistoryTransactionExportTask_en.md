# CreateHistoryTransactionExportTask

After the DAS historical transaction collection switch is turned on, it supports the creation of a one-time export task for historical transaction data within a specified time range.

- Service: DAS (DAS)
- API Version: v3
- Request: `POST /v3/{{project_id}}/transaction/{{instance_id}}/create-export-task`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Request language type
  --instance_id
    required    string    path    Instance ID
  --bucket_name
    required    string    body    OBS bucket name
  --end_at
    required    integer    body    End time, which is in the format of unix_timestamp. The unit is millisecond.
  --start_at
    required    integer    body    Start time, which is in the format of unix_timestamp. The unit is millisecond.
  --file_path
    optional    string    body    OBS file path
  --last_sec_max
    optional    integer    body    Upper limit of duration
  --last_sec_min
    optional    integer    body    Lower limit of duration
  --order
    optional    string    body    sort filed
  --order_by
    optional    string    body    Sorting order(asc|desc)
  --time_zone
    optional    string    body    Time zone
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DAS CreateHistoryTransactionExportTask --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DAS CreateHistoryTransactionExportTask --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "bucket_name": "string",
    "end_at": 0,
    "file_path": "string",
    "last_sec_max": 0,
    "last_sec_min": 0,
    "order": "collectTime",
    "order_by": "asc",
    "start_at": 0,
    "time_zone": "string"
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
hcloud DAS CreateHistoryTransactionExportTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  task_id
    integer    Export task id
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "task_id": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
