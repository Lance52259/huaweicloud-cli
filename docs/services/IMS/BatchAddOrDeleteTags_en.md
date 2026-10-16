# BatchAddOrDeleteTags

This API is used to add tags to, update tags of, or delete tags from an image in batches.

- Service: IMS (IMS)
- API Version: v2
- Request: `POST /v2/{{project_id}}/images/{{image_id}}/tags/action`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --image_id
    required    string    path    Specifies the image ID.
  --action
    required    string    body    Specifies the tag operation to be performed. The value is case sensitive and can be create or delete. create indicates that tags will be added or updated, while delete indicates that tags will be deleted.
  --tags.[N].key
    required    string    body    Specifies the tag key.
  --tags.[N].value
    required    string    body    Specifies the tag value.
```

## Examples

1. Run `hcloud IMS BatchAddOrDeleteTags --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud IMS BatchAddOrDeleteTags --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "action": "value",
    "tags": [
      {
        "key": "value",
        "value": "value"
      }
    ]
  },
  "path": {
    "image_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud IMS BatchAddOrDeleteTags --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
