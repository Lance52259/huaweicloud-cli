# ShowDataSetV2

查询数据集的统计信息（2.0版本）。


- 云服务：ManageOneOCHCS（ManageOneOCHCS）
- 接口版本：v1
- 请求方式：`POST /rest/analysis/v2/datasets/{{dataSet}}`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --dataSet
    required    string    path    数据集名称，取值参考数据集说明文档
  --pageNo
    optional    integer    query    页数，支持1到1000的整数，默认值为1
  --pageSize
    optional    integer    query    分页大小，支持1到1000的整数，默认值为100
  --dimensions.[N].field
    required    string    body    维度域名称，取值参考数据集说明文档具体数据集维度说明中的关键字
  --dimensions.[N].index
    required    integer    body    维度查询次序,取值从1开始依次递增整数，最大不超过1000
  --filters.dimensions.[N].field
    optional    string    body    -
  --filters.dimensions.[N].values.[N]
    optional    array<string>    body    -
  --filters.ranges.[N].fieldName
    optional    string    body    -
  --filters.ranges.[N].fieldValue
    optional    string    body    -
  --filters.ranges.[N].gt
    optional    string    body    -
  --filters.ranges.[N].gte
    optional    string    body    -
  --filters.ranges.[N].lt
    optional    string    body    -
  --filters.ranges.[N].lte
    optional    string    body    -
  --metrics.[N].aggType
    optional    string    body    汇聚类型，取值范围sum，avg，min，max，count，参考数据集说明文档中的指标说明
  --metrics.[N].field
    optional    string    body    指标域名称，取值参考数据集说明文档中的指标说明
  --metrics.[N].fieldAlias
    optional    string    body    指标域名称别名，非必选，如果指标域名称别名非空，返回的查询结果中将按照指标域名称别名作为键值，如果指标域名称别名为空，将按照指标域名称作为键值。当在查询请求中对同一个指标域进行多种聚合计算时（例如，在一个查询请求中同时对CPU使用率指标计算最大值、最小值、平均值），必须指定指标域名称别名。此字段仅限2.0版本接口中使用。
  --timeRange.beginTime
    optional    integer    body    开始时间，和结束时间组成一个查询时间范围，时间戳格式的日期时间
  --timeRange.endTime
    optional    integer    body    结束时间，时间戳格式的日期时间
  --timeRange.granularity
    optional    string    body    粒度选项，取值为1m（1分钟）、5m（5分钟）、30m（30分钟）、1h（1小时）、1d（1天）、1M（1个月）、auto，用于指定查询的数据集粒度，不同的粒度选项，允许查询的时间范围不同。此字段仅限2.0版本接口中使用。
  --timeRange.interval
    optional    string    body    时间跨度，取值为数字+[m|h|M|y（分别代表分钟，天，小时，月，年选一）|auto]。此字段仅限2.0版本接口中使用。
```

## 请求示例

1. 执行 `hcloud ManageOneOCHCS ShowDataSetV2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneOCHCS ShowDataSetV2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "dimensions": [
      {
        "field": "value",
        "index": 1
      }
    ],
    "filters": {
      "dimensions": [
        {
          "field": "value",
          "values": [
            {}
          ]
        }
      ],
      "ranges": [
        {
          "fieldName": "value",
          "fieldValue": "value",
          "gt": "value",
          "gte": "value",
          "lt": "value",
          "lte": "value"
        }
      ]
    },
    "metrics": [
      {
        "aggType": "value",
        "field": "value",
        "fieldAlias": "value"
      }
    ],
    "timeRange": {
      "beginTime": 1,
      "endTime": 1,
      "granularity": "value",
      "interval": "value"
    }
  },
  "path": {
    "dataSet": "value"
  },
  "query": {
    "pageNo": 1,
    "pageSize": 1
  }
}
```

```bash
hcloud ManageOneOCHCS ShowDataSetV2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "datas": [
    {
      "azone": "D6671B03944330E3B2142F00800A7143",
      "cpuUsage": 3.4898023219081944,
      "diskIoOut": 2.265506626763383,
      "region": "5827121EF72E342BAFC63532DB7034C0",
      "time.month": 2,
      "time.weekday": 1
    },
    {
      "azone": "EF30ACBB90533B7BA239F34B8454763D",
      "cpuUsage": 0.005333333280351427,
      "diskIoOut": 0,
      "region": "5827121EF72E342BAFC63532DB7034C0",
      "time.month": 2,
      "time.weekday": 1
    }
  ],
  "pageNo": 1,
  "pageSize": 100,
  "totalSize": 2
}
```

## 常见错误码

该云服务暂无内置错误码数据。
