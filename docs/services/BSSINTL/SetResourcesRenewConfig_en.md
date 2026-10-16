# SetResourcesRenewConfig

This API can be used to set a deduction date for auto-renewal of yearly/monthly resources and a same expiration date for renewed resources.

- Service: BSSINTL (BSSINTL)
- API Version: v2
- Request: `POST /v2/orders/subscriptions/resources/renew/config`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --config_name
    required    string    body    Attribute of resource renewal setting.DEDUCTION_DATE: setting a deduction date for auto-renewal EXPIRE_DATE: setting a renewal date
  --config_value
    required    string    body    Attribute value of resource renewal setting.
```

## Examples

```bash
hcloud BSSINTL SetResourcesRenewConfig --cli-profile=profileName --config_name=value --config_value=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  error_code
    string    Error code.
  error_msg
    string    Error description.
```

## Output Examples

### Successful response example (HTTP 200)

```json
"string"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
