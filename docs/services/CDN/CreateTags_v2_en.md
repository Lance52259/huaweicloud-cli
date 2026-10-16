# CreateTags

This API is used to create a recourse tag.

- Service: CDN (CDN)
- API Version: v2
- Request: `POST /v1.0/cdn/configuration/tags`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --resource_id
    required    string    body    Resource ID.
      > Domain name ID.
  --tags.[N].key
    required    string    body    Tag key. The value can contain 1 to 128 UTF-8 characters, including letters, digits, spaces, and the following characters: _.:=+-@
  --tags.[N].value
    optional    string    body    Tag value. The value can contain up to 255 UTF-8 characters, including letters, digits, spaces, and the following characters: _.:=+-@
```

## Examples

```bash
hcloud CDN CreateTags/v2 --cli-profile=profileName --resource_id=value --tags.[N].key=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
