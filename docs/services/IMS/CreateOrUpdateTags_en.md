# CreateOrUpdateTags

This API is used to add a tag to an image or modify a tag of an image. With tags, you can manage easily the images.

- Service: IMS (IMS)
- API Version: v2
- Request: `PUT /v1/cloudimages/tags`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud IMS CreateOrUpdateTags --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud IMS CreateOrUpdateTags --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "image_id": "string",
    "image_tag": {
      "key": "string",
      "value": "string"
    },
    "tag": "string"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud IMS CreateOrUpdateTags --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
