# UpdateSubCustomerBudget

This API is used to set or adjust a customer's budget.


Click  [here](https://support.huaweicloud.com/intl/en-us/usermanual-bpconsole/dp_050100.html)  to learn about how to query the budget of a customer.

- Service: BSSINTL (BSSINTL)
- API Version: v2
- Request: `POST /v2/partners/sub-customers/budget`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud BSSINTL UpdateSubCustomerBudget --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud BSSINTL UpdateSubCustomerBudget --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "budget_amount": "100",
    "budget_type": "MONTHLY",
    "cancel_partner_frozen": "0",
    "customer_id": "0930b12c4400d3dd0fcdc002eb1f5720",
    "frozen_operate_type": 0,
    "indirect_partner_id": "c9e731c********3122837b6"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud BSSINTL UpdateSubCustomerBudget --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
