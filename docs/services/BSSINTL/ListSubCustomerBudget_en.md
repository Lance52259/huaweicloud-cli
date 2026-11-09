# ListSubCustomerBudget

This API is used to batch query budgets of multiple customers. You can decide whether to adjust budgets for your customers based on the query results.

- Service: BSSINTL (BSSINTL)
- API Version: v2
- Request: `POST /v2/partners/sub-customers/budget/query`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --customer_ids.[N]
    required    array<string>    body    Customer IDs. Up to 100 customer IDs are supported. If there are IDs of customers that have not been associated with the partner or that are not associated with partner in the resale mode, information of these customers will not be returned.|
  --indirect_partner_id
    optional    string    body    Reseller ID. For details about how to obtain reseller IDs, see Querying the List of Huawei Cloud Resellers. This parameter is mandatory for querying customers of a Huawei Cloud reseller.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud BSSINTL ListSubCustomerBudget --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud BSSINTL ListSubCustomerBudget --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "customer_ids": [
      {}
    ],
    "indirect_partner_id": "dc*******78797a"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud BSSINTL ListSubCustomerBudget --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  measure_id
    integer    Unit. 1: Yuan/Dollar
  currency
    string    Currency type. USD
  budget_infos.[N].customer_id
    string    Customer account ID.
  budget_infos.[N].budget_amount
    number    Budget granted.
  budget_infos.[N].used_amount
    number    Used budget. There may be some deviation and latency for the used budget displayed.
  budget_infos.[N].budget_type
    string    Budget type. MONTHLY: Monthly budgets PACKAGE: One-time budgets. The default value is MONTHLY.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "budget_infos": [
    {
      "budget_amount": 50,
      "budget_type": "MONTHLY",
      "customer_id": "065024********e90f44c01cbccfa280",
      "used_amount": 10
    }
  ],
  "currency": "USD",
  "measure_id": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
