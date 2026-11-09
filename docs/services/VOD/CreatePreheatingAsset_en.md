# CreatePreheatingAsset

After media files are published, you can call this API to request CDN for media file pre-loading by ID or URL. Upon the first request, the CDN caches the requested media file for faster download and better user experience. One tenant can pre-load a maximum of 1,000 media files per day.

- Service: VOD (VOD)
- API Version: v1
- Request: `POST /v1.0/{{project_id}}/asset/preheating`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Sdk-Date
    optional    string    header    Time when the request is sent. This parameter is mandatory for AK/SK authentication.
  --asset_id
    optional    string    body    ID of a published media file
  --urls.[N]
    optional    array<string>    body    Streaming URL list of published media files. A maximum of 10 URLs can be pre-loaded at a time.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud VOD CreatePreheatingAsset --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud VOD CreatePreheatingAsset --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "asset_id": "string",
    "urls": [
      {}
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud VOD CreatePreheatingAsset --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 202) fields:

```text
  task_id
    string    ID of a pre-loading task.
```

## Output Examples

### Successful response example (HTTP 202)

```json
{
  "task_id": "5199337c31c8e4622f1590735b13a263"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "VOD.10053",
  "error_msg": "The request parameter is illegal, illegal field: {xx}."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
