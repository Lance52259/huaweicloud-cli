# DeleteAssets

Deletes a media file

- Service: VOD (VOD)
- API Version: v1
- Request: `DELETE /v1.0/{{project_id}}/asset`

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
    required    array<string>    query    Media file ID. Multiple media files can be deleted at a time. Use commas (,) to separate them during batch deletion.
  --delete_type
    optional    string    query    Deletion type. When the value is origin, only the source file is deleted and the transcoded file is retained.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud VOD DeleteAssets --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud VOD DeleteAssets --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "asset_id": [
      "value1"
    ],
    "delete_type": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud VOD DeleteAssets --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  delete_result_array.[N].asset_id
    string    Media file ID.
  delete_result_array.[N].status
    string    Deletion status.
    
    Possible values:
    - DELETED
    - FAILED: File deletion failed.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "delete_result_array": [
    {
      "asset_id": "f488337c31c8e4622f1590735b134c65",
      "status": "DELETED"
    }
  ]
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
