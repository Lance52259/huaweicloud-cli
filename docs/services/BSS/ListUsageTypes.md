# ListUsageTypes

伙伴在伙伴销售平台查询资源的使用量类型列表。

- 云服务：BSS（BSS）
- 接口版本：v2
- 请求方式：`GET /v2/products/usage-types`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Language
    optional    string    header    语言。中文：zh_CN英文：en_US缺省为zh_CN。
  --limit
    optional    integer    query    每次查询的数量，默认值为10。
  --offset
    optional    integer    query    偏移量，从0开始。默认值为0。 说明： offset用于分页处理，如不涉及分页，请使用默认值0。offset表示相对于满足条件的第一个数据的偏移量。如offset = 1，则返回满足条件的第二个数据至最后一个数据。例如，满足查询条件的结果共10条数据，limit取值为10，offset取值为1，则返回的数据为2~10，第一条数据不返回。
  --resource_type_code
    optional    string    query    资源类型编码，例如ECS的VM为“hws.resource.type.vm”。您可以调用[查询资源类型列表](https://support.huaweicloud.com/api-oce/zh-cn_topic_0000001256519451.html)接口获取。此参数不携带或携带值为空时，不作为筛选条件；携带值为空串时，作为筛选条件。
```

## 请求示例

1. 执行 `hcloud BSS ListUsageTypes --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud BSS ListUsageTypes --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "limit": 1,
    "offset": 1,
    "resource_type_code": "value"
  }
}
```

```bash
hcloud BSS ListUsageTypes --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_count
    integer    总数。
  usage_types.[N].code
    string    使用量类型编码。如：reqNumber。
  usage_types.[N].name
    string    使用量类型名称。如：调用次数。
  usage_types.[N].resource_type_code
    string    资源类型编码。例如ECS的VM为“hws.resource.type.vm”。
  usage_types.[N].service_type_code
    string    云服务类型编码。例如OBS的云服务类型编码为“hws.service.type.obs”。
  usage_types.[N].resource_type_name
    string    资源类型名称。例如ECS的资源类型名称为“云主机”。
  usage_types.[N].service_type_name
    string    云服务类型名称。例如ECS的云服务类型名称为“弹性云服务器”。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "total_count": 1133,
  "usage_types": [
    {
      "code": "flow",
      "name": "视频联接流量",
      "resource_type_code": "hws.resource.type.live.videoconnect",
      "service_type_code": "hws.service.type.live"
    },
    {
      "code": "reqNumber",
      "name": "调用次数",
      "resource_type_code": "hws.resource.type.pca.quantity",
      "service_type_code": "hws.service.type.ccm"
    },
    {
      "code": "dailyalarmnum",
      "name": "告警数",
      "resource_type_code": "hws.resource.type.aicms.cdfl",
      "resource_type_name": "云主机",
      "service_type_code": "hws.service.type.aimgs",
      "service_type_name": "弹性云服务器"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
