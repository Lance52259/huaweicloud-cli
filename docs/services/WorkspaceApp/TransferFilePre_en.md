# TransferFilePre

Pre-transfers a file. An available file path is returned before the recipient receives the file.

- Service: WorkspaceApp (WorkspaceApp)
- API Version: v1
- Request: `POST /v1/{{project_id}}/cloud-storages/actions/pre-transfer-file`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --file_acc_code
    required    string    body    File extraction code.
  --file_code
    required    string    body    File code.
  --file_name
    required    string    body    Name of the file to be transferred, excluding the full path.
  --user_name
    required    string    body    User ID of the sharer or recipient.
  --file_system_name
    optional    string    body    File system name.
```

## Examples

1. Run `hcloud WorkspaceApp TransferFilePre --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud WorkspaceApp TransferFilePre --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "file_acc_code": "value",
    "file_code": "value",
    "file_name": "value",
    "file_system_name": "value",
    "user_name": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud WorkspaceApp TransferFilePre --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  target_file_url
    string    URL of the file to be transferred.
  file_system_name
    string    File system name.
  folder_name
    string    User-defined folder name.
```

## Output Examples

### Successful response example (HTTP 200)

```json
"string"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
