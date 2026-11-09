# TransferFile

Cloud storage file transfer and sharing

- Service: WorkspaceApp (WorkspaceApp)
- API Version: v1
- Request: `POST /v1/{{project_id}}/cloud-storages/actions/transfer-file`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud WorkspaceApp TransferFile --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud WorkspaceApp TransferFile --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "file_acc_code": "1231231324",
    "file_code": "1231231324",
    "file_system_name": "b3253213-f9ab-48c5-9d4e-2c4dfd995b84",
    "file_url": "https://1231231324",
    "target_file_url": "My Files/downloads/",
    "transfer_type": 0,
    "user_name": "user001"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud WorkspaceApp TransferFile --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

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
{
  "file_acc_code": 1231231324,
  "file_code": 1231231324,
  "file_system_name": "b3253213-f9ab-48c5-9d4e-2c4dfd995b84",
  "file_url": "https://1231231324",
  "folder_name": "test"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
