# CreateInstanceOrder

This API is used to create a CBH Instance subscription order.

- Service: CBH (CBH)
- API Version: v1
- Request: `POST /v1/{{project_id}}/cbs/period/order`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --charging_mode
    required    integer    body    Billing mode. - **0**: Yearly/Monthly
  --cloud_service_type
    required    string    body    Cloud service type. Default value: **hws.service.type.cbh**
  --instance_key
    required    integer    body    CBH instance ID.
  --period_num
    required    integer    body    Number of subscription periods. 
    - **period_type** is set to **2**: Monthly billed. Value range: [1, 9]
    - **periodType** is set to **3**: Yearly billed. Value range: [1, 10]
    - **periodType** is set to **5**: Can be left blank.
  --period_type
    required    integer    body    Subscription type 
    - **2**: By month.
    - **3**: By year.
    - **5**: Absolute required duration.
  --product_infos.[N].cloud_service_type
    required    string    body    Cloud service type. The value is fixed at **hws.service.type.cbh**.
  --product_infos.[N].product_id
    required    string    body    Product ID, which is obtained by calling the inquiry API.
  --product_infos.[N].resource_spec_code
    required    string    body    CBH instance specification ID. The format is "cbh.Edition.Asset specifications", for example: 
    - **cbh.basic.50**
    - **cbh.enhance.50**
    For more specifications, see [CBH Instance Editions](https://support.huaweicloud.com/intl/en-us/productdesc-cbh/cbh_01_0010.html).
  --product_infos.[N].resource_type
    required    string    body    CBH resource type. The value is fixed at **hws.resource.type.cbh.ins**.
  --region_id
    required    string    body    CBH instance region ID.
  --subscription_num
    required    integer    body    Number of subscriptions. The value is greater than 0.
  --is_auto_renew
    optional    integer    body    Specifies whether auto renew is enabled. 
    - **1**: Auto-renewal is enabled.
    - **0**: Auto-renewal is disabled (default).
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CBH CreateInstanceOrder/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CBH CreateInstanceOrder/v1 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "charging_mode": 0,
    "cloud_service_type": "string",
    "instance_key": 0,
    "is_auto_renew": 0,
    "period_num": 0,
    "period_type": 0,
    "product_infos": [
      {
        "cloud_service_type": "string",
        "product_id": "string",
        "resource_spec_code": "string",
        "resource_type": "string"
      }
    ],
    "region_id": "string",
    "subscription_num": 0
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CBH CreateInstanceOrder/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  order_id
    string    Order ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "order_id": "CS22121916213LOXW"
}
```
### Error response example (HTTP 400)

```json
{
  "description": "The request parameter is invalid.",
  "error_code": 400
}
```
### Error response example (HTTP 401)

```json
{
  "description": "Failed to verify the token.",
  "error_code": 401
}
```
### Error response example (HTTP 403)

```json
{
  "description": "Permissions required.",
  "error_code": 403
}
```
### Error response example (HTTP 404)

```json
{
  "description": "CBH instances not found.",
  "error_code": 404
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
