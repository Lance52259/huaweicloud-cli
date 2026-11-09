# ListResourceSpecsPrice

This API is used to query resource specifications and prices of a cloud service type on the customer self-built platform.

- Service: BSSINTL (BSSINTL)
- API Version: v2
- Request: `POST /v2/products/resource-specs-price/query`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --X-Language
    optional    string    header    Language.zh_CN: Chinese.en_US: English.Default value: zh_CN
  --region_code
    required    string    body    Cloud service region code.
  --cloud_service_type
    optional    string    body    Cloud service type code. If this parameter is not included in the request parameters or is set to null, it cannot be used as a filter criterion.
  --filters.[N].key
    optional    string    body    Key of a filter condition. Range: RESOURCE_SPEC: resource specification code CHARGING_MODE: billing mode
  --filters.[N].value
    optional    string    body    Value of the filter condition. Fuzzy search is not supported. If key is set to CHARGING_MODE, the options are as follows: PERIOD: yearly/monthly ON_DEMAND: pay-per-use ONE_TIME: one-time ON_DEMAND_PKG: pay-per-use package
  --limit
    optional    integer    body    Number of records returned on each page in a pagination query. Default Value: 50
  --marker
    optional    string    body    Pagination information, which is obtained from the pagination query information returned in the last API call.
  --need_attributes
    optional    boolean    body    Whether to return the attributes of resource specifications. true: yes false: no. Default Value: false
  --need_price
    optional    boolean    body    Whether to return the list prices of resource specifications. true: yes false: no. Default Value: false
  --resource_type
    optional    string    body    Resource type code. If this parameter is not included in the request parameters or is set to null, it cannot be used as a filter criterion.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud BSSINTL ListResourceSpecsPrice --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud BSSINTL ListResourceSpecsPrice --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "cloud_service_type": "hws.service.type.ec2",
    "filters": [
      {
        "key": "RESOURCE_SPEC",
        "value": "ac3.2xlarge.4.linux"
      }
    ],
    "limit": 50,
    "marker": "***",
    "need_attributes": true,
    "need_price": true,
    "region_code": "ap-southeast-1",
    "resource_type": "hws.resource.type.vm"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud BSSINTL ListResourceSpecsPrice --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  page_info.next_marker
    string    Backward pagination identifier. This serves as the starting marker for the next page of data. If a value is present, it indicates that a subsequent page exists; if null, it indicates that there is no further data available.
  region_code
    string    Cloud service region code
  resource_spec_infos.[N].cloud_service_type
    string    Cloud service type code.
  resource_spec_infos.[N].cloud_service_type_name
    string    Cloud service type name.
  resource_spec_infos.[N].resource_type
    string    Resource type code.
  resource_spec_infos.[N].resource_type_name
    string    Resource type name.
  resource_spec_infos.[N].resource_spec
    string    Resource specification code of the cloud service type.
  resource_spec_infos.[N].resource_spec_name
    string    Resource specification name of the cloud service type.
  resource_spec_infos.[N].attributes.[N].code
    string    Attribute code.
  resource_spec_infos.[N].attributes.[N].name
    string    Attribute name.
  resource_spec_infos.[N].attributes.[N].value
    string    Attribute value.
  resource_spec_infos.[N].attributes.[N].unit
    string    Attribute unit.
  resource_spec_infos.[N].attributes.[N].linear_range.min
    integer    Minimum value of a linear attribute.
  resource_spec_infos.[N].attributes.[N].linear_range.max
    integer    Maximum value of a linear attribute.
  resource_spec_infos.[N].attributes.[N].linear_range.step
    integer    Step of a linear attribute.
  resource_spec_infos.[N].price_lists.[N].offering_id
    string    Offering ID.
  resource_spec_infos.[N].price_lists.[N].currency
    string    Currency. USD
  resource_spec_infos.[N].price_lists.[N].official_price
    string    List price effective when the query is performed.
  resource_spec_infos.[N].price_lists.[N].charging_mode
    string    Billing mode. Range: PERIOD: yearly/monthly ON_DEMAND: pay-per-use ONE_TIME: one-time ON_DEMAND_PKG: pay-per-use package
  resource_spec_infos.[N].price_lists.[N].period_type
    integer    Sales period type. 0: day 2: month 3: year 4: hour
  resource_spec_infos.[N].price_lists.[N].period_nums.[N]
    array<integer>    Number of sales periods.
  resource_spec_infos.[N].price_lists.[N].billing_usage_factor
    string    Billing factor.
  resource_spec_infos.[N].price_lists.[N].policy_mode
    string    Pricing strategy type. SIMPLE: simple pricing,DIVISION: tiered pricing,CONDITION: conditional pricing
  resource_spec_infos.[N].price_lists.[N].division_pattern.pattern_type
    integer    Tier type. 1: simple grade pattern, 2: accumulative grade pattern
  resource_spec_infos.[N].price_lists.[N].division_pattern.division_type
    integer    Grade type. 1: STEP: pricing based on the sum of fees calculated for each grade, 2: TIER: pricing based on the fee calculated for the grade the usage falls in
  resource_spec_infos.[N].price_lists.[N].division_pattern.division_list.[N].begin_value
    number    Initial value of a tier.
  resource_spec_infos.[N].price_lists.[N].division_pattern.division_list.[N].end_value
    number    End value of the tier.
  resource_spec_infos.[N].price_lists.[N].division_pattern.division_list.[N].begin_unit
    integer    Initial value unit.
  resource_spec_infos.[N].price_lists.[N].division_pattern.division_list.[N].end_unit
    integer    End value unit.
  resource_spec_infos.[N].price_lists.[N].division_pattern.division_list.[N].official_price
    string    List price of the tier.
  resource_spec_infos.[N].price_lists.[N].condition_nodes.[N].condition_type
    string    Condition type. SERVICE_HOUR_TIME: time segment, PERIOD_NUM: number of periods, PERIOD_TYPE: period type, which can be year, month, day, or hour, PURCHASE_SCENE: subscription scenario, including subscription, renewal, and specification change, NUMBER_OF_PEOPLE: linear size
  resource_spec_infos.[N].price_lists.[N].condition_nodes.[N].condition_statement
    string    Condition expression.
  resource_spec_infos.[N].price_lists.[N].condition_nodes.[N].policy_mode
    string    Pricing strategy type. SIMPLE: simple pricing, DIVISION: tiered pricing
  resource_spec_infos.[N].price_lists.[N].condition_nodes.[N].official_price
    string    List price of the tier. If the value of policy_mode is SIMPLE, the list price is used. If the value of policy_mode is DIVISION, the price in division_pattern is used.
  resource_spec_infos.[N].price_lists.[N].condition_nodes.[N].division_pattern.pattern_type
    integer    Tier type. 1: simple grade pattern, 2: accumulative grade pattern
  resource_spec_infos.[N].price_lists.[N].condition_nodes.[N].division_pattern.division_type
    integer    Grade type. 1: STEP: pricing based on the sum of fees calculated for each grade, 2: TIER: pricing based on the fee calculated for the grade the usage falls in
  resource_spec_infos.[N].price_lists.[N].condition_nodes.[N].division_pattern.division_list.[N].begin_value
    number    Initial value of a tier.
  resource_spec_infos.[N].price_lists.[N].condition_nodes.[N].division_pattern.division_list.[N].end_value
    number    End value of the tier.
  resource_spec_infos.[N].price_lists.[N].condition_nodes.[N].division_pattern.division_list.[N].begin_unit
    integer    Initial value unit.
  resource_spec_infos.[N].price_lists.[N].condition_nodes.[N].division_pattern.division_list.[N].end_unit
    integer    End value unit.
  resource_spec_infos.[N].price_lists.[N].condition_nodes.[N].division_pattern.division_list.[N].official_price
    string    List price of the tier.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "page_info": {
    "next_marker": "ac3.2xlarge.2.linux"
  },
  "region_code": "ap-southeast-1",
  "resource_spec_infos": [
    {
      "attributes": [
        {
          "code": "entry",
          "linear_range": {
            "max": 2,
            "min": 1,
            "step": 1
          },
          "name": "memory",
          "unit": "GB",
          "value": "8"
        }
      ],
      "cloud_service_type": "hws.service.type.ec2",
      "cloud_service_type_name": "Elastic Cloud Server",
      "price_lists": [
        {
          "billing_usage_factor": "TRAFFIC***GB",
          "charging_mode": "PERIOD",
          "condition_nodes": [],
          "currency": "USD",
          "division_pattern": {
            "division_list": [
              {
                "begin_unit": 4,
                "begin_value": 0,
                "end_unit": 4,
                "end_value": -1,
                "official_price": "1.72"
              }
            ],
            "division_type": 1,
            "pattern_type": 2
          },
          "offering_id": "OFF***003",
          "official_price": "300.00",
          "period_nums": [
            1,
            2,
            3
          ],
          "period_type": 3,
          "policy_mode": "DIVISION"
        }
      ],
      "resource_spec": "ac3.2xlarge.2.linux",
      "resource_spec_name": "ARM Enhaced General Computing|ac3.2xlarge.2|8vCPUs|14.5GB|linux",
      "resource_type": "hws.resource.type.vm",
      "resource_type_name": "Cloud Host"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
