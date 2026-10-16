# UploadBasicPlugin

Upload Basic Plugin

- Service: CodeArtsPipeline (CodeArtsPipeline)
- API Version: v2
- Request: `POST /v3/{{domain_id}}/extension/upload`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --domain_id
    required    string    path    Domain ID
  --business_type
    required    string    query    Business Type
  --plugin_name
    required    string    query    Plugin Name
  --upload_file
    required    file    formData    -
```

## Examples

1. Run `hcloud CodeArtsPipeline UploadBasicPlugin --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsPipeline UploadBasicPlugin --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "formData": {
    "upload_file": "path/to/file"
  },
  "path": {
    "domain_id": "value"
  },
  "query": {
    "business_type": "value",
    "plugin_name": "value"
  }
}
```

```bash
hcloud CodeArtsPipeline UploadBasicPlugin --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
true
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
