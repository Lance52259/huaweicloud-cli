# SetChargeModes

This API is used to configure the billing option.
- A single tenant can call this API 10 times per minute.

- Service: CDN (CDN)
- API Version: v2
- Request: `PUT /v1.0/cdn/charge/charge-modes`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --charge_mode
    required    string    body    **Definition**
    Billing option.
    **Constraints**
    The bandwidth billing option is supported for V2 and higher customers.
    **Range**
    - **flux**: traffic
    - **bw**: bandwidth
    **Default Value**
    N/A
  --product_type
    required    string    body    **Definition**
    Product mode.
    **Constraints**
    N/A
    **Range**
    **base**: basic acceleration
    **Default Value**
    N/A
  --service_area
    required    string    body    **Definition**
    Service area.
    **Constraints**
    N/A
    **Range**
    - **mainland_china**: Chinese mainland
    **Default Value**
    N/A
```

## Examples

```bash
hcloud CDN SetChargeModes/v2 --cli-profile=profileName --charge_mode=value --product_type=value --service_area=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  charge_mode
    string    **Definition**
    Billing option of the account.
    **Range**
    - **flux**: traffic
    - **bw**: bandwidth
  create_time
    integer    **Definition**
    Creation time.
    **Range**
    N/A
  effective_time
    integer    **Definition**
    Effective time of the option.
    **Range**
    N/A
  product_type
    string    **Definition**
    Acceleration type.
    **Range**
    **base**: basic acceleration
  service_area
    string    **Definition**
    Area for the option.
    **Range**
    **mainland_china**: Chinese mainland
  status
    string    **Definition**
    Status.
    The status is **active** when the option is enabled for the first time and changes **upcoming** when the option is enabled again.
    
    **Range**
    - **active**: in effect
    - **upcoming**: pending effect
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "charge_mode": "bw",
  "create_time": "1664596800000",
  "effective_time": "1666238400000",
  "product_type": "base",
  "service_area": "mainland_china",
  "status": "upcoming"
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
