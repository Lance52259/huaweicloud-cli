# DeleteVendorAccount

Add a cloud service provider account, and you can delete it when it is no longer needed.

- Service: COC (COC)
- API Version: v1
- Request: `DELETE /v1/vendor-account/{{id}}`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --id
    required    string    path    Unique ID
```

## Examples

```bash
hcloud COC DeleteVendorAccount --cli-profile=profileName --id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  data
    string    UUID assigned by CloudCMDB
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
