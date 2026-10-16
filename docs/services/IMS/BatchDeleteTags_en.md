# BatchDeleteTags

This API is used to delete tags from an image in batches.

- Service: IMS (IMS)
- API Version: v2
- Request: `DELETE /v1/{{project_id}}/cloudimages/{{image_id}}/tags/delete`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --image_id
    required    string    path    Specifies the image ID.
  --tags.[N].key
    required    string    body    Specifies the tag key.
  --tags.[N].value
    required    string    body    Specifies the tag value.
```

## Examples

```bash
hcloud IMS BatchDeleteTags --cli-profile=profileName --project_id=value --image_id=value --tags.[N].key=value --tags.[N].value=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
