# ShowBinlogTaskInfo

View binlog parsing task details

- Service: DAS (DAS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/connections/{{connection_id}}/binlog-parse/get-task-info`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --connection_id
    required    string    path    Connection ID
  --task_id
    required    integer    query    Task ID
```

## Examples

```bash
hcloud DAS ShowBinlogTaskInfo --cli-profile=profileName --project_id=value --connection_id=value --task_id=1
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  id
    integer    Parsing task ID
  gmt_create
    integer    Task creation time, in milliseconds
  gmt_modified
    integer    Task modified time, in milliseconds
  tenant_id
    string    Tenant ID
  tenant_name
    string    Tenant name
  user_id
    string    User ID
  user_name
    string    User name
  connection_id
    string    Connection ID
  binlog_type
    string    binlog type
  file_name
    string    binlogFile name
  position
    string    binlog file Parsing Location
  status
    integer    Task status
  err_msg
    string    Error message
```

## Output Examples

### Successful response example (HTTP 200)

```json
"string"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
