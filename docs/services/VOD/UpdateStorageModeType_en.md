# UpdateStorageModeType

Modifies the cold storage scope of a media asset.

By default, cold storage applies to the source and output media files. You can also apply cold storage only to the source media file.

- Service: VOD (VOD)
- API Version: v1
- Request: `PUT /v1/{{project_id}}/asset/storage-mode-type`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Sdk-Date
    optional    string    header    Time when the request is sent. This parameter is mandatory for AK/SK authentication.
  --storage_mode_type
    optional    string    body    Cold storage mode.
    Options:
    - **WHOLE**: Cold storage applies to both the source and transcoded media files.
    - **ORIGIN**: Cold storage applies only to the source media file.
```

## Examples

```bash
hcloud VOD UpdateStorageModeType --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Error response example (HTTP 400)

```json
{
  "error_code": "VOD.10053",
  "error_msg": "The request parameter is illegal, illegal field: {xx}."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
