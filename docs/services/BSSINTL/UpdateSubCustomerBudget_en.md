# UpdateSubCustomerBudget

This API is used to set or adjust a customer's budget.


Click  [here](https://support.huaweicloud.com/intl/en-us/usermanual-bpconsole/dp_050100.html)  to learn about how to query the budget of a customer.

- Service: BSSINTL (BSSINTL)
- API Version: v2
- Request: `POST /v2/partners/sub-customers/budget`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --budget_amount
    required    number    body    Target amount, which can be accurate to two decimal places. Unit: USD
  --customer_id
    required    string    body    Customer account ID. You can call the API in Querying Customers to obtain the customer ID.
  --budget_type
    optional    string    body    Budget type. MONTHLY: Monthly budgets PACKAGE: One-time budgets. The default value is MONTHLY.
  --cancel_partner_frozen
    optional    string    body    Whether to unfreeze the account when setting the customer budget. 0: No1: Yes The default value is 0.
  --frozen_operate_type
    optional    integer    body    Whether to automatically freeze the budget when the budget is exhausted.0: Manual freezing 1: Auto freezing If this parameter is not included in the request, is left empty, or is set to null, this parameter does not take effect.
  --indirect_partner_id
    optional    string    body    Reseller ID. For details about how to obtain the ID, see Querying the List of Huawei Cloud Resellers. This parameter is mandatory to query the list of customers of a Huawei Cloud reseller.
```

## Examples

1. Run `hcloud BSSINTL UpdateSubCustomerBudget --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud BSSINTL UpdateSubCustomerBudget --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "budget_amount": 1,
    "budget_type": "value",
    "cancel_partner_frozen": "value",
    "customer_id": "value",
    "frozen_operate_type": 1,
    "indirect_partner_id": "value"
  }
}
```

```bash
hcloud BSSINTL UpdateSubCustomerBudget --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
