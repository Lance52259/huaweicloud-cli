# ShowCrlData

Obtaining CRL Information

- Service: ManageOneOCHCS (ManageOneOCHCS)
- API Version: v1
- Request: `GET /rest/unify-cert/v3/crl/query`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --caName
    optional    string    query    CA name.
```

## Examples

```bash
hcloud ManageOneOCHCS ShowCrlData --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": {
    "crl": ""
  },
  "errorMsg": "success",
  "resultCode": "00000000"
}
```

## Common Error Codes

No built-in error code data for this service.
