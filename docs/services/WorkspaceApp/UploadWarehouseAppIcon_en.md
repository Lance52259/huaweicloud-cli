# UploadWarehouseAppIcon

Uploads an icon file to the application repository.

- Service: WorkspaceApp (WorkspaceApp)
- API Version: v1
- Request: `POST /v1/{{project_id}}/app-warehouse/apps/icon`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --data
    optional    file    formData    Application icon, in PNG format. Max. 8 KB.
```

## Examples

1. Run `hcloud WorkspaceApp UploadWarehouseAppIcon --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud WorkspaceApp UploadWarehouseAppIcon --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "formData": {
    "data": "path/to/file"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud WorkspaceApp UploadWarehouseAppIcon --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  appicon_store_path
    string    Address of the icon file in the OBS bucket with CDN acceleration.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "appicon_store_path": "http://workspace-apps-alpha.obs.cn-nor***huaweicloud.com/IUD21dTJ9kfrDSaKY4WanQZrqH4zjmS3/warehouse/app_icon/1715006247.png"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
