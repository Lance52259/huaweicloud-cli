# ShowAttachment

This API is used to obtain attachment details.

- Service: SecMaster (SecMaster)
- API Version: v1
- Request: `GET /v1/{{project_id}}/workspaces/{{workspace_id}}/soc/attachment/{{attach_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --attach_id
    required    string    path    Attachment ID.
  --workspace_id
    required    string    path    **Definition**
    Workspace ID.
    **Range**
    N/A
```

## Examples

```bash
hcloud SecMaster ShowAttachment/v1 --cli-profile=profileName --project_id=value --attach_id=value --workspace_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  code
    string    Error code.
  message
    string    Error message.
  success
    boolean    Request status.
  request_id
    string    Request ID.
  data.id
    string    Attachment ID.
  data.file_name
    string    Attachment name.
  data.file_folder
    string    Folder.
  data.workspace_id
    string    ID of the current workspace.
  data.creator_id
    string    Creator ID.
  data.creator_name
    string    Creator name.
  data.create_time
    string    Creation time.
  data.update_time
    string    Update time.
  data.modifier_id
    string    Modifier ID.
  data.modifier_name
    string    Modifier name.
  data.is_deleted
    string    Whether to delete.
  data.storage_type
    string    Storage type.
  data.storage_url
    string    Storage URL.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "code": "00000000",
  "data": {
    "create_time": "2024-06-19T19:29:02.000Z+0800",
    "creator_id": "r00000001",
    "creator_name": "r00000001",
    "file_folder": "component/1a9e0d32-8b2b-43cb-9d30-8eefda1c8021/",
    "file_name": "test.doc",
    "id": "5d4157f4-4811-430c-9d69-25f3137cbc80",
    "is_deleted": "true",
    "modifier_id": "r00000001",
    "modifier_name": "r00000001",
    "storage_type": "obs",
    "storage_url": "obs",
    "update_time": "2024-06-19T19:29:02.000Z+0800",
    "workspace_id": "909494e3-558e-46b6-a9eb-07a8e18ca624"
  },
  "message": "message",
  "request_id": "xxxxxx",
  "success": true
}
```
### Error response example (HTTP 400)

```json
{
  "code": "SecMaster.20040001",
  "message": "Parameter error."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
