# ListTrustServiceStatus

This API is used to retrieve the status of a trusted service.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/setting/account/trusted-services`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --X-Security-Token
    optional    string    header    Security token (session token) of your temporary security credentials. If a temporary security credential is used, this header is required.
```

## Examples

```bash
hcloud HSS ListTrustServiceStatus --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  trusted_services_enabled
    boolean    **Definition**
    Trustworthy service status.
    **Range**
    - **true**: yes
    - **false**: no
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "trusted_services_enabled": true
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
