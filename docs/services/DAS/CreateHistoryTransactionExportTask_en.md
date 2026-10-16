# CreateHistoryTransactionExportTask

After the DAS historical transaction collection switch is turned on, it supports the creation of a one-time export task for historical transaction data within a specified time range.

- Service: DAS (DAS)
- API Version: v3
- Request: `POST /v3/{{project_id}}/transaction/{{instance_id}}/create-export-task`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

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

1. Run `hcloud DAS CreateHistoryTransactionExportTask --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DAS CreateHistoryTransactionExportTask --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "bucket_name": "value",
    "end_at": 1,
    "file_path": "value",
    "last_sec_max": 1,
    "last_sec_min": 1,
    "order": "value",
    "order_by": "value",
    "start_at": 1,
    "time_zone": "value"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud DAS CreateHistoryTransactionExportTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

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
