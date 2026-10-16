# ShowPoolMonitor

资源池监控接口用于获取指定资源池的实时或历史监控信息。该接口适用于以下场景：当需要实时查看资源池的资源使用情况、性能状态或历史数据时，用户可通过此接口获取资源池的监控数据。使用该接口的前提条件是资源池已存在且用户具有管理员权限。调用接口成功后，系统将返回资源池的监控信息，包括资源使用率、性能指标及历史趋势等数据。若资源池不存在、用户无权限操作或资源池当前不可用，接口将返回相应的错误信息。

- 云服务：ModelArts（ModelArts）
- 接口版本：v1
- 请求方式：`GET /v2/{{project_id}}/pools/{{pool_name}}/monitor`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --pool_name
    required    string    path    **参数解释**：资源池的ID，取值自资源池详情的metadata.name字段。
    **约束限制**：不涉及。
    **取值范围**：只能以小写字母开头，数字、中划线组成，不能以中划线结尾，且长度为[36-63]个字符。
    **默认取值**：不涉及。
  --period
    optional    string    query    **参数解释**：查询资源池监控信息的时间粒度，以秒为单位。
    **约束限制**：不涉及。
    **取值范围**：可选值如下：
    - 60：粒度为1分钟，默认值。
    - 300：粒度为5分钟。
    - 900：粒度为15分钟。
    - 3600：粒度为1小时。
    **默认取值**：60。
  --statistics
    optional    string    query    **参数解释**：资源池监控信息在指定时间粒度下的统计方式。
    **约束限制**：不涉及。
    **取值范围**：可选值如下：
    - maximum：最大值统计，默认值。
    - minimum：最小值统计。
    - sum：求和统计。
    - average：平均值统计。
    - sampleCount：采样统计。
    **默认取值**：maximum。
  --time_range
    optional    string    query    **参数解释**：查询资源池监控信息的时间范围，格式为startTimeInMillis.endTimeInMillis.durationInMinutes。其中，startTimeInMillis表示查询的开始时间，格式为UTC毫秒，如果指定为-1，服务端将按(endTimeInMillis - durationInMinutes * 60 * 1000)计算开始时间。endTimeInMillis表示查询的结束时间，格式为UTC毫秒，如果指定为-1，服务端将按(startTimeInMillis + durationInMinutes * 60 * 1000)计算结束时间，如果计算出的结束时间大于当前系统时间，则使用当前系统时间。durationInMinutes表示查询时间的跨度分钟数。 取值范围大于0并且小于等于(endTimeInMillis - startTimeInMillis) / (60 * 1000) - 1。当开始时间与结束时间都设置为-1时，系统会将结束时间设置为当前时间UTC毫秒值，并按(endTimeInMillis - durationInMinutes * 60 * 1000)计算开始时间。如：-1.-1.60(表示最近60分钟)。
    **约束限制**：单次请求中，查询时长与周期需要满足以下条件: durationInMinutes * 60 / period <= 1440。
    **取值范围**：不涉及。
    **默认取值**：-1.-1.60。
    
    查询时间范围，默认值“-1.-1.60”。格式为startTimeInMillis.endTimeInMillis.durationInMinutes，参数解释：
    - startTimeInMillis: 查询的开始时间，格式为UTC毫秒，如果指定为-1，服务端将按(endTimeInMillis - durationInMinutes * 60 * 1000)计算开始时间
    - endTimeInMillis: 查询的结束时间，格式为UTC毫秒，如果指定为-1，服务端将按(startTimeInMillis + durationInMinutes * 60 * 1000)计算结束时间，如果计算出的结束时间大于当前系统时间，则使用当前系统时间
    - durationInMinutes：查询时间的跨度分钟数。 取值范围大于0并且小于等于(endTimeInMillis - startTimeInMillis) / (60 * 1000) - 1
    当开始时间与结束时间都设置为-1时，系统会将结束时间设置为当前时间UTC毫秒值，并按(endTimeInMillis - durationInMinutes * 60 * 1000)计算开始时间。如：-1.-1.60(表示最近60分钟)约束：单次请求中，查询时长与周期需要满足以下条件: durationInMinutes * 60 / period <= 1440。
