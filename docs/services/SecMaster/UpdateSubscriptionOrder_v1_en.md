# UpdateSubscriptionOrder

This API is used to update a subscribed resource.

- Service: SecMaster (SecMaster)
- API Version: v1
- Request: `PUT /v1/{{project_id}}/subscriptions/orders`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    required    string    header    Current language.
  --operate_type
    required    string    body    Operation type in the pay-per-use or yearly/monthly scenario.
    For example, you want to increase or decrease the quota, upgrade or downgrade the specifications, and change the billing mode from pay-per-use to yearly/monthly.
    UPGRADE: upgrading the specifications; **ADDITION**: increasing the quota. **DECREASE**: decreasing the quota. **POSTPAID_2_PREPAID**: changing from pay-per-use to yearly/monthly billing.
    Note: Currently, specification scale-down is not supported. For example, you cannot change the service from the professional edition to the standard or basic edition.
  --scene
    required    string    body    Operation scenario. **PREPAID**: yearly/monthly billing; **POSTPAID**: pay-per-use billing.
  --product_list.[N].resource_id
    optional    string    body    Resource ID to be changed.
  --product_list.[N].resource_size
    optional    integer    body    Resource quota after the change.
    If **operate_type **is set to **addition**, the value of **resource_size** must be greater than that of **resource_id**. If **operate_type** is set to **decrease**, the value of **resource_size** must be less than that of **resource_id** and greater than or equal to the number of ECSs in the current project.
  --product_list.[N].resource_spec_code
    optional    string    body    Flavor after the modification.
  --product_list.[N].resource_type
    optional    string    body    Resource type after the change.
  --promotion_info
    optional    string    body    Promotion discount information.
  --tag_list.[N].key
    optional    string    body    Key.
    A maximum of 36 characters are allowed. Only letters, digits, hyphens (-), underscores (_), and Unicode characters (\u4E00-\u9FFF) are allowed.
  --tag_list.[N].value
    optional    string    body    Value. A maximum of 43 characters are allowed. The value can be an empty string. The character set is as follows: A-Z, a-z, 0-9, periods (.), hyphens (-), underscores (_), and Unicode characters (\u4E00-\u9FFF).
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud SecMaster UpdateSubscriptionOrder/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SecMaster UpdateSubscriptionOrder/v1 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "operate_type": "UPGRADE",
    "product_list": [
      {
        "resource_id": "29862637-8c2f-4e99-a7bf-abb725500c25",
        "resource_size": 1,
        "resource_spec_code": "secmaster.professional",
        "resource_type": "xxx.resource.type.secmaster.typical"
      }
    ],
    "promotion_info": "0",
    "scene": "PREPAID",
    "tag_list": [
      {
        "key": "dept",
        "value": "dev"
      }
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud SecMaster UpdateSubscriptionOrder/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  order_id
    string    ID of the order for creating or changing a resource. This parameter is returned only when **scene** is set to **PREPAID**.
  order_status
    integer    Order update status. **1**: The order is changed successfully. **5**: The order fails to be changed.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "order_id": "CS2510212051NLDL4",
  "order_status": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
