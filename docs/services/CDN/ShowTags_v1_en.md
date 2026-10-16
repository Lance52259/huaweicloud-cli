# ShowTags

This API is used to list resource tags.

- Service: CDN (CDN)
- API Version: v1
- Request: `GET /v1.0/cdn/configuration/tags`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --resource_id
    required    string    query    Resource ID.
```

## Examples

```bash
hcloud CDN ShowTags/v1 --cli-profile=profileName --resource_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  tags.[N].key
    string    Tag key. The value can contain 1 to 128 UTF-8 characters, including letters, digits, spaces, and the following characters: _.:=+-@
  tags.[N].value
    string    Tag value. The value can contain up to 255 UTF-8 characters, including letters, digits, spaces, and the following characters: _.:=+-@
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "tags": []
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
