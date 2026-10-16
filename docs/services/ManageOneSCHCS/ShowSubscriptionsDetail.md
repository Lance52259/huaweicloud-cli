# ShowSubscriptionsDetail

根据购物车产品ID查询该产品的参数详情。
curl调用示例：
```
curl -i -k -H 'Accept:application/json' -H "X-Auth-Token:XXXXX" -H 'Content-Type:application/json;charset=utf8' -X GET https://accessip:port/rest/shoppingcart/v3.0/subscriptions/XX
```


- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`GET /rest/shoppingcart/v3.0/subscriptions/{{subscription_id}}`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --x-language
    optional    string    header    语言类型：中文zh-cn、英文en-us。
  --subscription_id
    required    string    path    订单号，最大长度36。
```

## 请求示例

```bash
hcloud ManageOneSCHCS ShowSubscriptionsDetail --cli-profile=profileName --subscription_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "add_time": "2020-06-13 06:28:37",
  "cloud_infra_id": null,
  "comments": "",
  "id": "20200613062837034546376",
  "is_update_tenancy": true,
  "operate_type": "apply",
  "order_type": "presave",
  "params": "{\"action\":\"create_volume\",\"count\":1,\"volumes\":[{\"backup_id\":null,\"source_volid\":null,\"snapshot_id\":null,\"count\":1,\"availability_zone\":\"fsp106.type1\",\"description\":\"\",\"size\":10,\"name\":\"volume-4802\",\"imageRef\":null,\"volume_type\":\"IPSAN\",\"metadata\":{\"hw:passthrough\":false},\"multiattach\":0,\"OS-SCH-HNT:scheduler_hints\":{}}],\"region_id\":\"cn-global-1\",\"display\":{\"zh_CN\":[{\"label\":\"区域\",\"type\":\"string\",\"value\":\"华北\"},{\"label\":\"可用分区\",\"type\":\"string\",\"value\":\"华为技术有限公司\"},{\"label\":\"数据来源\",\"type\":\"string\",\"value\":\"无\"},{\"label\":\"磁盘\",\"type\":\"string\",\"value\":\"数据盘\"},{\"label\":\"镜像\",\"type\":\"string\",\"value\":\"--\"},{\"label\":\"容量(GB)\",\"type\":\"string\",\"value\":10},{\"label\":\"该磁盘的IOPS上限\",\"type\":\"string\",\"value\":\"--\"},{\"label\":\"该磁盘的带宽上限(MB/s)\",\"type\":\"string\",\"value\":\"--\"},{\"label\":\"磁盘类型\",\"type\":\"string\",\"value\":\"IPSAN\"},{\"label\":\"磁盘模式\",\"type\":\"string\",\"value\":\"VBD\"},{\"label\":\"共享盘\",\"type\":\"string\",\"value\":\"否\"},{\"label\":\"磁盘名称\",\"type\":\"string\",\"value\":\"volume-4802\"}],\"en_US\":[{\"label\":\"Region\",\"type\":\"string\",\"value\":\"华北\"},{\"label\":\"AZ\",\"type\":\"string\",\"value\":\"华为技术有限公司\"},{\"label\":\"Data Source\",\"type\":\"string\",\"value\":\"None\"},{\"label\":\"Disk\",\"type\":\"string\",\"value\":\"Data disk\"},{\"label\":\"Image\",\"type\":\"string\",\"value\":\"--\"},{\"label\":\"Capacity(GB)\",\"type\":\"string\",\"value\":10},{\"label\":\"IOPS Upper Limit of the Disk\",\"type\":\"string\",\"value\":\"--\"},{\"label\":\"Bandwidth Upper Limit of the Disk (MB/s)\",\"type\":\"string\",\"value\":\"--\"},{\"label\":\"Disk Type\",\"type\":\"string\",\"value\":\"IPSAN\"},{\"label\":\"Device Type\",\"type\":\"string\",\"value\":\"VBD\"},{\"label\":\"Disk Sharing\",\"type\":\"string\",\"value\":\"No\"},{\"label\":\"Disk Name\",\"type\":\"string\",\"value\":\"volume-4802\"}]}}",
  "product_definition_params": "{\"en_US\":\"EVS\",\"zh_CN\":\"EVS\"}",
  "product_id": "90a9d438f0264cca8a38ba1277208c20",
  "project_id": "95d03eba84bd4faa8f58442a3b03066a",
  "rate_params": "[{\"params\":[{\"region_id\":\"cn-global-1\",\"az_id\":\"fsp106.type1\",\"cloud_service_type_code\":\"hws.service.type.ebs\",\"resource_type_code\":\"hws.resource.type.volume\",\"resource_spec_code\":\"IPSAN\",\"begin_time\":\"20200613060000\",\"end_time\":\"20200613070000\",\"accumulate_factor_name\":\"Duration\",\"accumulate_factor_value\":\"3600\",\"extend_params\":10}],\"unit\":{\"zh_CN\":\"小时\",\"en_US\":\"h\"}}]",
  "region_id": "cn-global-1",
  "secret_params": null,
  "service_type": "evs",
  "tenancy": "0",
  "time_zone": "GMT+08:00"
}
```

## 常见错误码

该云服务暂无内置错误码数据。
