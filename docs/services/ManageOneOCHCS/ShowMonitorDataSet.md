# ShowMonitorDataSet

查询监控相关数据集的明细信息。


- 云服务：ManageOneOCHCS（ManageOneOCHCS）
- 接口版本：v1
- 请求方式：`POST /rest/analysis/v3/monitor-datasets/{{dataSet}}`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --dataSet
    required    string    path    数据集名称，取值参考数据集说明文档中性能相关数据集
  --pageNo
    optional    integer    query    页数，支持1到1000的整数，默认值为1
  --pageSize
    optional    integer    query    分页大小，支持1到1000的整数，默认值为100
  --attributes.[N]
    required    array<string>    body    属性条件，用于指定需要返回的字段，最大长度为127个字符。
  --filters.attributes.[N].excludes.[N]
    optional    array<string>    body    排除维度的值，取值长度不超过20000
  --filters.attributes.[N].field
    optional    string    body    域，取值参考数据集说明文档中的维度名称
  --filters.attributes.[N].values.[N]
    optional    array<string>    body    维度的值，取值长度不超过20000
  --metrics.[N].aggType
    optional    string    body    汇聚类型，取值范围sum，avg，min，max，count，参考数据集说明文档中的指标说明
  --metrics.[N].field
    optional    string    body    指标域名称，取值参考数据集说明文档中的指标说明
  --metrics.[N].fieldAlias
    optional    string    body    指标域名称别名，非必选，如果指标域名称别名非空，返回的查询结果中将按照指标域名称别名作为键值，如果指标域名称别名为空，将按照指标域名称作为键值。当在查询请求中对同一个指标域进行多种聚合计算时（例如，在一个查询请求中同时对CPU使用率指标计算最大值、最小值、平均值），必须指定指标域名称别名。此字段仅限2.0版本接口中使用。
  --options.topN.ascending
    optional    boolean    body    是否升序，取值true,false
  --options.topN.size
    optional    integer    body    topN的查询个数，取值1到1000的整数。当pageSize * pageNo大于等于topN时，pageNo不能超过topN对应的页数
  --options.topN.sortBy.aggType
    optional    string    body    汇聚类型，取值范围sum，avg，min，max，count，参考数据集说明文档中的指标说明
  --options.topN.sortBy.field
    optional    string    body    指标域名称，取值参考数据集说明文档中的指标说明
  --options.topN.sortBy.fieldAlias
    optional    string    body    指标域名称别名，非必选，如果指标域名称别名非空，返回的查询结果中将按照指标域名称别名作为键值，如果指标域名称别名为空，将按照指标域名称作为键值。当在查询请求中对同一个指标域进行多种聚合计算时（例如，在一个查询请求中同时对CPU使用率指标计算最大值、最小值、平均值），必须指定指标域名称别名。此字段仅限2.0版本接口中使用。
  --options.trend.granularity
    optional    string    body    粒度选项，取值为数字+[m|d|h|M|y（分别代表分钟，天，小时，月，年选一）|auto]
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

1. 执行 `hcloud ManageOneOCHCS ShowMonitorDataSet --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneOCHCS ShowMonitorDataSet --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "attributes": [
      {}
    ],
    "filters": {
      "attributes": [
        {
          "excludes": [
            {}
          ],
          "field": "value",
          "values": [
            {}
          ]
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
    "options": {
      "topN": {
        "ascending": true,
        "size": 1,
        "sortBy": {
          "aggType": "value",
          "field": "value",
          "fieldAlias": "value"
        }
      },
      "trend": {
        "granularity": "value"
      }
    },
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
hcloud ManageOneOCHCS ShowMonitorDataSet --cli-profile=profileName --cli-jsonInput=request.json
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
      "cpuUsage": 0.04124651373138089,
      "diskIoIn": 0,
      "memoryUsage": 100,
      "object.id": "17884C3276543519B992B0D2A10B5865",
      "object.name": "ecs-8547",
      "object.nativeId": "651407d4-2b15-4923-91e0-21a1873ad597"
    },
    {
      "cpuUsage": 0.041383155156616815,
      "diskIoIn": 0.00014361821647201266,
      "memoryUsage": 100,
      "object.id": "9E2A0B0F1E9131FE8CE9F273C783BEBB",
      "object.name": "vAPP-ecs-7663",
      "object.nativeId": "392b9faf-4e71-4483-9b4a-502bad5040f0"
    },
    {
      "cpuUsage": 0.04181414538134749,
      "diskIoIn": 0,
      "memoryUsage": 100,
      "object.id": "5FD33F09B00536F2B8B44F54979C8CD0",
      "object.name": "ecs-d2a4",
      "object.nativeId": "5e09d59d-9564-4a16-be86-171a510bf179"
    }
  ],
  "pageNo": 1,
  "pageSize": 5,
  "totalSize": 3
}
```

## 常见错误码

该云服务暂无内置错误码数据。
