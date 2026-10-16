# ShowMetricsData

该接口用于查询指定时间范围内指标的监控数据，可以通过参数指定需要查询的数据维度，数据周期等。

- 云服务：AOM（AOM）
- 接口版本：v2
- 请求方式：`POST /v1/{{project_id}}/ams/metricdata`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --fillValue
    optional    string    query    用于对查询到的监控数据进行断点插值，默认值为-1。
    -1：断点处使用-1进行表示。
    0 ：断点处使用0进行表示。
    null：断点处使用null进行表示。
    average：断点处使用前后邻近的有效数据的平均值进行表示，如果不存在有效数据则使用null进行表示。
  --metrics.[N].dimensions.[N].name
    required    string    body    维度名称。
  --metrics.[N].dimensions.[N].value
    required    string    body    维度取值。
  --metrics.[N].metricName
    required    string    body    指标名称。名称长度取值范围为1~255个字符。取值范围：AOM提供的基础指标，cpuUsage、cpuCoreUsed等cpuUsage：cpu使用率；cpuCoreUsed：cpu内核占用；用户上报的自定义指标名称。
  --metrics.[N].namespace
    required    string    body    指标命名空间。取值范围：PAAS.CONTAINER：组件指标、实例指标、进程指标和容器指标的命名空间，PAAS.NODE： 主机指标、网络指标、磁盘指标和文件系统指标的命名空间，PAAS.SLA：SLA指标的命名空间，PAAS.AGGR：集群指标的命名空间，CUSTOMMETRICS：默认的自定义指标的命名空间。
  --period
    required    integer    body    监控数据粒度。取值范围（枚举）：60（表示粒度为1分钟），300（表示粒度为5分钟），900（表示粒度为15分钟），3600（表示粒度为1小时）。
  --statistics.[N]
    required    array<string>    body    统计方式。
    取值范围
    maximum，minimum，sum，average，sampleCount
  --timerange
    required    string    body    timeRange用于指标查询时间范围，主要用于解决客户端时间和服务端时间不一致情况下，查询最近N分钟的数据。另可用于精确查询某一段时间的数据。
    
    
    如：
    
    
    - -1.-1.60(表示最近60分钟)，不管当前客户端是什么时间，都以服务端时间为准查询最近60分钟。
    
    
    - 1650852000000.1650852300000.5(表示GMT+8 2022-04-25 10:00:00至2022-04-25
    10:05:00指定的5分钟)
    
    
    格式：
    
    
    startTimeInMillis.endTimeInMillis.durationInMinutes
    
    
    参数解释：
    
    
    - startTimeInMillis: 查询的开始时间，格式为UTC毫秒，如果指定为-1，服务端将按(endTimeInMillis -
    durationInMinutes * 60 *
    1000)计算开始时间。如-1.1650852300000.5，则相当于1650852000000.1650852300000.5
    
    
    - endTimeInMillis: 查询的结束时间，格式为UTC毫秒，如果指定为-1，服务端将按(startTimeInMillis +
    durationInMinutes * 60 *
    1000)计算结束时间，如果计算出的结束时间大于当前系统时间，则使用当前系统时间。如1650852000000.-1.5，则相当于1650852000000.1650852300000.5
    
    
    - durationInMinutes：查询时间的跨度分钟数。 取值范围大于0并且大于等于(endTimeInMillis -
    startTimeInMillis) / (60 * 1000) -
    1。当开始时间与结束时间都设置为-1时，系统会将结束时间设置为当前时间UTC毫秒值，并按(endTimeInMillis -
    durationInMinutes * 60 * 1000)计算开始时间。如：-1.-1.60(表示最近60分钟)
    
    
    约束：
    
    
    单次请求中，查询时长与周期需要满足以下条件: durationInMinutes * 60 / period <= 1440
```

## 请求示例

1. 执行 `hcloud AOM ShowMetricsData/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AOM ShowMetricsData/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "metrics": [
      {
        "dimensions": [
          {
            "name": "value",
            "value": "value"
          }
        ],
        "metricName": "value",
        "namespace": "value"
      }
    ],
    "period": 1,
    "statistics": [
      {}
    ],
    "timerange": "value"
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "fillValue": "value"
  }
}
```

```bash
hcloud AOM ShowMetricsData/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  errorCode
    string    响应码。
  errorMessage
    string    响应信息描述。
  metrics.[N].dataPoints.[N].statistics.[N].statistic
    string    统计方式。
  metrics.[N].dataPoints.[N].statistics.[N].value
    number    统计结果。
  metrics.[N].dataPoints.[N].timestamp
    integer    时间戳。
  metrics.[N].dataPoints.[N].unit
    string    时间序列单位。
  metrics.[N].metric.dimensions.[N].name
    string    维度名称。
  metrics.[N].metric.dimensions.[N].value
    string    维度取值。
  metrics.[N].metric.metricName
    string    指标名称。名称长度取值范围为1~255个字符。取值范围：AOM提供的基础指标，cpuUsage、cpuCoreUsed等cpuUsage：cpu使用率；cpuCoreUsed：cpu内核占用；用户上报的自定义指标名称。
  metrics.[N].metric.namespace
    string    指标命名空间。取值范围：PAAS.CONTAINER：组件指标、实例指标、进程指标和容器指标的命名空间，PAAS.NODE： 主机指标、网络指标、磁盘指标和文件系统指标的命名空间，PAAS.SLA：SLA指标的命名空间，PAAS.AGGR：集群指标的命名空间，CUSTOMMETRICS：默认的自定义指标的命名空间。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "errorCode": "SVCSTG_AMS_2000000",
  "errorMessage": "success",
  "metrics": [
    {
      "dataPoints": [
        {
          "statistics": [
            {
              "statistic": "maximum",
              "value": "23"
            }
          ],
          "timestamp": "1467892800000",
          "unit": "Percent"
        }
      ],
      "metric": {
        "dimensions": [
          {
            "name": "appName",
            "value": "aomApp"
          }
        ],
        "metricName": "cpuUsage",
        "namespace": "PAAS.CONTAINER"
      }
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