```

## 请求示例

1. 执行 `hcloud ModelArts ShowPoolMonitor --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ModelArts ShowPoolMonitor --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "pool_name": "value",
    "project_id": "value"
  },
  "query": {
    "period": "value",
    "statistics": "value",
    "time_range": "value"
  }
}
```

```bash
hcloud ModelArts ShowPoolMonitor --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  metrics.[N].metric.dimensions.[N].name
    string    **参数解释**：指标维度名称。
    **取值范围**：指标名称。可选值如下：
    - clusterId：集群ID。
  metrics.[N].metric.dimensions.[N].value
    string    **参数解释**：指标维度取值。
    **取值范围**：不涉及。
  metrics.[N].metric.metricName
    string    **参数解释**：指标名称。
    **取值范围**：可选值如下：
    - cpuUsage：CPU使用量。
    - memUsedRate：内存利用率。
    - gpuUtil：GPU显卡使用量。
    - gpuMemUsage：GPU显存使用量。
    - npuUtil：NPU显卡使用量。
    - npuMemUsage：NPU显存使用量。
    - diskCapacity：磁盘容量。
    - diskAvailableCapacity：磁盘可用容量。
    - diskUsedRate：磁盘利用率。
  metrics.[N].metric.namespace
    string    **参数解释**：指标命名空间。
    **取值范围**：可选值如下：
    -  PAAS.CONTAINER：组件指标、实例指标、进程指标和容器指标的命名空间
    - PAAS.NODE： 主机指标、网络指标、磁盘指标和文件系统指标的命名空间
    -  PAAS.SLA：SLA指标的命名空间
    - PAAS.AGGR：集群指标的命名空间
    - CUSTOMMETRICS：默认的自定义指标的命名空间
  metrics.[N].dataPoints.[N].timestamp
    integer    **参数解释**：指标数据时间戳，以毫秒为单位。
    **取值范围**：不涉及。
  metrics.[N].dataPoints.[N].unit
    string    **参数解释**：指标数据单位。
    **取值范围**：可选值如下：
    - Percent：百分比。
    - Megabytes：兆字节。
  metrics.[N].dataPoints.[N].statistics.[N].statistic
    string    **参数解释**：资源池监控信息在指定时间粒度下的统计方式。
    **取值范围**：可选值如下：
    - maximum：最大值统计，默认值。
    - minimum：最小值统计。
    - sum：求和统计。
    - average：平均值统计。
    - sampleCount：采样统计。
  metrics.[N].dataPoints.[N].statistics.[N].value
    number    **参数解释**：指标数据的值，值为-1时表示无该指标数据。
    **取值范围**：不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "metrics": [
    {
      "dataPoints": [
        {
          "statistics": [
            {
              "statistic": "average",
              "value": 7.944
            }
          ],
          "timestamp": 1655193600000,
          "unit": "Percent"
        },
        {
          "statistics": [
            {
              "statistic": "average",
              "value": 7.88
            }
          ],
          "timestamp": 1655197200000,
          "unit": "Percent"
        }
      ],
      "metric": {
        "dimensions": [
          {
            "name": "clusterId",
            "value": "83df17f1-d74c-11ec-a070-0255ac1000c3"
          }
        ],
        "metricName": "cpuUsage",
        "namespace": "PAAS.AGGR"
      }
    },
    {
      "dataPoints": [
        {
          "statistics": [
            {
              "statistic": "average",
              "value": 13.83
            }
          ],
          "timestamp": 1655193600000,
          "unit": "Percent"
        },
        {
          "statistics": [
            {
              "statistic": "average",
              "value": 13.836
            }
          ],
          "timestamp": 1655197200000,
          "unit": "Percent"
        }
      ],
      "metric": {
        "dimensions": [
          {
            "name": "clusterId",
            "value": "83df17f1-d74c-11ec-a070-0255ac1000c3"
          }
        ],
        "metricName": "memUsedRate",
        "namespace": "PAAS.AGGR"
      }
    },
    {
      "dataPoints": [
        {
          "statistics": [
            {
              "statistic": "average",
              "value": -1
            }
          ],
          "timestamp": 1655193600000,
          "unit": "Percent"
        },
        {
          "statistics": [
            {
              "statistic": "average",
              "value": -1
            }
          ],
          "timestamp": 1655197200000,
          "unit": "Percent"
        }
      ],
      "metric": {
        "dimensions": [
          {
            "name": "clusterId",
            "value": "83df17f1-d74c-11ec-a070-0255ac1000c3"
          }
        ],
        "metricName": "gpuUtil",
        "namespace": "PAAS.AGGR"
      }
    },
    {
      "dataPoints": [
        {
          "statistics": [
            {
              "statistic": "average",
              "value": -1
            }
          ],
          "timestamp": 1655193600000,
          "unit": "Percent"
        },
        {
          "statistics": [
            {
              "statistic": "average",
              "value": -1
            }
          ],
          "timestamp": 1655197200000,
          "unit": "Percent"
        }
      ],
      "metric": {
        "dimensions": [
          {
            "name": "clusterId",
            "value": "83df17f1-d74c-11ec-a070-0255ac1000c3"
          }
        ],
        "metricName": "gpuMemUsage",
        "namespace": "PAAS.AGGR"
      }
    },
    {
      "dataPoints": [
        {
          "statistics": [
            {
              "statistic": "average",
              "value": -1
            }
          ],
          "timestamp": 1655193600000,
          "unit": ""
        },
        {
          "statistics": [
            {
              "statistic": "average",
              "value": -1
            }
          ],
          "timestamp": 1655197200000,
          "unit": ""
        }
      ],
      "metric": {
        "dimensions": [
          {
            "name": "clusterId",
            "value": "83df17f1-d74c-11ec-a070-0255ac1000c3"
          }
        ],
        "metricName": "npuUtil",
        "namespace": "PAAS.AGGR"
      }
    },
    {
      "dataPoints": [
        {
          "statistics": [
            {
              "statistic": "average",
              "value": -1
            }
          ],
          "timestamp": 1655193600000,
          "unit": ""
        },
        {
          "statistics": [
            {
              "statistic": "average",
              "value": -1
            }
          ],
          "timestamp": 1655197200000,
          "unit": ""
        }
      ],
      "metric": {
        "dimensions": [
          {
            "name": "clusterId",
            "value": "83df17f1-d74c-11ec-a070-0255ac1000c3"
          }
        ],
        "metricName": "npuMemUsage",
        "namespace": "PAAS.AGGR"
      }
    },
    {
      "dataPoints": [
        {
          "statistics": [
            {
              "statistic": "average",
              "value": 834383.4
            }
          ],
          "timestamp": 1655193600000,
          "unit": "Megabytes"
        },
        {
          "statistics": [
            {
              "statistic": "average",
              "value": 834379.2
            }
          ],
          "timestamp": 1655197200000,
          "unit": "Megabytes"
        }
      ],
      "metric": {
        "dimensions": [
          {
            "name": "clusterId",
            "value": "83df17f1-d74c-11ec-a070-0255ac1000c3"
          }
        ],
        "metricName": "diskAvailableCapacity",
        "namespace": "PAAS.AGGR"
      }
    },
    {
      "dataPoints": [
        {
          "statistics": [
            {
              "statistic": "average",
              "value": 1105920
            }
          ],
          "timestamp": 1655193600000,
          "unit": "Megabytes"
        },
        {
          "statistics": [
            {
              "statistic": "average",
              "value": 1105920
            }
          ],
          "timestamp": 1655197200000,
          "unit": "Megabytes"
        }
      ],
      "metric": {
        "dimensions": [
          {
            "name": "clusterId",
            "value": "83df17f1-d74c-11ec-a070-0255ac1000c3"
          }
        ],
        "metricName": "diskCapacity",
        "namespace": "PAAS.AGGR"
      }
    },
    {
      "dataPoints": [
        {
          "statistics": [
            {
              "statistic": "average",
              "value": 24.553
            }
          ],
          "timestamp": 1655193600000,
          "unit": "Percent"
        },
        {
          "statistics": [
            {
              "statistic": "average",
              "value": 24.553
            }
          ],
          "timestamp": 1655197200000,
          "unit": "Percent"
        }
      ],
      "metric": {
        "dimensions": [
          {
            "name": "clusterId",
            "value": "83df17f1-d74c-11ec-a070-0255ac1000c3"
          }
        ],
        "metricName": "diskUsedRate",
        "namespace": "PAAS.AGGR"
      }
    }
  ]
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "ModelArts.50015001",
  "error_msg": "pool not found"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
