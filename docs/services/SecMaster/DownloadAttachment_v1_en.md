# DownloadAttachment

This API is used to download an attachment from OBS.

- Service: SecMaster (SecMaster)
- API Version: v1
- Request: `GET /v1/{{project_id}}/workspaces/{{workspace_id}}/soc/attachment/{{attach_id}}/download`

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
hcloud SecMaster DownloadAttachment/v1 --cli-profile=profileName --project_id=value --attach_id=value --workspace_id=value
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
  data
    string    OBS download address of the attachment.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "code": "00000000",
  "data": "https//{endpoint}/*****",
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
