# UploadAttachment

This API is used to upload an attachment to OBS.

- Service: SecMaster (SecMaster)
- API Version: v1
- Request: `POST /v1/{{project_id}}/workspaces/{{workspace_id}}/soc/attachment/upload`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --workspace_id
    required    string    path    **Definition**
    Workspace ID.
    **Range**
    N/A
  --uploadFile
    required    file    formData    Uploaded attachment.
  --fileType
    optional    string    formData    Fixed value. Currently, only **user_task** tasks are supported.
```

## Examples

1. Run `hcloud SecMaster UploadAttachment/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SecMaster UploadAttachment/v1 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "formData": {
    "fileType": "value",
    "uploadFile": "path/to/file"
  },
  "path": {
    "project_id": "value",
    "workspace_id": "value"
  }
}
```

```bash
hcloud SecMaster UploadAttachment/v1 --cli-profile=profileName --cli-jsonInput=request.json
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
  data.workspace_id
    string    ID of the current workspace.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "code": "00000000",
  "data": {
    "file_name": "test.doc",
    "id": "5d4157f4-4811-430c-9d69-25f3137cbc80",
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
