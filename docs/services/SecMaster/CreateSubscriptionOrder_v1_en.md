# CreateSubscriptionOrder

This API is used to enable or configure the subscription to SecMaster.

- Service: SecMaster (SecMaster)
- API Version: v1
- Request: `POST /v1/{{project_id}}/subscriptions/orders`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    required    string    header    Current environment language. The value can be **zh-cn** or **en-us**.
  --operate_type
    required    string    body    Operation type. The value can be **CREATE** (creation) or **ALERT_CONFIG** (order usage warning configuration). The value is case insensitive.
  --scene
    required    string    body    Scenario description. The value can be **PREPAID** (yearly/monthly billing), **POSTPAID** (pay-per-use billing), or **CONFIG** (resource usage configuration). The default value is **PREPAID**. The value is case-insensitive.
  --config.alert_config.enable
    optional    boolean    body    Enabling or disabling of current alert configuration. **true**: enabled; **false**: disabled.
  --config.alert_config.topic_urn
    optional    string    body    Associated SMN topic. When **type** is set to **smn**, this parameter can be set. The default value is empty.
  --config.alert_config.type
    optional    string    body    Supported order alarm types. SMN is the message protocol, and MC is the message center.
  --config.threshold_list.[N].enable
    optional    boolean    body    Alert reporting settings of the current resource type.
  --config.threshold_list.[N].resource_spec_code
    optional    string    body    Resource type.
  --config.threshold_list.[N].source_resource_spec_code
    optional    string    body    Original resource type.
  --config.threshold_list.[N].threshold
    optional    number    body    Threshold.
  --config.threshold_list.[N].unit
    optional    string    body    Unit of the threshold. The options are %, MB, and GB.
    If the unit is **%**, the maximum threshold is **95**.
  --is_auto_renew
    optional    integer    body    Whether to automatically renew the subscription. This parameter is mandatory when **scene** is set to **PREPAID**. If this parameter is left empty, the subscription is not automatically renewed.
    **1**: Auto renewal is enabled.
    **0** (default): Auto renewal is disabled.
  --period_num
    optional    integer    body    Number of subscription periods. This parameter is mandatory when **scene** is set to **PREPAID**.
    The value must be greater than 0 to avoid reporting an error.
    If **period_type** is set to **2**, the value range is [1, 9]. If **period_type** is set to **3**, the value range is [1, 3].
  --period_type
    optional    integer    body    Subscription period type. This parameter is mandatory when **scene** is set to **PREPAID**.
    **2**: monthly
    **3**: yearly
  --product_list.[N].resource_size
    optional    integer    body    Subscription quantity.
  --product_list.[N].resource_spec_code
    optional    string    body    Resource specification code.
  --product_list.[N].resource_type
    optional    string    body    Resource type.
  --promotion_info
    optional    string    body    Promotion discount information.
    String, JSON format.
  --tag_list.[N].key
    optional    string    body    Key.
    A maximum of 36 characters are allowed. Only letters, digits, hyphens (-), underscores (_), and Unicode characters (\u4E00-\u9FFF) are allowed.
  --tag_list.[N].value
    optional    string    body    Value. A maximum of 43 characters are allowed. The value can be an empty string. The character set is as follows: A-Z, a-z, 0-9, periods (.), hyphens (-), underscores (_), and Unicode characters (\u4E00-\u9FFF).
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud SecMaster CreateSubscriptionOrder/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SecMaster CreateSubscriptionOrder/v1 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "config": {
      "alert_config": {
        "enable": false,
        "topic_urn": "urn:smn:demo-region:07b0ce6bc80026fa2f4ac004953d4a7a:csb-subscriptions-create",
        "type": "SMN"
      },
      "threshold_list": [
        {
          "enable": true,
          "resource_spec_code": "siem.collection",
          "source_resource_spec_code": "csb.professional",
          "threshold": 20,
          "unit": "GB"
        }
      ]
    },
    "is_auto_renew": 1,
    "operate_type": "CREATE",
    "period_num": 1,
    "period_type": 2,
    "product_list": [
      {
        "resource_size": 1,
        "resource_spec_code": "secmaster.professional",
        "resource_type": "xxx.resource.type.secmaster.typical"
      }
    ],
    "promotion_info": "string",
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
hcloud SecMaster CreateSubscriptionOrder/v1 --cli-profile=profileName --cli-jsonInput=request.json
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
