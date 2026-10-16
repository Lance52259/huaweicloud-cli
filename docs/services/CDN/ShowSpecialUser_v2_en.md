# ShowSpecialUser

This API is used to query the special CDN configurations of a tenant.

- Service: CDN (CDN)
- API Version: v2
- Request: `GET /v1.0/cdn/statistics/special-user`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
```

## Examples

```bash
hcloud CDN ShowSpecialUser/v2 --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "bhc": 0,
  "c": 0,
  "ces_report_site": 0,
  "cy": 0,
  "exp5": 1,
  "exp_agy": 0,
  "float": 0,
  "flux_metric": 1024,
  "h6": 0,
  "is_month_m5": 1,
  "is_show_up_bw": 1,
  "m1": 1,
  "metric": 1000,
  "pi": 0,
  "sc": 0,
  "status": 0
}
```
### Error response example (HTTP default)

```json
{
  "error": {
    "error_code": "CDN.0001",
    "error_msg": "Parameter error."
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
