# ListSubCustomerBudgetRecords

This API is used by partners to query customer budget adjustment records.

- Service: BSSINTL (BSSINTL)
- API Version: v2
- Request: `GET /v2/partners/sub-customers/budget/records`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --customer_id
    required    string    query    Customer account ID. You can call the API in Querying Customers to obtain the value of parameter.
  --budget_type
    optional    string    query    Budget type.MONTHLY: Monthly budget PACKAGE: One-time budget If this parameter is not included in the request parameters, data of all types is queried. It cannot be left empty or set to "".
  --indirect_partner_id
    optional    string    query    Reseller ID. For details about how to obtain the ID, see Querying the List of Huawei Cloud Resellers. This parameter is mandatory if a distributor needs to query the budget setting records of a reseller's customer.
  --limit
    optional    integer    query    Number of records queried each time. The default value is 10.
  --offset
    optional    integer    query    Offset, which starts from 0. The default value is 0.
  --operation_type
    optional    string    query    Operation type.SETTING: Setting DELETE: Disassociating If this parameter is not included in the request parameters, data of all types is queried. It cannot be left empty or set to "".
```

## Examples

1. Run `hcloud BSSINTL ListSubCustomerBudgetRecords --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud BSSINTL ListSubCustomerBudgetRecords --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "query": {
    "budget_type": "value",
    "customer_id": "value",
    "indirect_partner_id": "value",
    "limit": 1,
    "offset": 1,
    "operation_type": "value"
  }
}
```

```bash
hcloud BSSINTL ListSubCustomerBudgetRecords --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  total_count
    integer    Total number of returned records.
  measure_id
    integer    Unit.1: dollar
  currency
    string    Currency. The options are as follows:USD
  record_list.[N].budget_amount
    number    Budget amount.
  record_list.[N].operation_type
    string    Operation type.SETTING: Setting DELETE: Disassociating
  record_list.[N].operation_time
    string    Operation time.The value is UTC time in yyyy-MM-ddTHH:mm:ssZ format.
  record_list.[N].operator
    string    Operator or system.
  record_list.[N].budget_type
    string    Budget type.MONTHLY: Monthly budget PACKAGE: One-time budget
  record_list.[N].partner_corp_name
    string    Partner name.
  record_list.[N].partner_account_name
    string    Partner account name.
```

## Output Examples

### Successful response example (HTTP 200)

```json
"string"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
