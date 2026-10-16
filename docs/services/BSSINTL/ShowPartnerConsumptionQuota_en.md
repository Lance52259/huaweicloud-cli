# ShowPartnerConsumptionQuota

Partners can use this API to query consumption quotas.

- Service: BSSINTL (BSSINTL)
- API Version: v2
- Request: `GET /v2/partners/credit/consumption-quota`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
```

## Examples

```bash
hcloud BSSINTL ShowPartnerConsumptionQuota --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  consumption_quota
    string    Consumption quota.
  amount
    string    Account balance.
  coupon_amount
    string    Cash coupon balance.
  due_amount
    string    Amount due.
  unbilled_amount
    string    Estimated expenditure amount (unbilled).
  used_consumption_quota
    string    Used consumption quota.used_consumption_quota = due_amount + unbilled_amount - amount - coupon_amount
  measure_id
    integer    Currency type.
  currency
    string    Measurement unit ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "amount": 10.18,
  "consumption_quota": 10000,
  "coupon_amount": 10.03,
  "currency": "USD",
  "due_amount": 500.28,
  "measure_id": 1,
  "unbilled_amount": 100.01,
  "used_consumption_quota": 580.08
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
