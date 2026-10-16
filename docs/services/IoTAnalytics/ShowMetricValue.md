# ShowMetricValue

获取资产属性聚合值

- 云服务：IoTAnalytics（IoTAnalytics）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/assets/{{asset_id}}/metrics/query`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --asset_id
    required    string    path    资产ID
  --type
    required    string    body    查询类型，经过转换计算的序列值（transform）、经过聚合计算的序列值（aggregate）
  --aggregate.interval
    optional    string    body    聚合时间间隔，正则："^[1-9][0-9]*[dhms]$"，示例："1d|1h|10m|10s"
  --aggregate.limit
    optional    integer    body    返回值个数限制，最多2000个
  --aggregate.metrics.[N].expression
    optional    string    body    指标表达式,最多64个字符
  --aggregate.metrics.[N].inputs.[N].name
    optional    string    body    指标计算表达式的入参名称
  --aggregate.metrics.[N].inputs.[N].property_name
    optional    string    body    入参所对应的资产属性名称
  --aggregate.metrics.[N].metric_name
    optional    string    body    指标名，指标计算查询的输出指标名称
  --aggregate.offset
    optional    string    body    聚合时间偏移量，需要小于interval，正则： "^[1-9][0-9]*[hms]$"，示例： "1h|10m|10s"
  --aggregate.property_filter.[N].operator
    optional    string    body    过滤操作方式,当前仅支持“=”
  --aggregate.property_filter.[N].property_name
    optional    string    body    过滤属性名称，正则："^[a-zA-Z0-9_]{1,64}$"
  --aggregate.property_filter.[N].value
    optional    object    body    过滤属性值
  --aggregate.tags.{*}
    optional    object    body    对property按指定tags标签进行过滤查询，填入资产标签属性的属性名与属性值，不可为空，例如 {"tagPropertyA": "id0001"}；注意，标签过滤只对打上标签时刻之后的数据生效，打标签之前的数据不能通过标签过滤
  --aggregate.time_span.from
    optional    string    body    起始时间, 使用UTC时间，格式：yyyy-MM-dd'T'HH:mm:ss.SSS'Z',示例：2021-02-01T00:00:00.123Z
  --aggregate.time_span.to
    optional    string    body    结束时间，使用UTC时间，格式：yyyy-MM-dd'T'HH:mm:ss.SSS'Z',示例：2021-02-01T00:00:00.123Z
  --transform.limit
    optional    integer    body    返回值个数限制，最多2000个
  --transform.metrics.[N].expression
    optional    string    body    指标表达式,最多64个字符
  --transform.metrics.[N].inputs.[N].name
    optional    string    body    指标计算表达式的入参名称
  --transform.metrics.[N].inputs.[N].property_name
    optional    string    body    入参所对应的资产属性名称
  --transform.metrics.[N].metric_name
    optional    string    body    指标名，指标计算查询的输出指标名称
  --transform.property_filter.[N].operator
    optional    string    body    过滤操作方式,当前仅支持“=”
  --transform.property_filter.[N].property_name
    optional    string    body    过滤属性名称，正则："^[a-zA-Z0-9_]{1,64}$"
  --transform.property_filter.[N].value
    optional    object    body    过滤属性值
  --transform.tags.{*}
    optional    object    body    对property按指定tags标签进行过滤查询，填入资产标签属性的属性名与属性值，不可为空，例如 {"tagPropertyA": "id0001"}；注意，标签过滤只对打上标签时刻之后的数据生效，打标签之前的数据不能通过标签过滤
  --transform.time_span.from
    optional    string    body    起始时间, 使用UTC时间，格式：yyyy-MM-dd'T'HH:mm:ss.SSS'Z',示例：2021-02-01T00:00:00.123Z
  --transform.time_span.to
    optional    string    body    结束时间，使用UTC时间，格式：yyyy-MM-dd'T'HH:mm:ss.SSS'Z',示例：2021-02-01T00:00:00.123Z
```

## 请求示例

1. 执行 `hcloud IoTAnalytics ShowMetricValue --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IoTAnalytics ShowMetricValue --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "aggregate": {
      "interval": "value",
      "limit": 1,
      "metrics": [
        {
          "expression": "value",
          "inputs": [
            {
              "name": "value",
              "property_name": "value"
            }
          ],
          "metric_name": "value"
        }
      ],
      "offset": "value",
      "property_filter": [
        {
          "operator": "value",
          "property_name": "value",
          "value": "value"
        }
      ],
      "tags": {
        "{*}": "value"
      },
      "time_span": {
        "from": "value",
        "to": "value"
      }
    },
    "transform": {
      "limit": 1,
      "metrics": [
        {
          "expression": "value",
          "inputs": [
            {
              "name": "value",
              "property_name": "value"
            }
          ],
          "metric_name": "value"
        }
      ],
      "property_filter": [
        {
          "operator": "value",
          "property_name": "value",
          "value": "value"
        }
      ],
      "tags": {
        "{*}": "value"
      },
      "time_span": {
        "from": "value",
        "to": "value"
      }
    },
    "type": "value"
  },
  "path": {
    "asset_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud IoTAnalytics ShowMetricValue --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  timestamps.[N]
    array<string>    时间序列,使用UTC时间，格式：yyyy-MM-dd'T'HH:mm:ss.SSS'Z',示例：2021-02-01T00:00:00.123Z
  metrics.[N].metric_name
    string    指标名称
  metrics.[N].values.[N]
    array<object>    计算结果，示例：[1,2]
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "metrics": [
    {
      "metric_name": "string",
      "values": [
        1,
        2
      ]
    }
  ],
  "timestamps": [
    "string"
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
