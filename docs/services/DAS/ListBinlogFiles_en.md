# ListBinlogFiles

Query binlog file list

- Service: DAS (DAS)
- API Version: v3
- Request: `POST /v3/{{project_id}}/connections/{{connection_id}}/binlog-parse/list-file`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --connection_id
    required    string    path    Connection ID
  --binlog_type
    required    string    body    binlog type
  --cur_page
    optional    integer    body    Current page
  --end_time
    optional    integer    body    End time
  --per_page
    optional    integer    body    Page size
  --start_time
    optional    integer    body    Start time
```

## Examples

1. Run `hcloud DAS ListBinlogFiles --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DAS ListBinlogFiles --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "binlog_type": "value",
    "cur_page": 1,
    "end_time": 1,
    "per_page": 1,
    "start_time": 1
  },
  "path": {
    "connection_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud DAS ListBinlogFiles --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  total
    integer    Total count
  file_list.[N].file_name
    string    File name
  file_list.[N].backup_id
    string    Backup ID
  file_list.[N].file_size
    integer    File size
  file_list.[N].task_info.id
    integer    Task ID
  file_list.[N].task_info.gmt_create
    integer    Task creation time, in milliseconds
  file_list.[N].task_info.gmt_modified
    integer    Task modification time, in milliseconds
  file_list.[N].task_info.tenant_id
    string    Tenant ID
  file_list.[N].task_info.tenant_name
    string    Tenant name
  file_list.[N].task_info.user_id
    string    User ID
  file_list.[N].task_info.user_name
    string    User name
  file_list.[N].task_info.connection_id
    string    Connection ID
  file_list.[N].task_info.binlog_type
    string    binlog type
  file_list.[N].task_info.file_name
    string    binlogFile name
  file_list.[N].task_info.backup_id
    string    Backup file ID
  file_list.[N].task_info.status
    integer    Task status
  file_list.[N].task_info.err_msg
    string    Error message
  file_list.[N].begin_time
    string    binlog file Start time
  file_list.[N].end_time
    string    binlog file End time
```

## Output Examples

### Successful response example (HTTP 200)

```json
"string"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
