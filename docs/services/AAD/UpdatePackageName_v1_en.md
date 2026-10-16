# UpdatePackageName

Updating Package's Name

- Service: AAD (AAD)
- API Version: v1
- Request: `PUT /v1/cnad/packages/{{package_id}}/name`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --package_id
    required    string    path    package id
  --name
    required    string    body    package name
```

## Examples

```bash
hcloud AAD UpdatePackageName/v1 --cli-profile=profileName --package_id=value --name=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
