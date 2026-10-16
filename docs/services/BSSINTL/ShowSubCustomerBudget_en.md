# ShowSubCustomerBudget

This API is used to query the budget of a customer for the partner to determine whether to adjust the budget.


Click  [here](https://support.huaweicloud.com/intl/en-us/usermanual-bpconsole/dp_050100.html)  to learn about how to query the budget of a customer.

- Service: BSSINTL (BSSINTL)
- API Version: v2
- Request: `GET /v2/partners/sub-customers/budget`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --customer_id
    required    string    query    Customer account ID. You can call the API in Querying Customers to obtain the customer ID.
  --indirect_partner_id
    optional    string    query    Reseller ID. For details about how to obtain the ID, see Querying the List of Huawei Cloud Resellers. This parameter is mandatory to query the list of customers of a Huawei Cloud reseller.
```

## Examples

```bash
hcloud BSSINTL ShowSubCustomerBudget --cli-profile=profileName --customer_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  budget_amount
    number    Initial budget.
  used_amount
    number    Used budget. The data displayed in the system may have certain deviation and latency.
  measure_id
    integer    Unit. 1: dollar
  currency
    string    Currency: USD
  budget_type
    string    Budget type. MONTHLY:Monthly budgets PACKAGE:One-time budgets
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "budget_amount": 50,
  "currency": "USD",
  "measure_id": 1,
  "used_amount": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
