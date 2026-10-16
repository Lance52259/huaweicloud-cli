# RebuildDesktopPool

Recompose the system disk of a desktop pool.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `POST /v2/{{project_id}}/desktop-pools/{{pool_id}}/rebuild`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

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

1. Run `hcloud Workspace RebuildDesktopPool --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace RebuildDesktopPool --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "delay_time": 1,
    "desktop_ids": [
      {}
    ],
    "encrypt_type": "value",
    "handle_type": "value",
    "image_id": "value",
    "image_type": "value",
    "is_fix": true,
    "kms_id": "value",
    "message": "value",
    "os_type": "value"
  },
  "path": {
    "pool_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud Workspace RebuildDesktopPool --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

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
