# ModifySubscriptionsDetail

Modify product details of the shopping cart, such as the quantity of products to be purchased, validity, bandwidth, memory, OS, and database capacity.
The sample for curl:
```
curl -i -k -H 'Accept:application/json' -H "X-Auth-Token:xxxx" -H 'Content-Type:application/json;charset=utf8' -X PUT -d'{"shoppingcarts": [{"order_type": "presave","operate_type": "apply","product_id": "90a9d438f0264cca8a38ba1277208c20","project_id": "95d03eba84bd4faa8f58442a3b03066a","cloud_infra_id": null,"service_type": "evs","comments": "","tenancy": "2020-07-14 15:59:59","time_zone": "Asia/Shanghai","secret_params": null,"params": "{\"action\":\"create_volume\",\"count\":1,\"volumes\":[{\"backup_id\":null,\"source_volid\":null,\"snapshot_id\":null,\"count\":1,\"availability_zone\":\"fsp106.type1\",\"description\":\"\",\"size\":10,\"name\":\"volume-634b\",\"imageRef\":null,\"volume_type\":\"IPSAN\",\"metadata\":{\"hw:passthrough\":false},\"multiattach\":0,\"OS-SCH-HNT:scheduler_hints\":{}}],\"region_id\":\"cn-global-1\",\"display\":{\"zh_CN\":[{\"label\":\"Region\",\"type\":\"string\",\"value\":\"NorthChina\"},{\"label\":\"Availability Zone\",\"type\":\"string\",\"value\":\"Huawei Technologies Co., Ltd.\"},{\"label\":\"Data Source\",\"type\":\"string\",\"value\":\"None\"},{\"label\":\"Disk\",\"type\":\"string\",\"value\":\"Data Disk\"},{\"label\":\"Image\",\"type\":\"string\",\"value\":\"--\"},{\"label\":\"Capacity(GB)\",\"type\":\"string\",\"value\":10},{\"label\":\"IOPS upper limit of the disk\",\"type\":\"string\",\"value\":\"--\"},{\"label\":\"Bandwidth upper limit of the disk(MB/s)\",\"type\":\"string\",\"value\":\"--\"},{\"label\":\"Disk Type\",\"type\":\"string\",\"value\":\"IPSAN\"},{\"label\":\"Disk Mode\",\"type\":\"string\",\"value\":\"VBD\"},{\"label\":\"Sharing Disk\",\"type\":\"string\",\"value\":\"No\"},{\"label\":\"Disk Name\",\"type\":\"string\",\"value\":\"volume-634b\"}],\"en_US\":[{\"label\":\"Region\",\"type\":\"string\",\"value\":\"NorthChina\"},{\"label\":\"AZ\",\"type\":\"string\",\"value\":\"Huawei Technologies Co., Ltd.\"},{\"label\":\"Data Source\",\"type\":\"string\",\"value\":\"None\"},{\"label\":\"Disk\",\"type\":\"string\",\"value\":\"Data disk\"},{\"label\":\"Image\",\"type\":\"string\",\"value\":\"--\"},{\"label\":\"Capacity(GB)\",\"type\":\"string\",\"value\":10},{\"label\":\"IOPS Upper Limit of the Disk\",\"type\":\"string\",\"value\":\"--\"},{\"label\":\"Bandwidth Upper Limit of the Disk (MB/s)\",\"type\":\"string\",\"value\":\"--\"},{\"label\":\"Disk Type\",\"type\":\"string\",\"value\":\"IPSAN\"},{\"label\":\"Device Type\",\"type\":\"string\",\"value\":\"VBD\"},{\"label\":\"Disk Sharing\",\"type\":\"string\",\"value\":\"No\"},{\"label\":\"Disk Name\",\"type\":\"string\",\"value\":\"volume-634b\"}]}}","region_id": "cn-global-1","id": "20200613033853324368645","rate_params": "[{\"params\":[{\"region_id\":\"cn-global-1\",\"az_id\":\"fsp106.type1\",\"cloud_service_type_code\":\"hws.service.type.ebs\",\"resource_type_code\":\"hws.resource.type.volume\",\"resource_spec_code\":\"IPSAN\",\"begin_time\":\"20200613030000\",\"end_time\":\"20200613040000\",\"accumulate_factor_name\":\"Duration\",\"accumulate_factor_value\":\"3600\",\"extend_params\":10}],\"unit\":{\"zh_CN\":\"h\",\"en_US\":\"h\"}}]","add_time":"2020-07-14 12:59:59","is_update_tenancy": true}]}' https://accessip:port/rest/shoppingcart/v3.0/subscriptions
```


- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `PUT /rest/shoppingcart/v3.0/subscriptions`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --x-language
    optional    string    header    Indicates the language used when the operation is performed. The value can be zh-cn (Chinese) or en-us (English).
  --shoppingcarts.[N].add_time
    optional    string    body    Indicates time when the product is added to the shopping cart.
  --shoppingcarts.[N].cloud_infra_id
    optional    string    body    Indicates the resource pool ID.The ID can contain a maximum of 64 characters.
  --shoppingcarts.[N].comments
    optional    string    body    Indicates the remarks for the subscription. The value can contain a maximum of 1024 characters.
  --shoppingcarts.[N].id
    optional    string    body    subscriptionId.The value can contain a maximum of 36 characters.
  --shoppingcarts.[N].is_update_tenancy
    optional    boolean    body    Indicates whether to allow to modify the expiring date.The value can be true or false.
  --shoppingcarts.[N].operate_type
    optional    string    body    Indicates the order type. Value apply indicates an application order.
  --shoppingcarts.[N].order_type
    optional    string    body    Indicates if or not add to shopping cart. Value presave indicates adding to shopping cart.
  --shoppingcarts.[N].params
    optional    string    body    Indicates the specifications information in JSON format. The value can contain a maximum of 3M characters.
  --shoppingcarts.[N].product_definition_params
    optional    string    body    Indicates a product parameter. The value can contain a maximum of 1024 characters. for example, "{\"en_US\":\"XXXX\",\"zh_CN\":\"XXXX\"}".
  --shoppingcarts.[N].product_id
    optional    string    body    Indicates the product ID. The ID can contain a maximum of 36 characters. The value of this parameter is available only for application orders.
  --shoppingcarts.[N].project_id
    optional    string    body    Indicates the resource space ID. The ID can contain a maximum of 36 characters.
  --shoppingcarts.[N].rate_params
    optional    string    body    rate params. The value can contain a maximum of 500000 characters.
  --shoppingcarts.[N].region_id
    optional    string    body    Indicates the region ID.The value can contain a maximum of 36 characters.
  --shoppingcarts.[N].secret_params
    optional    string    body    Indicates the sensitive information. The value can contain a maximum of 3M characters.
  --shoppingcarts.[N].service_type
    optional    string    body    Indicates the service type. The value can contain a maximum of 32 characters.
  --shoppingcarts.[N].tenancy
    optional    string    body    Indicates the validity period. The value can be 0 or a string in time format. Value 0 indicates that the validity period is not limited. This parameter is valid only when type is set to apply or delay.
  --shoppingcarts.[N].time_zone
    optional    string    body    Indicates the time zone.
```

## Examples

1. Run `hcloud ManageOneSCHCS ModifySubscriptionsDetail --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS ModifySubscriptionsDetail --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "shoppingcarts": [
      {
        "add_time": "value",
        "cloud_infra_id": "value",
        "comments": "value",
        "id": "value",
        "is_update_tenancy": true,
        "operate_type": "value",
        "order_type": "value",
        "params": "value",
        "product_definition_params": "value",
        "product_id": "value",
        "project_id": "value",
        "rate_params": "value",
        "region_id": "value",
        "secret_params": "value",
        "service_type": "value",
        "tenancy": "value",
        "time_zone": "value"
      }
    ]
  }
}
```

```bash
hcloud ManageOneSCHCS ModifySubscriptionsDetail --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

No built-in error code data for this service.
