# ConfirmAssetUpload

Notifies VOD of the media file upload status after the media file is uploaded by part, indicating that the media file has been uploaded.

- Service: VOD (VOD)
- API Version: v1
- Request: `POST /v1.0/{{project_id}}/asset/status/uploaded`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Sdk-Date
    optional    string    header    Time when the request is sent. This parameter is mandatory for AK/SK authentication.
  --asset_id
    required    string    body    Media file ID.
  --status
    required    string    body    Upload status
    
    Possible values:
    - CREATED: The file has been created.
    - FAILED: The creation task failed.
    - CANCELLED: The creation task is canceled.
```

## Examples

```bash
hcloud VOD ConfirmAssetUpload --cli-profile=profileName --project_id=value --asset_id=value --status=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  asset_id
    string    Media file ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "asset_id": "f488337c31c8e4622f1590735b134c65"
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "VOD.10062",
  "error_msg": "Media asset or resource does not exist, please check."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
