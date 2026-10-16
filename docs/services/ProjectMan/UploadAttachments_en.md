# UploadAttachments

Upload Work Item Attachments

- Service: ProjectMan (ProjectMan)
- API Version: v4
- Request: `POST /v4/projects/{{project_id}}/issues/{{issue_id}}/attachments/upload`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --issue_id
    required    string    path    Identifies a work item.
  --attachment
    required    file    formData    Attachment file. The maximum size is 50 MB.
```

## Examples

1. Run `hcloud ProjectMan UploadAttachments --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ProjectMan UploadAttachments --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "formData": {
    "attachment": "path/to/file"
  },
  "path": {
    "issue_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud ProjectMan UploadAttachments --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  id
    integer    Association ID
  issue_id
    integer    Identifies a work item.
  project_id
    string    Project ID
  disk_filename
    string    Storage name of the cloud disk
  file_name
    string    File name
  size
    string    File size
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "disk_filename": "string",
  "file_name": "string",
  "id": 0,
  "issue_id": 0,
  "project_id": "string",
  "size": "string"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "PM.00000001",
  "error_msg": "Parameter error."
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "DEV.00000003",
  "error_msg": "The authentication information has expired."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
