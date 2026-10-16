# CreateBinlogTask

Create binlog parsing task

- Service: DAS (DAS)
- API Version: v3
- Request: `POST /v3/{{project_id}}/connections/{{connection_id}}/binlog-parse/create-task`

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
  --file_name
    required    string    body    binlogFile name
  --backup_id
    optional    string    body    Archive ID
```

## Examples

1. Run `hcloud DAS CreateBinlogTask --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DAS CreateBinlogTask --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "backup_id": "value",
    "binlog_type": "value",
    "file_name": "value"
  },
  "path": {
    "connection_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud DAS CreateBinlogTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  id
    integer    Task ID
  gmt_create
    integer    Task creation time, in milliseconds
  gmt_modified
    integer    Task modification time, in milliseconds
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
  backup_id
    string    Backup file ID
  status
    integer    Task status
```

## Output Examples

### Successful response example (HTTP 200)

```json
"string"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
