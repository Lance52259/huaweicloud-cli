# ShowSubscriptionsDetail

Query parameter details about the product based on the product ID in the shopping cart.
The sample for curl:
```
curl -i -k -H 'Accept:application/json' -H "X-Auth-Token:XXXXX" -H 'Content-Type:application/json;charset=utf8' -X GET https://accessip:port/rest/shoppingcart/v3.0/subscriptions/XX
```


- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `GET /rest/shoppingcart/v3.0/subscriptions/{{subscription_id}}`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --x-language
    optional    string    header    Indicates the language. The value can be zh-cn (Chinese) or en-us (English).
  --subscription_id
    required    string    path    Indicates the order ID. The ID can contain a maximum of 36 characters.
```

## Examples

```bash
hcloud ManageOneSCHCS ShowSubscriptionsDetail --cli-profile=profileName --subscription_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "add_time": "2020-06-13 06:28:37",
  "cloud_infra_id": null,
  "comments": "",
  "id": "20200613062837034546376",
  "is_update_tenancy": true,
  "operate_type": "apply",
  "order_type": "presave",
  "params": "{\"action\":\"create_volume\",\"count\":1,\"volumes\":[{\"backup_id\":null,\"source_volid\":null,\"snapshot_id\":null,\"count\":1,\"availability_zone\":\"fsp106.type1\",\"description\":\"\",\"size\":10,\"name\":\"volume-4802\",\"imageRef\":null,\"volume_type\":\"IPSAN\",\"metadata\":{\"hw:passthrough\":false},\"multiattach\":0,\"OS-SCH-HNT:scheduler_hints\":{}}],\"region_id\":\"cn-global-1\",\"display\":{\"zh_CN\":[{\"label\":\"Region\",\"type\":\"string\",\"value\":\"NorthChina\"},{\"label\":\"Availability Zone\",\"type\":\"string\",\"value\":\"Huawei Technologies Co., Ltd.\"},{\"label\":\"DataSource\",\"type\":\"string\",\"value\":\"None\"},{\"label\":\"Disk\",\"type\":\"string\",\"value\":\"Data Disk\"},{\"label\":\"Image\",\"type\":\"string\",\"value\":\"--\"},{\"label\":\"Capacity(GB)\",\"type\":\"string\",\"value\":10},{\"label\":\"IOPS upper limit of the disk\",\"type\":\"string\",\"value\":\"--\"},{\"label\":\"Bandwidth upper limit of the disk(MB/s)\",\"type\":\"string\",\"value\":\"--\"},{\"label\":\"Disk Type\",\"type\":\"string\",\"value\":\"IPSAN\"},{\"label\":\"Disk Mode\",\"type\":\"string\",\"value\":\"VBD\"},{\"label\":\"Sharing Disk\",\"type\":\"string\",\"value\":\"No\"},{\"label\":\"Disk Name\",\"type\":\"string\",\"value\":\"volume-4802\"}],\"en_US\":[{\"label\":\"Region\",\"type\":\"string\",\"value\":\"NorthChina\"},{\"label\":\"AZ\",\"type\":\"string\",\"value\":\"Huawei Technologies Co., Ltd.\"},{\"label\":\"Data Source\",\"type\":\"string\",\"value\":\"None\"},{\"label\":\"Disk\",\"type\":\"string\",\"value\":\"Data disk\"},{\"label\":\"Image\",\"type\":\"string\",\"value\":\"--\"},{\"label\":\"Capacity(GB)\",\"type\":\"string\",\"value\":10},{\"label\":\"IOPS Upper Limit of the Disk\",\"type\":\"string\",\"value\":\"--\"},{\"label\":\"Bandwidth Upper Limit of the Disk (MB/s)\",\"type\":\"string\",\"value\":\"--\"},{\"label\":\"Disk Type\",\"type\":\"string\",\"value\":\"IPSAN\"},{\"label\":\"Device Type\",\"type\":\"string\",\"value\":\"VBD\"},{\"label\":\"Disk Sharing\",\"type\":\"string\",\"value\":\"No\"},{\"label\":\"Disk Name\",\"type\":\"string\",\"value\":\"volume-4802\"}]}}",
  "product_definition_params": "{\"en_US\":\"EVS\",\"zh_CN\":\"EVS\"}",
  "product_id": "90a9d438f0264cca8a38ba1277208c20",
  "project_id": "95d03eba84bd4faa8f58442a3b03066a",
  "rate_params": "[{\"params\":[{\"region_id\":\"cn-global-1\",\"az_id\":\"fsp106.type1\",\"cloud_service_type_code\":\"hws.service.type.ebs\",\"resource_type_code\":\"hws.resource.type.volume\",\"resource_spec_code\":\"IPSAN\",\"begin_time\":\"20200613060000\",\"end_time\":\"20200613070000\",\"accumulate_factor_name\":\"Duration\",\"accumulate_factor_value\":\"3600\",\"extend_params\":10}],\"unit\":{\"zh_CN\":\"h\",\"en_US\":\"h\"}}]",
  "region_id": "cn-global-1",
  "secret_params": null,
  "service_type": "evs",
  "tenancy": "0",
  "time_zone": "GMT+08:00"
}
```

## Common Error Codes

No built-in error code data for this service.
