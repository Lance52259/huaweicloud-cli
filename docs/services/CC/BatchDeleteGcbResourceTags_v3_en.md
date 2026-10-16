# BatchDeleteGcbResourceTags

This API is used to delete tags from a global connection bandwidth.

- Service: CC (CC)
- API Version: v3
- Request: `POST /v3/gcb/{{resource_id}}/tags/delete`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --resource_id
    required    string    path    Unique identifier of a resource.
  --tags.[N].key
    required    string    body    Tag key.
  --tags.[N].value
    required    string    body    Tag value.
```

## Examples

```bash
hcloud CC BatchDeleteGcbResourceTags/v3 --cli-profile=profileName --resource_id=value --tags.[N].key=value --tags.[N].value=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
