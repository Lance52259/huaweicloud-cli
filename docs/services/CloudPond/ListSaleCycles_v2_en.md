# ListSaleCycles

This API is used to query available sales cycles.

- Service: CloudPond (CloudPond)
- API Version: v2
- Request: `GET /v2/{{domain_id}}/sale-cycles`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --domain_id
    required    string    path    Account ID in the path
  --zone_code
    optional    string    query    Area code
```

## Examples

```bash
hcloud CloudPond ListSaleCycles/v2 --cli-profile=profileName --domain_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  sale_cycles.[N].pay_mode
    string    Yearly/Monthly payment.
    - **FULL**: full upfront
    - **HALF**: half upfront
    - **PAID_BY_YEAR**: Yearly
    - **ZERO_PAID_BY_YEAR**: zero upfront, yearly
  sale_cycles.[N].period_type
    string    Yearly/Monthly type.
    - **year**
  sale_cycles.[N].period_num.[N]
    array<integer>    Sales cycle information.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "sale_cycles": [
    {
      "pay_mode": "FULL",
      "period_num": [
        0
      ],
      "period_type": "year"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
