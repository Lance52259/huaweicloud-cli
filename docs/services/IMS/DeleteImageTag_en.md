# DeleteImageTag

This API is used to delete a specified tag from an image.

- Service: IMS (IMS)
- API Version: v2
- Request: `DELETE /v2/{{project_id}}/images/{{image_id}}/tags/{{key}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --image_id
    required    string    path    Specifies the image ID.
  --key
    required    string    path    Specifies the key of the tag to be deleted.
```

## Examples

```bash
hcloud IMS DeleteImageTag --cli-profile=profileName --project_id=value --image_id=value --key=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
