# CreateOrUpdateTags

This API is used to add a tag to an image or modify a tag of an image. With tags, you can manage easily the images.

- Service: IMS (IMS)
- API Version: v2
- Request: `PUT /v1/cloudimages/tags`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --image_id
    required    string    body    Specifies the image ID.
  --image_tag.key
    optional    string    body    Specifies the tag key.
  --image_tag.value
    optional    string    body    Specifies the tag value.
  --tag
    optional    string    body    Specifies the tag.
    Use either tag or image_tag.
```

## Examples

1. Run `hcloud IMS CreateOrUpdateTags --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud IMS CreateOrUpdateTags --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "image_id": "value",
    "image_tag": {
      "key": "value",
      "value": "value"
    },
    "tag": "value"
  }
}
```

```bash
hcloud IMS CreateOrUpdateTags --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
