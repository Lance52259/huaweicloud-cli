# CreateProductOrder

This API is used to place an order based on the billing mode and billing period.

- Service: DSC (DSC)
- API Version: v1
- Request: `POST /v1/{{project_id}}/period/order`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --charging_mode
    required    integer    body    Billing mode. The options are as follows: 0: yearly/monthly; 1: pay-per-use; 2: one-off.
  --cloud_service_type
    required    string    body    Cloud service type
  --period_num
    required    integer    body    Subscription periods
  --period_type
    required    integer    body    Subscription period type. The options are as follows: 2: month; 3: year.
  --product_infos.[N].cloud_service_type
    required    string    body    Cloud service type
  --product_infos.[N].product_id
    required    string    body    Product ID
  --product_infos.[N].resource_size
    required    integer    body    Number of databases supported by the product or the number of OBS scans supported by the product
  --product_infos.[N].resource_size_measure_id
    required    integer    body    Resource capacity measurement ID. The example values are as follows: 15: mbps (used when bandwidth is purchased), 17: gb (used when EVS disks are purchased), 14: number/time.
  --product_infos.[N].resource_spec_code
    required    string    body    Product code
  --product_infos.[N].resource_type
    required    string    body    Resource type
  --region_id
    required    string    body    ID of the region where the current project is, for example, xx-xx-1.
  --zone
    required    string    body    Country/Region
  --composite_product_id
    optional    string    body    Package ID
  --discount_id
    optional    string    body    Discount ID
  --is_auto_renew
    optional    integer    body    Auto-renewal
  --product_infos.[N].all_resource_names.[N]
    optional    array<string>    body    Resource list
  --product_infos.[N].display_id
    optional    string    body    Display ID
  --product_infos.[N].product_spec_desc
    optional    string    body    Product specification description
  --product_infos.[N].resource_name
    optional    string    body    Resource name
  --product_infos.[N].usage_factor
    optional    string    body    Coefficient in use
  --product_infos.[N].usage_measure_id
    optional    integer    body    Capacity measurement ID in use
  --product_infos.[N].usage_value
    optional    number    body    Value in use
  --promotion_activity_id
    optional    string    body    Promotion ID
  --promotion_info
    optional    string    body    Promotion information
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DSC CreateProductOrder --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DSC CreateProductOrder --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "charging_mode": 0,
    "cloud_service_type": "string",
    "composite_product_id": "string",
    "discount_id": "string",
    "is_auto_renew": 0,
    "period_num": 0,
    "period_type": 0,
    "product_infos": [
      {
        "all_resource_names": [
          {}
        ],
        "cloud_service_type": "string",
        "display_id": "string",
        "product_id": "string",
        "product_spec_desc": "string",
        "resource_name": "string",
        "resource_size": 0,
        "resource_size_measure_id": 0,
        "resource_spec_code": "string",
        "resource_type": "string",
        "usage_factor": "string",
        "usage_measure_id": 0,
        "usage_value": 0
      }
    ],
    "promotion_activity_id": "string",
    "promotion_info": "string",
    "region_id": "string",
    "zone": "string"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DSC CreateProductOrder --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  order_id
    string    Order ID
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "order_id": "xxxxxxxxxxxx"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "dsc.40000011",
  "error_msg": "Invalid parameter"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
