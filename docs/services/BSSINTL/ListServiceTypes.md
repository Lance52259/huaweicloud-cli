# ListServiceTypes

伙伴在伙伴销售平台查询云服务类型的列表。

- 云服务：BSSINTL（BSSINTL）
- 接口版本：v2
- 请求方式：`GET /v2/products/service-types`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Language
    optional    string    header    语言。zh_CN：中文en_US：英文缺省为zh_CN。
  --limit
    optional    integer    query    每次查询的数量，默认值为10。
  --offset
    optional    integer    query    偏移量，从0开始。默认值为0。 说明： offset用于分页处理，如不涉及分页，请使用默认值0。offset表示相对于满足条件的第一个数据的偏移量。如offset = 1，则返回满足条件的第二个数据至最后一个数据。例如，满足查询条件的结果共10条数据，limit取值为10，offset取值为1，则返回的数据为2~10，第一条数据不返回。
  --service_type_name
    optional    string    query    |参数名称：云服务类型的名称| |参数的约束及描述：该参数非必填，范围限制：1-128，支持模糊查询。仅支持前缀匹配、后缀匹配、中间匹配。|
```

## 请求示例

1. 执行 `hcloud BSSINTL ListServiceTypes --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud BSSINTL ListServiceTypes --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "limit": 1,
    "offset": 1,
    "service_type_name": "value"
  }
}
```

```bash
hcloud BSSINTL ListServiceTypes --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_count
    integer    总数。
  service_types.[N].service_type_name
    string    云服务类型的名称。
  service_types.[N].service_type_code
    string    云服务类型的编码。
  service_types.[N].abbreviation
    string    云服务类型的缩写。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "service_types": [
    {
      "abbreviation": "WeLink",
      "service_type_code": "hws.service.type.workplace",
      "service_type_name": "华为云WeLink"
    }
  ],
  "total_count": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
