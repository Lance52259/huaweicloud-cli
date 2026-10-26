# UploadPluginIcon

Update plugin icon

- Service: CodeArtsPipeline (CodeArtsPipeline)
- API Version: v2
- Request: `POST /v1/{{domain_id}}/common/upload-plugin-icon`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --domain_id
    required    string    path    Domain ID
  --plugin_name
    required    string    query    -
  --upload_file
    required    file    formData    File
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CodeArtsPipeline UploadPluginIcon --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsPipeline UploadPluginIcon --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "formData": {
    "upload_file": "path/to/file"
  },
  "path": {
    "domain_id": "value"
  },
  "query": {
    "plugin_name": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CodeArtsPipeline UploadPluginIcon --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
"/api/v1/ce8df55870164338a72d7e828a966a2a/common/get-plugin-icon?object_key=apie_test-3 a9aa612ab8747898c8b2832561d6751-2023-08-03141751.png-ce8df55870164338a72d7e828a966a2a\u0026icon_type=plugin"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
