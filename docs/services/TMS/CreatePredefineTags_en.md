# CreatePredefineTags

This API is used to create a predefined tag. Users can add predefined tags to resources. This API supports idempotency and batch processing. 

- Service: TMS (TMS)
- API Version: v1
- Request: `POST /v1.0/predefine_tags/action`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --action
    required    string    body    Specifies the operation to be performed, which is case sensitive and can be create.
  --tags.[N].key
    required    string    body    Specifies the tag key. A tag key can contain a maximum of 36 characters, Only letters, digits, hyphens (-), and underscores (_) are allowed.
  --tags.[N].value
    required    string    body    Specifies the tag value. A tag value can contain a maximum of 43 characters and can be an empty string. Only letters, digits, periods (.), hyphens (-), and underscores (_) are allowed.
```

## Examples

```bash
hcloud TMS CreatePredefineTags --cli-profile=profileName --action=value --tags.[N].key=value --tags.[N].value=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
