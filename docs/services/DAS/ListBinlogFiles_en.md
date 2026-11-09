# ListBinlogFiles

Query binlog file list

- Service: DAS (DAS)
- API Version: v3
- Request: `POST /v3/{{project_id}}/connections/{{connection_id}}/binlog-parse/list-file`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DAS ListBinlogFiles --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DAS ListBinlogFiles --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "binlog_type": "latest",
    "cur_page": 1,
    "end_time": 1641081599000,
    "per_page": 10,
    "start_time": 1640995200000
  },
  "path": {
    "connection_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DAS ListBinlogFiles --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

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
