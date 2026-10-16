# UpdateAssetMeta

Modifies media file attributes

- Service: VOD (VOD)
- API Version: v1
- Request: `PUT /v1.0/{{project_id}}/asset/info`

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
  --category_id
    optional    integer    body    Media file category ID.
  --description
    optional    string    body    Media file description. The value cannot exceed 1024 characters.
  --tags
    optional    string    body    Media file label.
    
    Each label contains up to 16 characters and up to 16 labels are allowed.
    
    Use commas (,) to separate labels. The values are UTF-8-encoded.
  --title
    optional    string    body    Media file title. The value is UTF-8-encoded and contains a maximum of 128 characters.
```

## Examples

1. Run `hcloud VOD UpdateAssetMeta --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud VOD UpdateAssetMeta --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "asset_id": "value",
    "category_id": 1,
    "description": "value",
    "tags": "value",
    "title": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud VOD UpdateAssetMeta --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Error response example (HTTP 400)

```json
{
  "error_code": "VOD.10062",
  "error_msg": "Media asset or resource does not exist, please check."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
