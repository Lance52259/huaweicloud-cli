# GlanceCreateTag

This API is used to add a custom tag to an image. With tags, you can manage easily the images.

- Service: IMS (IMS)
- API Version: v2
- Request: `PUT /v2/images/{{image_id}}/tags/{{tag}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --image_id
    required    string    path    Specifies the image ID.
  --tag
    required    string    path    Specifies the tag to be added.The character string cannot contain equal signs (=).
```

## Examples

```bash
hcloud IMS GlanceCreateTag --cli-profile=profileName --image_id=value --tag=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
