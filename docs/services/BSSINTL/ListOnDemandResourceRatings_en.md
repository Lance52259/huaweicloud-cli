# ListOnDemandResourceRatings

Partners can query the price of a pay-per-use product by criteria on the sales platform.


If the tenant who purchases the product enjoys a discount, the discount amount and the final price can be obtained from the query result.


If the tenant has enjoyed multiple types discounts, the system will return the commercial discount amount and the final price preferentially.


>![](public_sys-resources/icon-caution.gif) **CAUTION:** 

>HUAWEI CLOUD allows you to query products by service type, service region, resource type, and resource specification. Ensure that you enter correct criteria for search. Otherwise, the API returns an error indicating that the product cannot be found.

- Service: BSSINTL (BSSINTL)
- API Version: v2
- Request: `POST /v2/bills/ratings/on-demand-resources`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --product_infos.[N].cloud_service_type
    required    string    body    Cloud service type code. For example, the cloud service type code of OBS is hws.service.type.obs. To obtain a specific service type, call the API in Querying Cloud Service Types.
  --product_infos.[N].id
    required    string    body    The ID is used to identify the mapping between the inquiry result and the request and must be unique in an inquiry.
  --product_infos.[N].region
    required    string    body    Cloud service region code, for example, ap-southeast-1. Obtain the value from the Region column in Regions and Endpoints.
  --product_infos.[N].resource_spec
    required    string    body    Resource specifications of cloud service types. The following gives some examples of mappings between resource specifications and cloud service types. ECSAdd .win or .linux to the end of the ECS flavor ID based on the OS type, for example, s2.small.1.linux. Call the API for querying details about flavors and extended flavor information to obtain the flavor IDs. Bandwidth12_bgp: dynamic BGP bandwidth billed by traffic12_sbgp: static BGP bandwidth billed by traffic19_bgp: dynamic BGP bandwidth billed by bandwidth19_sbgp: static BGP bandwidth billed by bandwidth19_share: shared bandwidth billed by bandwidth IP address:5_bgp: dynamic BGP public IP address5_sbgp: static BGP public IP address EVSSATA: common I/O EVS diskSAS: high I/O EVS diskGPSSD: general-purpose SSD EVS diskSSD: ultra-high I/O EVS disk
  --product_infos.[N].resource_type
    required    string    body    Resource type code. For example, the VM resource type code of ECS is hws.resource.type.vm. To obtain a specific resource type, call the API in Querying Resource Types. The relationship between ResourceType and CloudServiceType is as follows: A resource type represents a resource contained in the cloud service type, and the cloud service type is a combination of multiple resource types.
  --product_infos.[N].subscription_num
    required    integer    body    Number of subscriptions.
  --product_infos.[N].usage_factor
    required    string    body    Usage factor. The value is the same as the usage factor value in the SDR. The mapping between cloud services and usage factors is as follows: Cloud server: DurationCloud disk: DurationEIP: Duration Bandwidth: Duration or upflowMarketplace image: Duration You can call the API in Querying Usage Types to obtain the value of parameter code in Table 3. The value indicates the billing factor of each cloud service.
  --product_infos.[N].usage_measure_id
    required    integer    body    Usage unit. You can call the API in Querying Measurement Units to obtain the value. For example, if you want to inquire a product price by hour, set usageValue to 1 and usageMeasureID to 4 (hour).
  --product_infos.[N].usage_value
    required    number    body    Usage value. For example, if you want to inquire a product price by hour, set usageValue to 1 and usageMeasureID to 4 (hour).
  --project_id
    required    string    body    Project ID. If the customer token is used, invoke the API to obtain the project ID of the target region. For details, see Obtaining a User Token with the assume_role Method. For details, see Step 2 in How Can I Replace a Partner Token with a Customer Token.
  --inquiry_precision
    optional    integer    body    Precision of the price query result. 0: The default precision of the query result. The result contains a maximum of six decimal places with the unit of USD, such as USD 0.000001. 1: The result contains a maximum of 10 decimal places with the unit of USD, such as USD 1.0000000001. NOTE: Value 0 and value 1 make differences only when the query result contains at least six decimal places.
  --product_infos.[N].available_zone
    optional    string    body    AZ ID.
  --product_infos.[N].resource_size
    optional    integer    body    Resource capacity. It can be the subscribed volume size or bandwidth size. This parameter must be set for a linear product. Linear products are those whose size must be specified during a subscription, such as hard disks and bandwidth. For example, you can select 10 GB or 20 GB during a disk subscription.
  --product_infos.[N].size_measure_id
    optional    integer    body    Resource capacity measurement ID. The options are: 15: Mbit/s (used when the bandwidth is subscribed)17: GB (used when an EVS disk is subscribed to)14: amount (times) This parameter must be set for a linear product. Linear products are those whose size must be specified during a subscription, such as hard disks and bandwidth. For example, you can select 10 GB or 20 GB during a disk subscription.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud BSSINTL ListOnDemandResourceRatings --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud BSSINTL ListOnDemandResourceRatings --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "inquiry_precision": 0,
    "product_infos": [
      {
        "available_zone": "xxxxx",
        "cloud_service_type": "xxxxx",
        "id": "xxxxx",
        "region": "xxxxx",
        "resource_size": 0,
        "resource_spec": "xxxxx",
        "resource_type": "xxxxx",
        "size_measure_id": 14,
        "subscription_num": 1,
        "usage_factor": "xxxxx",
        "usage_measure_id": 0,
        "usage_value": 5
      }
    ],
    "project_id": "xxxxx"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud BSSINTL ListOnDemandResourceRatings --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  amount
    number    Discounted amount.
  discount_amount
    number    Discount amount (difference between the official website price and final price).
  official_website_amount
    number    Price of a pay-per-use product on the official website.
  measure_id
    integer    Measurement unit ID. 1: Yuan/Dollar
  currency
    string    Currency. USD If the parameter is left blank, USD is used.
  product_rating_results.[N].id
    string    The ID is used to identify the mapping between the inquiry result and the request and must be unique in an inquiry.
  product_rating_results.[N].product_id
    string    Product ID.
  product_rating_results.[N].amount
    number    Discounted amount.
  product_rating_results.[N].discount_amount
    number    Discount amount (difference between the official website price and final price).
  product_rating_results.[N].official_website_amount
    number    Price of a pay-per-use product on the official website.
  product_rating_results.[N].measure_id
    integer    Measurement unit ID. 1: Yuan/Dollar
  product_rating_results.[N].discount_rating_results.[N].discount_id
    string    Discount ID.
  product_rating_results.[N].discount_rating_results.[N].discount_type
    integer    Discount type. Commercial Discounts:605(Contract commercial discount for transaction with Huawei Cloud.) Partner Discounts:606(Contract commercial discount for transaction with distributors.) Discounts Set by Partner: 607(Discounts set by partners.)
  product_rating_results.[N].discount_rating_results.[N].amount
    number    Discounted amount.
  product_rating_results.[N].discount_rating_results.[N].measure_id
    integer    Measurement unit ID. 1: Yuan/Dollar
  product_rating_results.[N].discount_rating_results.[N].discount_name
    string    Discount name.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "amount": 8.128,
  "currency": "USD",
  "discount_amount": 0,
  "measure_id": 1,
  "official_website_amount": 8.128,
  "product_rating_results": [
    {
      "amount": 5.48,
      "discount_amount": 0,
      "discount_rating_results": [],
      "id": "1",
      "measure_id": 1,
      "official_website_amount": 5.48,
      "product_id": "00301-243025-0--0_merge"
    },
    {
      "amount": 0.028,
      "discount_amount": 0,
      "discount_rating_results": [],
      "id": "2",
      "measure_id": 1,
      "official_website_amount": 0.028,
      "product_id": "00301-290407774-0--1"
    },
    {
      "amount": 0.06,
      "discount_amount": 0,
      "discount_rating_results": [],
      "id": "3",
      "measure_id": 1,
      "official_website_amount": 0.06,
      "product_id": "00301-238601-0--0_merge"
    },
    {
      "amount": 2.56,
      "discount_amount": 0,
      "discount_rating_results": [],
      "id": "4",
      "measure_id": 1,
      "official_website_amount": 2.56,
      "product_id": "00301-290407706-0--1"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
