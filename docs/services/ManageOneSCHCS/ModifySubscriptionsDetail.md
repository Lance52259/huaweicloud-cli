# ModifySubscriptionsDetail

修改购物车产品详情，如购买数量、申请时长、带宽、内存、操作系统、数据库容量等。
curl调用示例：
```
curl -i -k -H 'Accept:application/json' -H "X-Auth-Token:xxxx" -H 'Content-Type:application/json;charset=utf8' -X PUT -d'{"shoppingcarts": [{"order_type": "presave","operate_type": "apply","product_id": "90a9d438f0264cca8a38ba1277208c20","project_id": "95d03eba84bd4faa8f58442a3b03066a","cloud_infra_id": null,"service_type": "evs","comments": "","tenancy": "2020-07-14 15:59:59","time_zone": "Asia/Shanghai","secret_params": null,"params": "{\"action\":\"create_volume\",\"count\":1,\"volumes\":[{\"backup_id\":null,\"source_volid\":null,\"snapshot_id\":null,\"count\":1,\"availability_zone\":\"fsp106.type1\",\"description\":\"\",\"size\":10,\"name\":\"volume-634b\",\"imageRef\":null,\"volume_type\":\"IPSAN\",\"metadata\":{\"hw:passthrough\":false},\"multiattach\":0,\"OS-SCH-HNT:scheduler_hints\":{}}],\"region_id\":\"cn-global-1\",\"display\":{\"zh_CN\":[{\"label\":\"区域\",\"type\":\"string\",\"value\":\"华北\"},{\"label\":\"可用分区\",\"type\":\"string\",\"value\":\"华为技术有限公司\"},{\"label\":\"数据来源\",\"type\":\"string\",\"value\":\"无\"},{\"label\":\"磁盘\",\"type\":\"string\",\"value\":\"数据盘\"},{\"label\":\"镜像\",\"type\":\"string\",\"value\":\"--\"},{\"label\":\"容量(GB)\",\"type\":\"string\",\"value\":10},{\"label\":\"该磁盘的IOPS上限\",\"type\":\"string\",\"value\":\"--\"},{\"label\":\"该磁盘的带宽上限(MB/s)\",\"type\":\"string\",\"value\":\"--\"},{\"label\":\"磁盘类型\",\"type\":\"string\",\"value\":\"IPSAN\"},{\"label\":\"磁盘模式\",\"type\":\"string\",\"value\":\"VBD\"},{\"label\":\"共享盘\",\"type\":\"string\",\"value\":\"否\"},{\"label\":\"磁盘名称\",\"type\":\"string\",\"value\":\"volume-634b\"}],\"en_US\":[{\"label\":\"Region\",\"type\":\"string\",\"value\":\"华北\"},{\"label\":\"AZ\",\"type\":\"string\",\"value\":\"华为技术有限公司\"},{\"label\":\"Data Source\",\"type\":\"string\",\"value\":\"None\"},{\"label\":\"Disk\",\"type\":\"string\",\"value\":\"Data disk\"},{\"label\":\"Image\",\"type\":\"string\",\"value\":\"--\"},{\"label\":\"Capacity(GB)\",\"type\":\"string\",\"value\":10},{\"label\":\"IOPS Upper Limit of the Disk\",\"type\":\"string\",\"value\":\"--\"},{\"label\":\"Bandwidth Upper Limit of the Disk (MB/s)\",\"type\":\"string\",\"value\":\"--\"},{\"label\":\"Disk Type\",\"type\":\"string\",\"value\":\"IPSAN\"},{\"label\":\"Device Type\",\"type\":\"string\",\"value\":\"VBD\"},{\"label\":\"Disk Sharing\",\"type\":\"string\",\"value\":\"No\"},{\"label\":\"Disk Name\",\"type\":\"string\",\"value\":\"volume-634b\"}]}}","region_id": "cn-global-1","id": "20200613033853324368645","rate_params": "[{\"params\":[{\"region_id\":\"cn-global-1\",\"az_id\":\"fsp106.type1\",\"cloud_service_type_code\":\"hws.service.type.ebs\",\"resource_type_code\":\"hws.resource.type.volume\",\"resource_spec_code\":\"IPSAN\",\"begin_time\":\"20200613030000\",\"end_time\":\"20200613040000\",\"accumulate_factor_name\":\"Duration\",\"accumulate_factor_value\":\"3600\",\"extend_params\":10}],\"unit\":{\"zh_CN\":\"小时\",\"en_US\":\"h\"}}]","add_time":"2020-07-14 12:59:59","is_update_tenancy": true}]}' https://accessip:port/rest/shoppingcart/v3.0/subscriptions
```


- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`PUT /rest/shoppingcart/v3.0/subscriptions`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --x-language
    optional    string    header    操作发生时的语言环境，中文是zh-cn，英文是en-us。
  --shoppingcarts.[N].add_time
    optional    string    body    产品加入购物车的时刻
  --shoppingcarts.[N].cloud_infra_id
    optional    string    body    资源池ID，最大长度64。
  --shoppingcarts.[N].comments
    optional    string    body    备注,最大长度1024。
  --shoppingcarts.[N].id
    optional    string    body    订单号,最大长度36。
  --shoppingcarts.[N].is_update_tenancy
    optional    boolean    body    是否允许修改到期时间。是：true，不是：false
  --shoppingcarts.[N].operate_type
    optional    string    body    订单类型，取值范围为：apply:申请。
  --shoppingcarts.[N].order_type
    optional    string    body    是否加入购物车，取值范围：presave：加入购物车。
  --shoppingcarts.[N].params
    optional    string    body    参数,json格式。最大长度3M。
  --shoppingcarts.[N].product_definition_params
    optional    string    body    产品参数 最大长度1024，格式："{\"en_US\":\"XXXX\",\"zh_CN\":\"XXXX\"}"。
  --shoppingcarts.[N].product_id
    optional    string    body    产品id,"apply"订单有效，最大长度36。
  --shoppingcarts.[N].project_id
    optional    string    body    资源空间ID,最大长度36。
  --shoppingcarts.[N].rate_params
    optional    string    body    计费参数，最大长度500000
  --shoppingcarts.[N].region_id
    optional    string    body    Region ID,最大长度36。
  --shoppingcarts.[N].secret_params
    optional    string    body    敏感参数,最大长度3MB。
  --shoppingcarts.[N].service_type
    optional    string    body    服务类型,最大长度32。
  --shoppingcarts.[N].tenancy
    optional    string    body    到期时间,0表示无限期,申请类的订单也可以传一个天数，用于后台计算当前系统时间,type为“apply”或者“delay”时有效。
  --shoppingcarts.[N].time_zone
    optional    string    body    时区。
```

## 请求示例

1. 执行 `hcloud ManageOneSCHCS ModifySubscriptionsDetail --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS ModifySubscriptionsDetail --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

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

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务暂无内置错误码数据。
