# ListCosts

This API is used to query the cost data on the self-built platform.

- Service: BSSINTL (BSSINTL)
- API Version: v2
- Request: `POST /v4/costs/cost-analysed-bills/query`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --X-Language
    optional    string    header    Language,This parameter is reserved. zh_cn: Chinese en_us: English. Default value: zh_cn
  --amount_type
    required    string    body    Amount type.PAYMENT_AMOUNT,NET_AMOUNT
  --cost_type
    required    string    body    Cost type.ORIGINAL_COST: Original cost AMORTIZED_COST: Amortized cost
  --groupby.[N].key
    required    string    body    If type is set to tag, the value for this parameter is the key of the tag.f type is set to cost_unit, set this parameter to the key of cost_unit.If type is set to dimension, the value options are as follows:CLOUD_SERVICE_TYPE: Service type ASSOCIATED_ACCOUNT: Linked account REGION_CODE: Region RES_SPEC_CODE: Specification code USAGE_TYPE: Usage type ENTERPRISE_PROJECT_ID: Enterprise project RESOURCE_ID: Resource CHARGING_MODE: Billing mode BILL_TYPE: bill type RESOURCE_TYPE: Resource type AZ_CODE: AZ BE_ID: Business entity PAYER_ACCOUNT_ID: Payer account
  --groupby.[N].type
    required    string    body    tag: Grouped by cost tags cost_unit: Grouped by cost categories dimension: Default value
  --time_condition.begin_time
    required    string    body    Start date (GMT+08:00).If the value for time_measure_id is 1, the date is in YYYY-MM-DD format.If the value for time_measure_id is 2, the date is in YYYY-MM format.
  --time_condition.end_time
    required    string    body    End date (GMT+08:00).If the value for time_measure_id is 1, the date is in YYYY-MM-DD format.If the value for time_measure_id is 2, the date is in YYYY-MM format.
  --time_condition.time_measure_id
    required    integer    body    Time unit. 1: Day 2: Month
  --filters.[N].filter_factor.key
    optional    string    body    Grouping conditions.CLOUD_SERVICE_TYPE: Service typeASSOCIATED_ACCOUNT: Linked accountREGION_CODE: RegionRES_SPEC_CODE: Specification codeUSAGE_TYPE: Usage typeENTERPRISE_PROJECT_ID: Enterprise projectRESOURCE_ID: ResourceCHARGING_MODE: Billing modeBILL_TYPE: bill type.RESOURCE_TYPE: Resource typeAZ_CODE: AZBE_ID: Business entityPAYER_ACCOUNT_ID: Payer accountRESOURCE_TAG: Cost tagCOST_UNIT: Cost category
  --filters.[N].filter_factor.value.[N]
    optional    array<string>    body    Filter value.
  --filters.[N].operator
    optional    integer    body    Operator.0: Only contains1: Only excludes.If this parameter is not included in the request parameters or is set to null, it cannot be used as a filter criterion.
  --limit
    optional    integer    body    Number of records queried each time. The default value is 10.
  --offset
    optional    integer    body    Offset, starting from 0. The default value is 0.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud BSSINTL ListCosts --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud BSSINTL ListCosts --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "amount_type": "value",
    "cost_type": "value",
    "filters": [
      {
        "filter_factor": {
          "key": "value",
          "value": [
            {}
          ]
        },
        "operator": 1
      }
    ],
    "groupby": [
      {
        "key": "value",
        "type": "value"
      }
    ],
    "limit": 1,
    "offset": 1,
    "time_condition": {
      "begin_time": "value",
      "end_time": "value",
      "time_measure_id": 1
    }
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud BSSINTL ListCosts --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  currency
    string    Currency. USD
  total_count
    integer    Total number of records.
  cost_data.[N].dimensions.[N].key
    string    Grouping conditions CLOUD_SERVICE_TYPE: Service typeENTERPRISE_PROJECT_ID: Enterprise projectUSAGE_TYPE: Usage typeRESOURCE_TYPE: Resource typeAZ_CODE: AZBILL_TYPE: Bill typeASSOCIATED_ACCOUNT: Linked accountRES_SPEC_CODE: Specification CodeBE_ID: Business entityREGION_CODE: RegionCHARGING_MODE: Billing modePAYER_ACCOUNT_ID: Payer accountRESOURCE_TAG: Resource tagRESOURCE_ID: Resource IDCOST_UNIT: Cost category
  cost_data.[N].dimensions.[N].value
    string    Dimension.
  cost_data.[N].costs.[N].time_dimension_value
    string    Time dimension. yyyy-mm-dd indicates that data is filtered by day.yyyy-mm indicates that data is filtered by month.
  cost_data.[N].costs.[N].time_measure_id
    integer    Time unit. 1: Day2: Month
  cost_data.[N].costs.[N].amount
    string    One of the following cost types: original costs, net original costs, amortized costs, and net amortized costs.
  cost_data.[N].costs.[N].official_amount
    string    List price.
  cost_data.[N].amount_by_costs
    string    Total cost in a period.
  cost_data.[N].official_amount_by_costs
    string    Total expenditures based on list prices in a period.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "cost_data": [
    {
      "amount_by_costs": "13225.00",
      "costs": [
        {
          "amount": "13225.00",
          "official_amount": "13225.00",
          "time_dimension_value": "2021-08",
          "time_measure_id": 2
        }
      ],
      "dimensions": [
        {
          "key": "tag",
          "value": "Group:noTagKey"
        }
      ],
      "official_amount_by_costs": "13225.00"
    }
  ],
  "currency": "USD",
  "total_count": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
