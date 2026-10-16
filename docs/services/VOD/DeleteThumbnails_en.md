# DeleteThumbnails

This API is used to delete the snapshots of a media asset. A maximum of 10 snapshots can be deleted at a time.


- Service: VOD (VOD)
- API Version: v1
- Request: `DELETE /v1/{{project_id}}/asset/thumbnails`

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
    optional    string    query    Media asset ID.
  --task_id
    optional    array<string>    query    Deleting snapshots generated in a specified task. A maximum of 10 snapshots can be deleted at a time.
```

## Examples

1. Run `hcloud VOD DeleteThumbnails --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud VOD DeleteThumbnails --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "asset_id": "value",
    "task_id": [
      "value1"
    ]
  }
}
```

```bash
hcloud VOD DeleteThumbnails --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  delete_result_array.[N].asset_id
    string    ID of the media asset whose snapshots are deleted.
  delete_result_array.[N].task_id
    string    ID of the task for deleting the snapshots.
  delete_result_array.[N].status
    string    Deletion status.
    
    Options:
    - **DELETED**
    - **FAILED**
    - **UNKNOW**
```

## Output Examples

### Successful response example (HTTP 200)

```json
"string"
```
### Error response example (HTTP 400)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
