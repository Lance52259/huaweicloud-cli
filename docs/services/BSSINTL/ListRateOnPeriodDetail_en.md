# ListRateOnPeriodDetail

This API is used to query the price of a yearly/monthly product by criteria on the partner sales platform.


If the tenant who purchases the product enjoys a discount, the discount amount and the final price can be obtained from the query result.


If the customer enjoys multiple discounts, the system returns the rating result for each discount. The system preferentially uses the rating result of the commercial discount if the customer selects automatic payment.


>![](public_sys-resources/icon-caution.gif) **CAUTION:** 

>HUAWEI CLOUD allows you to query products by service type, service region, resource type, and resource specification. Ensure that you enter correct criteria for search. Otherwise, the API returns an error indicating that the product cannot be found.

- Service: BSSINTL (BSSINTL)
- API Version: v2
- Request: `POST /v2/bills/ratings/period-resources/subscribe-rate`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --product_infos.[N].cloud_service_type
    required    string    body    Cloud service type code. For example, the cloud service type code of OBS is hws.service.type.obs. To obtain a specific service type, call the API in Querying Cloud Service Types.
  --product_infos.[N].id
    required    string    body    The ID is used to identify the mapping between the inquiry result and the request and must be unique in an inquiry.
  --product_infos.[N].period_num
    required    integer    body    Number of periods of a yearly/monthly product order.
  --product_infos.[N].period_type
    required    integer    body    Period type of a yearly/monthly product order. 0: Day2: Month3: Year4: Hour
  --product_infos.[N].region
    required    string    body    Cloud service region code, for example, ap-southeast-1. Obtain the value from the Region column in Regions and Endpoints.
  --product_infos.[N].resource_spec
    required    string    body    Resource specifications of cloud service types. The following gives some examples of mappings between resource specifications and cloud service types. ECSAdd .win or .linux to the end of the ECS flavor ID based on the OS type, for example, s2.small.1.linux. Call the API for querying details about flavors and extended flavor information to obtain the flavor IDs. Bandwidth12_bgp: dynamic BGP bandwidth billed by traffic12_sbgp: static BGP bandwidth billed by traffic19_bgp: dynamic BGP bandwidth billed by bandwidth19_sbgp: static BGP bandwidth billed by bandwidth19_share: shared bandwidth billed by bandwidth IP address:5_bgp: dynamic BGP public IP address5_sbgp: static BGP public IP address RDS:You can call the API for querying database specifications to obtain the RDS specifications. DCS:You can call the API for querying service specifications to obtain the DCS specifications.
  --product_infos.[N].resource_type
    required    string    body    Resource type code. For example, the VM resource type code of ECS is hws.resource.type.vm. To obtain a specific resource type, call the API in Querying Resource Types. The relationship between ResourceType and CloudServiceType is as follows: A resource type represents a resource contained in the cloud service type, and the cloud service type is a combination of multiple resource types.
  --product_infos.[N].subscription_num
    required    integer    body    Number of subscriptions of a yearly/monthly product order.
  --project_id
    required    string    body    Project ID.  NOTE: Obtain it in the following way: Step 1: Call the IAM API for obtaining an agency token to obtain the customer token. Step 2: Obtain the project ID by referring to Step 2 in How Can I Replace a Partner Token with a Customer Token.
  --product_infos.[N].available_zone
    optional    string    body    AZ, for example, cn-north-1a. For details, see Regions and Endpoints.
  --product_infos.[N].fee_installment_mode
    optional    string    body    Installment payment mode. HALF_PAY: Partial upfront ZERO_PAY: No upfront NA: The installment payment mode is not supported. If this parameter is not included in the request parameters, is set to "", or is set to null, the default value NA is used.
  --product_infos.[N].resource_size
    optional    integer    body    Resource capacity. It can be the subscribed volume size or bandwidth size. This parameter must be set for a linear product. Linear products are those whose size must be specified during a subscription, such as hard disks and bandwidth. For example, you can select 10 GB or 20 GB during a disk subscription.
  --product_infos.[N].size_measure_id
    optional    integer    body    Resource capacity measurement ID. The options are as follows: 15: Mbit/s (used when the bandwidth is subscribed)17: GB (used when a cloud disk is subscribed)14: amount This parameter must be set for a linear product. Linear products are those whose size must be specified during a subscription, such as hard disks and bandwidth. For example, you can select 10 GB or 20 GB during a disk subscription.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud BSSINTL ListRateOnPeriodDetail --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud BSSINTL ListRateOnPeriodDetail --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "product_infos": [
      {
        "available_zone": "xxxxx",
        "cloud_service_type": "xxxxx",
        "fee_installment_mode": "HALF_PAY",
        "id": "xxxxx",
        "period_num": 0,
        "period_type": 0,
        "region": "xxxxx",
        "resource_size": 0,
        "resource_spec": "xxxxx",
        "resource_type": "xxxxx",
        "size_measure_id": 14,
        "subscription_num": 0
      }
    ],
    "project_id": "xxxxx"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud BSSINTL ListRateOnPeriodDetail --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  official_website_rating_result.official_website_amount
    number    Price of a yearly/monthly product on the official website.
  official_website_rating_result.installment_official_website_amount
    string    List price for the installment amount.
  official_website_rating_result.installment_period_type
    integer    Installment period type. 2: Month
  official_website_rating_result.measure_id
    integer    Measurement unit ID. 1: Yuan/Dollar
  official_website_rating_result.product_rating_results.[N].id
    string    ID, which comes from the ID in the request.
  official_website_rating_result.product_rating_results.[N].product_id
    string    Yearly/monthly product ID.
  official_website_rating_result.product_rating_results.[N].official_website_amount
    number    Price of a yearly/monthly product on the official website.
  official_website_rating_result.product_rating_results.[N].measure_id
    integer    Measurement unit ID. 1: Yuan/Dollar
  official_website_rating_result.product_rating_results.[N].installment_official_website_amount
    string    List price for the installment amount.
  official_website_rating_result.product_rating_results.[N].installment_period_type
    integer    Installment period type. 2: Month
  optional_discount_rating_results.[N].discount_id
    string    Discount ID.
  optional_discount_rating_results.[N].amount
    number    Final price after the discount. amount= official_website_amount - discountAmount
  optional_discount_rating_results.[N].official_website_amount
    number    Price of a yearly/monthly product on the official website.
  optional_discount_rating_results.[N].discount_amount
    number    Amount of an available discount, such as commercial discounts, partner discounts, promotion discounts, and coupons.
  optional_discount_rating_results.[N].measure_id
    integer    Measurement unit ID. 1: Yuan/Dollar
  optional_discount_rating_results.[N].discount_type
    integer    Discount type. Commercial Discounts:605(Contract commercial discount for transaction with Huawei Cloud.) Partner Discounts:606(Contract commercial discount for transaction with distributors.) Discounts Set by Partner: 607(Discounts set by partners.)
  optional_discount_rating_results.[N].discount_name
    string    Discount name.
  optional_discount_rating_results.[N].best_offer
    integer    Optimal discount. 0: No (default value)1: Yes Optimal discount: The system selects a discount from the commercial discount and partner discount. The discount with the maximum discount amount is the optimal discount. If the discount amounts are the same, the system uses the commercial discount first. The promotional discount and coupon are not in the calculation of the optimal discount.
  optional_discount_rating_results.[N].product_rating_results.[N].id
    string    ID, which comes from the ID in the request.
  optional_discount_rating_results.[N].product_rating_results.[N].product_id
    string    Yearly/monthly product ID.
  optional_discount_rating_results.[N].product_rating_results.[N].amount
    number    Final price after the discount. amount= official_website_amount - discountAmount
  optional_discount_rating_results.[N].product_rating_results.[N].official_website_amount
    number    Price of a yearly/monthly product on the official website.
  optional_discount_rating_results.[N].product_rating_results.[N].discount_amount
    number    Amount of an available discount, such as commercial discounts, partner discounts, promotion discounts, and coupons.
  optional_discount_rating_results.[N].product_rating_results.[N].measure_id
    integer    Measurement unit ID. 1: Yuan/Dollar
  optional_discount_rating_results.[N].product_rating_results.[N].installment_official_website_amount
    string    List price for the installment amount.
  optional_discount_rating_results.[N].product_rating_results.[N].installment_official_discount_amount
    string    Price after discount for the installment amount.
  optional_discount_rating_results.[N].product_rating_results.[N].installment_amount
    string    Transaction price for the installment amount.
  optional_discount_rating_results.[N].product_rating_results.[N].installment_period_type
    integer    Installment period type. 2: Month
  optional_discount_rating_results.[N].installment_official_website_amount
    string    List price for the installment amount.
  optional_discount_rating_results.[N].installment_official_discount_amount
    string    Price after discount for the installment amount.
  optional_discount_rating_results.[N].installment_amount
    string    Transaction price for the installment amount.
  optional_discount_rating_results.[N].installment_period_type
    integer    Installment period type. 2: Month
  currency
    string    Currency. USD If the parameter is left blank, USD is used.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "currency": "USD",
  "official_website_rating_result": {
    "installment_official_website_amount": "1003.33",
    "installment_period_type": 2,
    "measure_id": 1,
    "official_website_amount": 3059.13,
    "product_rating_results": [
      {
        "id": "1",
        "installment_official_website_amount": null,
        "installment_period_type": null,
        "measure_id": 1,
        "official_website_amount": 107.8,
        "product_id": "00301-2****7-0--0_merge"
      },
      {
        "id": "2",
        "installment_official_website_amount": null,
        "installment_period_type": null,
        "measure_id": 1,
        "official_website_amount": 0,
        "product_id": "00301-2****2-0--0_merge"
      },
      {
        "id": "3",
        "installment_official_website_amount": null,
        "installment_period_type": null,
        "measure_id": 1,
        "official_website_amount": 28,
        "product_id": "00301-4****4-0--0"
      },
      {
        "id": "4",
        "installment_official_website_amount": null,
        "installment_period_type": null,
        "measure_id": 1,
        "official_website_amount": 2915,
        "product_id": "00301-2****5-0--0_merge"
      },
      {
        "id": "5",
        "installment_official_website_amount": "1003.33",
        "installment_period_type": 2,
        "measure_id": 1,
        "official_website_amount": 8.33,
        "product_id": "OFFI67********74347776"
      }
    ]
  },
  "optional_discount_rating_results": [
    {
      "amount": 2604.46,
      "best_offer": 1,
      "discount_amount": 454.67,
      "discount_id": "b6ffa4********9ea85021f67a59dd9b",
      "discount_name": "Partner Discounts",
      "discount_type": 607,
      "installment_amount": "852.83",
      "installment_official_discount_amount": "150.50",
      "installment_official_website_amount": "1003.33",
      "installment_period_type": 2,
      "measure_id": 1,
      "official_website_amount": 3059.13,
      "product_rating_results": [
        {
          "amount": 91.63,
          "discount_amount": 16.17,
          "id": "1",
          "installment_amount": null,
          "installment_official_discount_amount": null,
          "installment_official_website_amount": null,
          "installment_period_type": null,
          "measure_id": 1,
          "official_website_amount": 107.8,
          "product_id": "00301-2****7-0--0_merge"
        },
        {
          "amount": 0,
          "discount_amount": 0,
          "id": "2",
          "installment_amount": null,
          "installment_official_discount_amount": null,
          "installment_official_website_amount": null,
          "installment_period_type": null,
          "measure_id": 1,
          "official_website_amount": 0,
          "product_id": "00301-2****2-0--0_merge"
        },
        {
          "amount": 28,
          "discount_amount": 0,
          "id": "3",
          "installment_amount": null,
          "installment_official_discount_amount": null,
          "installment_official_website_amount": null,
          "installment_period_type": null,
          "measure_id": 1,
          "official_website_amount": 28,
          "product_id": "00301-4****4-0--0"
        },
        {
          "amount": 2477.75,
          "discount_amount": 437.25,
          "id": "4",
          "installment_amount": null,
          "installment_official_discount_amount": null,
          "installment_official_website_amount": null,
          "installment_period_type": null,
          "measure_id": 1,
          "official_website_amount": 2915,
          "product_id": "00301-2****5-0--0_merge"
        },
        {
          "amount": 7.08,
          "discount_amount": 1.25,
          "id": "5",
          "installment_amount": "852.83",
          "installment_official_discount_amount": "150.50",
          "installment_official_website_amount": "1003.33",
          "installment_period_type": 2,
          "measure_id": 1,
          "official_website_amount": 8.33,
          "product_id": "OFFI67********74347776"
        }
      ]
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
