# TransferFile

Cloud storage file transfer and sharing

- Service: WorkspaceApp (WorkspaceApp)
- API Version: v1
- Request: `POST /v1/{{project_id}}/cloud-storages/actions/transfer-file`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --file_url
    required    string    body    URL of the file to be transferred.
  --transfer_type
    required    integer    body    Operation type. Options: **0**: from individual to shared; **1**: from shared to individual
  --user_name
    required    string    body    User ID of the sharer or recipient.
  --file_acc_code
    optional    string    body    File extraction code (used only for receiving files, which is obtained from the response body for file sharing).
  --file_code
    optional    string    body    File code (used only for receiving files, which is obtained from the response body for file sharing).
  --file_system_name
    optional    string    body    File system name.
  --target_file_url
    optional    string    body    URL of the target file.
```

## Examples

1. Run `hcloud WorkspaceApp TransferFile --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud WorkspaceApp TransferFile --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "file_acc_code": "value",
    "file_code": "value",
    "file_system_name": "value",
    "file_url": "value",
    "target_file_url": "value",
    "transfer_type": 1,
    "user_name": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud WorkspaceApp TransferFile --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  file_url
    string    URL of the file to be transferred.
  file_code
    string    File code.
  file_acc_code
    string    File extraction code.
  file_system_name
    string    File system name.
  folder_name
    string    Folder name.
```

## Output Examples

### Successful response example (HTTP 200)

```json
"string"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
