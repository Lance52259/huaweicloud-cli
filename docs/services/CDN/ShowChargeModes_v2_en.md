# ShowChargeModes

This API is used to query the billing option.
- A single tenant can call this API five times per second.

- Service: CDN (CDN)
- API Version: v2
- Request: `GET /v1.0/cdn/charge/charge-modes`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --product_type
    required    string    query    **Definition**
    Acceleration type.
    **Constraints**
    N/A
    **Range**
    - **base**: basic acceleration
    **Default Value**
    N/A
  --service_area
    optional    string    query    **Definition**
    Service area.
    **Constraints**
    N/A
    **Range**
    - **mainland_china**: Chinese mainland
    - **outside_mainland_china**: outside the Chinese mainland
    **Default Value**
    **mainland_china**: Chinese mainland
  --status
    optional    string    query    **Definition**
    Billing option status.
    **Constraints**
    N/A
    **Range**
    - **active**: in effect
    - **upcoming**: pending effect
    **Default Value**
    **active**: in effect
```

## Examples

```bash
hcloud CDN ShowChargeModes/v2 --cli-profile=profileName --product_type=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  result
    array    **Definition**
    Result of querying the billing option.
    **Range**
    N/A
  result.{*}
    object    -
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "result": [
    {
      "{*}": {}
    }
  ]
}
```
### Error response example (HTTP 400)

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
