# UploadPublisherIcon

Update publisher icon

- Service: CodeArtsPipeline (CodeArtsPipeline)
- API Version: v2
- Request: `POST /v1/{{domain_id}}/common/upload-publisher-icon`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --domain_id
    required    string    path    Domain ID
  --publisher_en_name
    required    string    query    Publisher Name
  --upload_file
    required    file    formData    File
```

## Examples

1. Run `hcloud CodeArtsPipeline UploadPublisherIcon --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsPipeline UploadPublisherIcon --skeleton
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
    "publisher_en_name": "value"
  }
}
```

```bash
hcloud CodeArtsPipeline UploadPublisherIcon --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
"/api/v1/ce8df55870164338a72d7e828a966a2a/common/get-plugin-icon?object_key=default-82960e8 ecd194e07bcb5e4e660b7439f-2023-08-03141751.png-ce8df55870164338a72d7e828a966a2a\u0026icon_type=publish"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
