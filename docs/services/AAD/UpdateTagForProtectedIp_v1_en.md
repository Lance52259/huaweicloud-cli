# UpdateTagForProtectedIp

Updating Tag For Protected Ip

- Service: AAD (AAD)
- API Version: v1
- Request: `PUT /v1/cnad/protected-ips/tags`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --id
    required    string    body    the id of protected ip
  --tag
    required    string    body    tag
```

## Examples

```bash
hcloud AAD UpdateTagForProtectedIp/v1 --cli-profile=profileName --id=value --tag=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
