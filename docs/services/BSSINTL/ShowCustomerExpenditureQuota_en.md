# ShowCustomerExpenditureQuota

A customer can query their expenditure quota.

- Service: BSSINTL (BSSINTL)
- API Version: v2
- Request: `GET /v2/accounts/customer-accounts/expenditure-quota`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
```

## Examples

```bash
hcloud BSSINTL ShowCustomerExpenditureQuota --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  granting_amount
    number    Expenditure quota granted.
  granting_amount_used
    number    Used expenditure quota.
  percentage_granting_amount_used
    number    Percentage of the used expenditure quota.
  measure_id
    integer    Unit. 1: Dollar
  currency
    string    Currency. The options are as follows:CNY
```

## Output Examples

### Successful response example (HTTP 200)

```json
"string"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
