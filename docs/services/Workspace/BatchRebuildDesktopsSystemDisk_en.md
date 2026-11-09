# BatchRebuildDesktopsSystemDisk

Recomposes desktop system disks in batches.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `POST /v2/{{project_id}}/desktops/rebuild`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --desktop_ids.[N]
    required    array<string>    body    Desktop IDs.
  --image_id
    required    string    body    Template ID.
  --image_type
    required    string    body    Image type.
    - **gold**: public image
    - **private**: private image
    - **market**: KooGallery image
  --delay_time
    optional    integer    body    Time reserved for users to save data during immediate recomposing (unit: minute).
  --encrypt_type
    optional    string    body    Encryption type.
    - **KEEP**: original encryption state retained
    - **UNENCRYPTED**: not encrypted
    - **ENCRYPTED**: encrypted (**kms_id** needs to be uploaded at the same time)
  --enterprise_project_id
    optional    string    body    Enterprise project ID, which is **0** by default.
  --handle_type
    optional    string    body    Processing type.
    - **ONLY_FOR_EXPAND**: only added desktops
    - **FOR_EXPAND_AND_IDLE**: added and idle desktops
    - **FOR_EXPAND_AND_ALL**: added and existing desktops
  --kms_id
    optional    string    body    Key ID. This parameter is mandatory when **encrypt_type** is set to **ENCRYPTED**.
  --message
    optional    string    body    Message sent to the user when a system disk recomposing task is delivered.
  --order_id
    optional    string    body    Order ID, which is used to recompose the system disk of a yearly/monthly-billed desktop. This parameter is mandatory when billed images are used.
  --os_type
    optional    string    body    OS type.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Workspace BatchRebuildDesktopsSystemDisk --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace BatchRebuildDesktopsSystemDisk --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "delay_time": 0,
    "desktop_ids": [
      {}
    ],
    "encrypt_type": "KEEP",
    "enterprise_project_id": "string",
    "handle_type": "string",
    "image_id": "string",
    "image_type": "string",
    "kms_id": "string",
    "message": "string",
    "order_id": "string",
    "os_type": "string"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Workspace BatchRebuildDesktopsSystemDisk --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  error_code
    string    Error code.
  error_msg
    string    Error message.
  error_detail
    string    Error details.
  encoded_authorization_message
    string    Encrypted detailed reason for rejection. You can call the API **decode-authorization-message** of STS to decrypt the reason.
  job_id
    string    ID of the system disk recomposing task.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "job_id": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
