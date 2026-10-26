# UploadWarehouseAppIcon

Uploads an icon file to the application repository.

- Service: WorkspaceApp (WorkspaceApp)
- API Version: v1
- Request: `POST /v1/{{project_id}}/app-warehouse/apps/icon`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --data
    optional    file    formData    Application icon, in PNG format. Max. 8 KB.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud WorkspaceApp UploadWarehouseAppIcon --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud WorkspaceApp UploadWarehouseAppIcon --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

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

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud WorkspaceApp UploadWarehouseAppIcon --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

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
