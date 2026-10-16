# ListHistoryTransactionExportTask

After the DAS historical transaction collection switch is turned on, the historical transaction export task list is queried.

- Service: DAS (DAS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/transaction/{{instance_id}}/get-export-task-list`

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
  --limit
    optional    integer    query    Number of records displayed on each page. The default value is **20** and the maximum value is **100**.
  --offset
    optional    integer    query    If **offset** is set to *N*, the resource query starts from the *N*+1 piece of data. **0**, indicating that the query starts from the first piece of data. The value cannot be a negative number.
```

## Examples

1. Run `hcloud DAS ListHistoryTransactionExportTask --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DAS ListHistoryTransactionExportTask --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1
  }
}
```

```bash
hcloud DAS ListHistoryTransactionExportTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  total
    integer    Export the total size of the task list
  task_list.[N].task_id
    integer    Export task id
  task_list.[N].instance_id
    string    Instance Id
  task_list.[N].task_status
    integer    Task status
  task_list.[N].start_time
    integer    Start time of export task
  task_list.[N].end_time
    integer    End time of export task
  task_list.[N].create_at
    integer    Creation time of export task
  task_list.[N].export_line_num
    integer    The number of export record rows
  task_list.[N].download_url
    string    Download link for the OBS export file
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "task_list": [
    {
      "create_at": 1758522640172,
      "end_time": 1758522650338,
      "export_line_num": 100,
      "instance_id": "2154f176174041c68187401a968faa41in01",
      "start_time": 1758522650001,
      "task_id": 1,
      "task_status": 3
    },
    {
      "create_at": 1758522640173,
      "end_time": 1758522650339,
      "export_line_num": 200,
      "instance_id": "2154f176174041c68187401a968faa41in01",
      "start_time": 1758522650002,
      "task_id": 2,
      "task_status": 3
    }
  ],
  "total": 2
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
