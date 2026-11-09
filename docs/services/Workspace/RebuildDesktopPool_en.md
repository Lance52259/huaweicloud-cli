# RebuildDesktopPool

Recompose the system disk of a desktop pool.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `POST /v2/{{project_id}}/desktop-pools/{{pool_id}}/rebuild`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --pool_id
    required    string    path    Specifies the desktop pool ID.
  --image_id
    required    string    body    Template ID.
  --delay_time
    optional    integer    body    Time reserved for users to save data during immediate recomposing (unit: minute).
  --desktop_ids.[N]
    optional    array<string>    body    Desktop ID.
  --encrypt_type
    optional    string    body    Encryption type.
    - **KEEP**: original encryption state retained
    - **UNENCRYPTED**: not encrypted
    - **ENCRYPTED**: encrypted (**kms_id** needs to be uploaded at the same time)
  --handle_type
    optional    string    body    Processing type.
    - **ONLY_FOR_EXPAND**: only added desktops
    - **FOR_EXPAND_AND_IDLE**: added and idle desktops
    - **FOR_EXPAND_AND_ALL**: added and existing desktops
  --image_type
    optional    string    body    Image type.
  --is_fix
    optional    boolean    body    Indicates whether to repair desktops whose image IDs are different from those in the desktop pool. This parameter is used to repair desktops whose image IDs are different from those in the desktop pool when the desktop pool fails to switch images.
  --kms_id
    optional    string    body    Key ID. This parameter is mandatory when **encrypt_type** is set to **ENCRYPTED**.
  --message
    optional    string    body    Message sent to a user when a system disk recomposing task is delivered.
  --os_type
    optional    string    body    OS type.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Workspace RebuildDesktopPool --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace RebuildDesktopPool --skeleton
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
    "handle_type": "ONLY_FOR_EXPAND",
    "image_id": "string",
    "image_type": "string",
    "is_fix": true,
    "kms_id": "string",
    "message": "string",
    "os_type": "string"
  },
  "path": {
    "pool_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Workspace RebuildDesktopPool --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  job_id
    string    Specifies the ID of the general task for recomposing the system disk.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "job_id": "abc85365-0b2e-4b4f-a091-f7db72072d4b"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
