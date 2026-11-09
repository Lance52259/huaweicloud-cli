# TransferFilePre

Pre-transfers a file. An available file path is returned before the recipient receives the file.

- Service: WorkspaceApp (WorkspaceApp)
- API Version: v1
- Request: `POST /v1/{{project_id}}/cloud-storages/actions/pre-transfer-file`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud WorkspaceApp TransferFilePre --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud WorkspaceApp TransferFilePre --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "file_acc_code": "1a2Iu1qe",
    "file_code": "4323sd2sa7d11as151da1sd26",
    "file_name": "study.txt",
    "file_system_name": "b3253213-f9ab-48c5-9d4e-2c4dfd995b84",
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
hcloud WorkspaceApp TransferFilePre --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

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
{
  "file_system_name": "b3253213-f9ab-48c5-9d4e-2c4dfd995b84",
  "folder_name": "user001",
  "target_file_url": "https://1231231324"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
