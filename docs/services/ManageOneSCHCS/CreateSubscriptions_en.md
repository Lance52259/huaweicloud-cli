# CreateSubscriptions

Create subscriptions. Subscription interface, which is recommended for online services.
The sample for curl:
```
curl -i -k -H 'Accept:application/json' -H "X-Auth-Token:XXXXX" -H 'Content-Type:application/json;charset=utf8' -X POST -d'{"cloud_services":[{"cloud_service_endpoint":"https://accessip:port/hss/v1/864fb898f543476eb6236d704d33b04e/hss/mo_open_resource","cloud_service_form":"{\"cloudServiceType\":\"hws.service.type.hss\",\"productId\":\"841730d5fa8b42759f931ba3e1df01f8\",\"regionId\":\"sa-fb-1\",\"resourceSpecCode\":\"hss.version.enterprise\",\"resourceType\":\"hws.resource.type.hss\",\"subscriptionNum\":1}","cloud_service_id":"hss","cloud_service_method":"POST","operate_type":"apply","product_id":"841730d5fa8b42759f931ba3e1df01f8","product_spec_desc":"{\"display\":{\"en_US\":[{\"label\":\"Region\",\"type\":\"string\",\"value\":\"sa-fb-1\"},{\"label\":\"Version\",\"type\":\"string\",\"value\":\"Enterprise\"}],\"zh_CN\":[{\"label\":\"Region\",\"type\":\"string\",\"value\":\"EastSouth(hss)\"},{\"label\":\"Version \",\"type\":\"string\",\"value\":\"Enterprise\"}]}}","region_id":"sa-fb-1","subscription_num":1}],"tenant_id":"864fb898f543476eb6236d704d33b04e"}' https://accessip:port/rest/subscription/v3.1/subscriptions
```


- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `POST /rest/subscription/v3.1/subscriptions`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --x-language
    optional    string    header    Indicates the language. The value can be zh-cn (Chinese) or en-us (English).
  --cloud_services.[N].cloud_service_endpoint
    required    string    body    URL for calling back the cloud service. The value contains a maximum of 1024 characters.
  --cloud_services.[N].cloud_service_form
    required    string    body    Parameters for calling back the cloud service. The value contains a maximum of 4096 characters.
  --cloud_services.[N].cloud_service_id
    required    string    body    Service ID. The value contains a maximum of 64 characters.
  --cloud_services.[N].operate_type
    required    string    body    Indicates the order type. Value apply indicates an application order. Value modify indicates a change order. Value delete indicates a deletion order. Value delay indicates an extension order. Value softdelete indicates an order added to the recycle bin. Value restore indicates an order restored from the recycle bin. Value snapshot indicates a snapshot order. The type of Service Operate defined type.The value can contain a maximum of 64 characters.
  --cloud_services.[N].product_spec_desc
    required    string    body    Parameters. Input parameter information in the cloud service interface into this field. Cannot contain sensitive information. Maximum length 10000.
    JSON structure, requirements:
    1. The display attribute must exist in all operations. Manageone will take the contents as order details and operation log details to present to the user. Example:
     { "display": {
        "en_US": [
                    {
                    "type": "string",
                    "value": "Shenzhen Guangdong",
                    "label": "province"
                    },
                    {
                    "label": "region",
                    "type": "string",
                    "value": "shenzhen-region-1"
                    }
                 ]
        "zh_CN": [
                    {
                    "type": "string",
                    "Value": "Shenzhen City, Guangdong Province",
                    "Label": "province"
                    }
                 ]
      }
    }
    Where label is the name of the parameter presented to the user; type is the type of the parameter value, which is temporarily fixed to string; value is the specific value of the parameter. It needs to be internationalized by operating the language environment at that time.
    If it is a change operation, the parameters before the change are placed in the olddisplay parameter, and the structure and requirements are the same as that of display; the parameters after the change are placed in the display parameter.
  --cloud_services.[N].region_id
    required    string    body    Region ID. The value contains a maximum of 64 characters.
  --cloud_services.[N].subscription_num
    required    integer    body    Number of cloud services subscribed to. The value range is 0 to 1000.
  --cloud_services.[N].attachment_key
    optional    string    body    Indicates Associated Attachments Random Code
  --cloud_services.[N].available_zone_id
    optional    string    body    AZ. The value contains a maximum of 64 characters.
  --cloud_services.[N].cloud_federated_id
    optional    string    body    Indicates the cloud federated ID. The ID can contain a maximum of 64 characters.
  --cloud_services.[N].cloud_service_method
    optional    string    body    Type of the URL for calling back the cloud service. The value can contain a maximum of 8 characters. The value can be POST, PUT, or DELETE. The default value is POST.
  --cloud_services.[N].cloud_service_type
    optional    string    body    Type of the primary cloud service purchased by the user. The value contains a maximum of 64 characters.
  --cloud_services.[N].comments
    optional    string    body    Remarks. The value contains a maximum of 1024 characters.
  --cloud_services.[N].contract_number
    optional    string    body    Indicates the number of the contract associated with the order.The value contains a maximum of 50 characters.
  --cloud_services.[N].delay_implement_time
    optional    integer    body    Indicates the delayed implementation timestamp of the order.The milliseconds of a specified time.
  --cloud_services.[N].enterprise_project_id
    optional    string    body    Enterprise project ID. The value contains a maximum of 64 characters.
  --cloud_services.[N].hw_subscription_id
    optional    string    body    Indicates the huaweicloud order ID. The ID can contain a maximum of 36 characters.
  --cloud_services.[N].is_update_tenancy
    optional    boolean    body    Indicates whether to allow to modify the expiring date.The value can be true or false.
  --cloud_services.[N].old_subscription_id
    optional    string    body    Indicates the original order ID. The ID can contain a maximum of 36 characters.
  --cloud_services.[N].product_id
    optional    string    body    Indicates the product ID. The ID can contain a maximum of 36 characters. The value of this required wehen the operate type is apply.
  --cloud_services.[N].quotas
    optional    string    body    Indicates the Servicebroker quotas,Json format:[{"projectId":"projectId","regionId":"regionId","usages":[{"resources":[{"resource":"firewall","used":1.0}],"serviceId":"vpc"}],"userId":"userId"}].The value can contain a maximum of 4096 characters.(Deprecated)
  --cloud_services.[N].rate_params
    optional    string    body    Indicates the parameter to check the payment in json format,"[{'price': 'price','params': [the params of searching price],'unit': {'zh_CN': 'Chinese unit','en_US': 'english unit'}}]",The value contains a maximum of 500000 characters.
  --cloud_services.[N].reason
    optional    string    body    Indicates the reason for application.The value can contain a maximum of 1024 characters.
  --cloud_services.[N].resource_info
    optional    string    body    Non application order, need to carry,The value contains a maximum of 20000 characters.
        {'ids':[
          {
          'ID':, resource ID
          'tenacy': valid period is optional. (it is required for extension orders. The valid period is the specific time. Please calculate it as yyyy MM DD 23:59:59 according to the current time zone and transfer it to UTC time for distribution.)
          'service type': service type. If the service type of a resource is inconsistent with the service type of the outer layer, the service type needs to be specified separately
          'name': name of resource instance
          }
         ]
        }
  --cloud_services.[N].tenancy
    optional    string    body    Indicates the validity period. The value can be 0 or a string in time format. Value 0 indicates that the validity period is not limited. This parameter is valid only when type is set to apply or delay.
  --cloud_services.[N].time_zone
    optional    string    body    Indicates the time zone. For example Asia/Shanghai.
  --cloud_services.[N].timeout_interval
    optional    integer    body    Indicates the timeout interval of the order.The value range is -1 to 1000,unit is hour.
  --tenant_id
    optional    string    body    Resource Space ID. The value contains a maximum of 36 characters.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ManageOneSCHCS CreateSubscriptions --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS CreateSubscriptions --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "cloud_services": [
      {
        "attachment_key": "value",
        "available_zone_id": "value",
        "cloud_federated_id": "value",
        "cloud_service_endpoint": "value",
        "cloud_service_form": "value",
        "cloud_service_id": "value",
        "cloud_service_method": "value",
        "cloud_service_type": "value",
        "comments": "value",
        "contract_number": "value",
        "delay_implement_time": 1,
        "enterprise_project_id": "value",
        "hw_subscription_id": "value",
        "is_update_tenancy": true,
        "old_subscription_id": "value",
        "operate_type": "value",
        "product_id": "value",
        "product_spec_desc": "value",
        "quotas": "value",
        "rate_params": "value",
        "reason": "value",
        "region_id": "value",
        "resource_info": "value",
        "subscription_num": 1,
        "tenancy": "value",
        "time_zone": "value",
        "timeout_interval": 1
      }
    ],
    "tenant_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ManageOneSCHCS CreateSubscriptions --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "purchases": [
    {
      "subscription_id": "377649ff-d112-4e22-b270-e89a57a3ccad"
    }
  ]
}
```

## Common Error Codes

No built-in error code data for this service.
