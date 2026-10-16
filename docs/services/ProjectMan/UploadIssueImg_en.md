# UploadIssueImg

Uploading an image

- Service: ProjectMan (ProjectMan)
- API Version: v4
- Request: `POST /v2/{{project_id}}/img`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --file
    required    file    formData    GIF Files
```

## Examples

1. Run `hcloud ProjectMan UploadIssueImg --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ProjectMan UploadIssueImg --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "formData": {
    "file": "path/to/file"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud ProjectMan UploadIssueImg --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  img_id
    string    Specifies the image ID.
  img_url
    string    The image URL v1 is changed to v3 as the image download request.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "img_id": 1,
  "img_url": "/v1/upload/0792b7d26cb74bd799cbae80063dc74a/202006/1591339394752881984.gif"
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
