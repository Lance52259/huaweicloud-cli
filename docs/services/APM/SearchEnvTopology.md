# SearchEnvTopology

查询组件环境级别全局拓扑图信息。

- 云服务：APM（APM）
- 接口版本：v1
- 请求方式：`POST /v1/apm2/openapi/topology/env-search`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --x-business-id
    required    integer    header    应用id。
  --end_time
    required    string    body    结束时间。
  --start_time
    required    string    body    开始时间。
  --target_env_id
    required    integer    body    环境id。
  --direction
    optional    string    body    方向，可为空。
  --filter_user
    optional    boolean    body    过滤。
```

## 请求示例

1. 执行 `hcloud APM SearchEnvTopology --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud APM SearchEnvTopology --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "direction": "value",
    "end_time": "value",
    "filter_user": true,
    "start_time": "value",
    "target_env_id": 1
  }
}
```

```bash
hcloud APM SearchEnvTopology --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  node_list.[N].node_type
    string    节点类型。
  node_list.[N].node_name
    string    节点名称。
  node_list.[N].node_id
    string    节点id。
  node_list.[N].env_id
    integer    环境id。
  line_list.[N].from_node
    string    开始节点。
  line_list.[N].to_node
    string    结束节点。
  line_list.[N].direction
    string    指向。
  line_list.[N].collector
    string    采集器名称。
  line_list.[N].target_env_id
    integer    环境id。
  line_list.[N].hints.{*}
    string    线条上的提示信息。
  line_list.[N].filter_value
    string    过滤值。
  collector_config.{*}.line_view_config.metric_set
    string    视图对应的指标集的名称。
  collector_config.{*}.line_view_config.filter_prefix
    string    过滤参数。
  collector_config.{*}.line_view_config.line_view_item_list.[N].function
    string    表达式。
  collector_config.{*}.line_view_config.line_view_item_list.[N].as
    string    作为。
  collector_config.{*}.detail_view_config.metric_set
    string    视图对应的指标集的名称。
  collector_config.{*}.detail_view_config.filter_prefix
    string    过滤参数。
  collector_config.{*}.detail_view_config.detail_view_item_list.[N].function
    string    表达式。
  collector_config.{*}.detail_view_config.detail_view_item_list.[N].as
    string    作为。
  real_start_time
    integer    开始时间。
  real_end_time
    integer    结束时间。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "collector_config": {
    "HttpClient": {
      "detail_view_config": null,
      "line_view_config": {
        "filter_prefix": "envId=",
        "line_view_item_list": [
          {
            "as": "count",
            "function": "SUM(invokeCount)"
          },
          {
            "as": "rt",
            "function": "SUM(totalTime)/SUM(invokeCount)"
          },
          {
            "as": "errorCount",
            "function": "SUM(errorCount)"
          }
        ],
        "metric_set": "hostInvocation"
      }
    },
    "KafkaConsumer": {
      "detail_view_config": {
        "detail_view_item_list": [
          {
            "as": "count",
            "function": "SUM(recordConsumedTotal)"
          },
          {
            "as": "bytes",
            "function": "SUM(bytesConsumedTotal)"
          }
        ],
        "group_by": "topic",
        "metric_set": "topic"
      },
      "line_view_config": {
        "filter_prefix": null,
        "line_view_item_list": [
          {
            "as": "count",
            "function": "SUM(recordConsumedTotal)"
          },
          {
            "as": "bytes",
            "function": "SUM(bytesConsumedTotal)"
          }
        ],
        "metric_set": "total"
      }
    },
    "KafkaProducer": {
      "detail_view_config": {
        "detail_view_item_list": [
          {
            "as": "count",
            "function": "SUM(recordSendTotal)"
          },
          {
            "as": "bytes",
            "function": "SUM(byteTotal)"
          }
        ],
        "group_by": "topic",
        "metric_set": "topic"
      },
      "line_view_config": {
        "filter_prefix": null,
        "line_view_item_list": [
          {
            "as": "count",
            "function": "SUM(recordSendTotal)"
          },
          {
            "as": "bytes",
            "function": "SUM(byteTotal)"
          }
        ],
        "metric_set": "total"
      }
    },
    "Url": {
      "detail_view_config": null,
      "line_view_config": {
        "filter_prefix": "clusterId=",
        "line_view_item_list": [
          {
            "as": "count",
            "function": "SUM(invokeCount)"
          },
          {
            "as": "rt",
            "function": "SUM(totalTime)/SUM(invokeCount)"
          },
          {
            "as": "errorCount",
            "function": "SUM(errorCount)"
          }
        ],
        "metric_set": "user"
      }
    }
  },
  "line_list": [
    {
      "collector": "Url",
      "direction": "in",
      "filter_value": "user",
      "from_node": "user",
      "hints": {
        "count": "680",
        "error": "0",
        "rt": "0.09"
      },
      "target_env_id": 4394,
      "to_node": "4394"
    },
    {
      "collector": "HttpClient",
      "direction": "out",
      "filter_value": "51",
      "from_node": "4394",
      "hints": {
        "count": "668",
        "error": "0",
        "rt": "33.27"
      },
      "target_env_id": 4394,
      "to_node": "51"
    },
    {
      "collector": "KafkaConsumer",
      "direction": "in",
      "filter_value": "Kafka",
      "from_node": "Kafka",
      "hints": {
        "bytes": "-1448635860",
        "count": "4163226"
      },
      "target_env_id": 4394,
      "to_node": "4394"
    },
    {
      "collector": "KafkaProducer",
      "direction": "out",
      "filter_value": "Kafka",
      "from_node": "4394",
      "hints": {
        "bytes": "0",
        "count": "0"
      },
      "target_env_id": 4394,
      "to_node": "Kafka"
    },
    {
      "collector": "HttpClient",
      "direction": "out",
      "filter_value": "1927",
      "from_node": "4394",
      "hints": {
        "count": "170",
        "error": "0",
        "rt": "41.64"
      },
      "target_env_id": 4394,
      "to_node": "1927"
    }
  ],
  "node_list": [
    {
      "env_id": 4394,
      "node_id": "4394",
      "node_name": "apm-archive:cn-east-204",
      "node_type": "Env"
    },
    {
      "env_id": null,
      "node_id": "Kafka",
      "node_name": "Kafka",
      "node_type": "Kafka"
    },
    {
      "env_id": 1927,
      "node_id": "1927",
      "node_name": "config-web:cn-southwest-204",
      "node_type": "Env"
    },
    {
      "env_id": 51,
      "node_id": "51",
      "node_name": "config-web:cn-east-204",
      "node_type": "Env"
    },
    {
      "env_id": null,
      "node_id": "user",
      "node_name": "user",
      "node_type": "Env"
    }
  ],
  "real_end_time": 1667466458000,
  "real_start_time": 1667465258000
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
