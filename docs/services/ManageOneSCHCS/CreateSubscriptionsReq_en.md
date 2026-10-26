# CreateSubscriptionsReq

Create subscriptions. Subscription interface, which is the original HCS subscription interface. (Used for HCS services, not recommended for online services)
The sample for curl:
```
curl -i -k -H 'Accept:application/json' -H "X-Auth-Token:XXXXX" -H 'Content-Type:application/json;charset=utf8' -X POST -d'{"subscriptions": [{"order_type": "presave","operate_type": "apply","product_id": "bb22d9dde7304c529568826e48f5ff28","project_id": "d559a3fc329443efbee79b555d9b332a","region_id": "cn-global-171","cloud_infra_id": "global-171","service_type": "vpc","comments": "","tenancy": 0,"time_zone": "GMT+08:00","secret_params": "","params": "{\"regionId\":\"cn-global-171\",\"tenant_id\":\"d559a3fc329443efbee79b555d9b332a\",\"vpc\":{\"name\":\"vpc-97ad\",\"external_gateway_info\":{\"network_id\":\"e5f71c03-171c-438f-9b75-a76dd9c51a83\"}},\"subnet\":{\"regionId\":\"cn-global-171\",\"tenantId\":\"d559a3fc329443efbee79b555d9b332a\",\"availableZoneId\":\"\",\"name\":\"subnet-97ae\",\"dhcpEnable\":true,\"cidr\":\"accessip/24\",\"gatewayIp\":\"accessip\",\"dnsList\":[\"accessip\",\"accessip\"]},\"display\":{\"en_US\":[{\"label\":\"Region\",\"value\":\"NorthChina(orderp1)\",\"type\":\"string\"},{\"label\":\"VPC Name\",\"value\":\"vpc-97ad\",\"type\":\"string\"},{\"label\":\"External Network\",\"value\":\"dummy_external_network\",\"type\":\"string\"}],\"zh_CN\":[{\"label\":\"Region\",\"value\":\"NorthChina(orderp1)\",\"type\":\"string\"},{\"label\":\"VPC Name\",\"value\":\"vpc-97ad\",\"type\":\"string\"},{\"label\":\"External network\",\"value\":\"dummy_external_network\",\"type\":\"string\"}]}}","old_subscription_id": "bb22d9dde7304c5295688adsadfp9f18","force_delay": false,"partial_delay": false,"rate_params": "","contract_number": "7304c5295688a","is_update_tenancy": true}]}' https://accessip:port/rest/subscription/v3.0/subscriptions
```


- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `POST /rest/subscription/v3.0/subscriptions`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --x-language
    optional    string    header    Indicates the language. The value can be zh-cn (Chinese) or en-us (English).
  --subscriptions.[N].operate_type
    required    string    body    Indicates the order type. Value apply indicates an application order. Value modify indicates a change order. Value delete indicates a deletion order. Value delay indicates an extension order. Value softdelete indicates an order added to the recycle bin. Value restore indicates an order restored from the recycle bin. Value snapshot indicates a snapshot order. The type of Service Operate defined type.The value can contain a maximum of 64 characters.
  --subscriptions.[N].region_id
    required    string    body    Indicates the region ID. The ID can contain a maximum of 36 characters.
  --subscriptions.[N].service_type
    required    string    body    Indicates the service type. The value can contain a maximum of 32 characters.
  --subscriptions.[N].attachment_key
    optional    string    body    Indicates Associated Attachments Random Code.The value can contain a maximum of 36 characters.
  --subscriptions.[N].cloudServiceForm
    optional    string    body    Indicates the request param of the order.The value can contain a maximum of 66000 characters.
  --subscriptions.[N].cloud_infra_id
    optional    string    body    Indicates the resource pool ID.The ID can contain a maximum of 64 characters.
  --subscriptions.[N].comments
    optional    string    body    Indicates the remarks for the subscription.The value can contain a maximum of 1024 characters.
  --subscriptions.[N].contract_number
    optional    string    body    Indicates the number of the contract associated with the order.The value can contain a maximum of 50 characters.
  --subscriptions.[N].delay_implement_time
    optional    integer    body    Indicates the delayed implementation timestamp of the order.
  --subscriptions.[N].force_delay
    optional    boolean    body    Indicates whether to forcibly extend the resources to the same validity period. The value can be true or false.
  --subscriptions.[N].is_update_tenancy
    optional    boolean    body    Indicates whether to allow to modify the expiring date.The value can be true or false.
  --subscriptions.[N].old_subscription_id
    optional    string    body    Indicates the original order ID. The ID can contain a maximum of 36 characters.
  --subscriptions.[N].order_ext_params
    optional    string    body    Indicates the extended parameters.The value can contain a maximum of 5120 characters.
  --subscriptions.[N].order_type
    optional    string    body    Indicates if or not adding to shopping cart. Value presave indicates to add shopping cart.
  --subscriptions.[N].params
    optional    string    body    Parameters. Input parameter information in the cloud service interface into this field. Cannot contain sensitive information. Maximum length 3M.
    JSON structure, requirements:
    1. Application operation, the count attribute must be selected, and the number of instances to store the application
    2. The display attribute must exist in all operations. Manageone will take the contents as order details and operation log details to present to the user. Example:
      "display": {
        "en_US": [{
            "type": "string",
            "value": "Shenzhen Guangdong",
            "label": "province"
        },{
            "label": "region",
            "type": "string",
            "value": "shenzhen-region-1"
        }],
        "zh_CN": [{
            "type": "string",
            "Value": "Shenzhen City, Guangdong Province",
            "Label": "province"
        }]
      }
    Where label is the name of the parameter presented to the user; type is the type of the parameter value, which is temporarily fixed to string; value is the specific value of the parameter. It needs to be internationalized by operating the language environment at that time.
    If it is a change operation, the parameters before the change are placed in the olddisplay parameter, and the structure and requirements are the same as that of display; the parameters after the change are placed in the display parameter.
    3. Non application order, need to carry
    {
      "ids":[{
          "ID": "resource ID",
          "tenacy": "valid period is optional. (it is required for extension orders. The valid period is the specific time. Please calculate it as yyyy MM DD 23:59:59 according to the current time zone and transfer it to UTC time for distribution.)",
          "service_type": "service type. If the service type of a resource is inconsistent with the service type of the outer layer, the service type needs to be specified separately",
          "name": "name of resource instance"
      }]
    }
  --subscriptions.[N].partial_delay
    optional    boolean    body    Indicates whether to extend some resources (Resources with an extended validity period greater than the current validity period). Value true indicates that some resources are to be extended. Value false indicates that some resources are not to be extended.The value can be true or false.
  --subscriptions.[N].pre_order_id
    optional    string    body    Indicates the pre order ID. The ID can contain a maximum of 36 characters.
  --subscriptions.[N].product_id
    optional    string    body    Indicates the product ID. The ID can contain a maximum of 36 characters. The value of this required when the operate type is apply.
  --subscriptions.[N].project_id
    optional    string    body    Indicates the resource space ID. The ID can contain a maximum of 36 characters.The value of this required when the operate type is apply.
  --subscriptions.[N].quotas
    optional    string    body    Indicates the Servicebroker quotas,Json format:[{"projectId":"projectId","regionId":"regionId","usages":[{"resources":[{"resource":"firewall","used":1.0}],"serviceId":"vpc"}],"userId":"userId"}].The value can contain a maximum of 4096 characters.(Deprecated)
  --subscriptions.[N].rate_params
    optional    string    body    Indicates the parameter to check the payment in json format,"[{'price': 'price','params': [the params of searching price],'unit': {'zh_CN': 'Chinese unit','en_US': 'english unit'}}]", The value can contain a maximum of 500000 characters.
  --subscriptions.[N].reason
    optional    string    body    Indicates the reason for application.The value can contain a maximum of 1024 characters.
  --subscriptions.[N].secret_params
    optional    string    body    Indicates the sensitive information. For example password, Parameter structure cloud service awareness.The value can contain a maximum of 3M.
  --subscriptions.[N].tenancy
    optional    string    body    Indicates the validity period. The value can be 0 or a string in time format. Value 0 indicates that the validity period is not limited. This parameter is valid only when type is set to apply or delay.
  --subscriptions.[N].time_zone
    optional    string    body    Indicates the time zone. For example Asia/Shanghai.
  --subscriptions.[N].timeout_interval
    optional    integer    body    Indicates the timeout interval of the order.The value range is -1 to 1000,unit is hour.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ManageOneSCHCS CreateSubscriptionsReq --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS CreateSubscriptionsReq --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "subscriptions": [
      {
        "attachment_key": "value",
        "cloudServiceForm": "value",
        "cloud_infra_id": "value",
        "comments": "value",
        "contract_number": "value",
        "delay_implement_time": 1,
        "force_delay": true,
        "is_update_tenancy": true,
        "old_subscription_id": "value",
        "operate_type": "value",
        "order_ext_params": "value",
        "order_type": "value",
        "params": "value",
        "partial_delay": true,
        "pre_order_id": "value",
        "product_id": "value",
        "project_id": "value",
        "quotas": "value",
        "rate_params": "value",
        "reason": "value",
        "region_id": "value",
        "secret_params": "value",
        "service_type": "value",
        "tenancy": "value",
        "time_zone": "value",
        "timeout_interval": 1
      }
    ]
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ManageOneSCHCS CreateSubscriptionsReq --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "error_details": null,
  "expected_total": "1",
  "purchases": [
    {
      "subscription_id": "377649ff-d112-4e22-b270-e89a57a3ccad"
    }
  ]
}
```

## Common Error Codes

No built-in error code data for this service.
