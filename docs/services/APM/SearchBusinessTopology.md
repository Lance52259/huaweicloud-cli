# SearchBusinessTopology

查询应用级别全局拓扑图信息。

- 云服务：APM（APM）
- 接口版本：v1
- 请求方式：`POST /v1/apm2/openapi/topology/business-search`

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
  --target_business_id
    required    integer    body    目标应用id。
  --direction
    optional    string    body    方向，可为空。
  --env_tag_list.[N]
    optional    array<integer>    body    环境标签列表，可为空。
  --filter_user
    optional    boolean    body    过滤。
```

## 请求示例

1. 执行 `hcloud APM SearchBusinessTopology --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud APM SearchBusinessTopology --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "direction": "value",
    "end_time": "value",
    "env_tag_list": [
      {}
    ],
    "filter_user": true,
    "start_time": "value",
    "target_business_id": 1
  }
}
```

```bash
hcloud APM SearchBusinessTopology --cli-profile=profileName --cli-jsonInput=request.json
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
    "Mysql": {
      "detail_view_config": {
        "detail_view_item_list": [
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
        "group_by": "db",
        "metric_set": "connection"
      },
      "line_view_config": {
        "filter_prefix": null,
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
        "count": "272",
        "error": "0",
        "rt": "0.09"
      },
      "target_env_id": 51,
      "to_node": "51"
    },
    {
      "collector": "Url",
      "direction": "in",
      "filter_value": "47",
      "from_node": "47",
      "hints": {
        "count": "780",
        "error": "0",
        "rt": "10.28"
      },
      "target_env_id": 51,
      "to_node": "51"
    },
    {
      "collector": "Url",
      "direction": "in",
      "filter_value": "4394",
      "from_node": "4394",
      "hints": {
        "count": "694",
        "error": "0",
        "rt": "29.49"
      },
      "target_env_id": 51,
      "to_node": "51"
    },
    {
      "collector": "Url",
      "direction": "in",
      "filter_value": "46",
      "from_node": "46",
      "hints": {
        "count": "843",
        "error": "0",
        "rt": "10.41"
      },
      "target_env_id": 51,
      "to_node": "51"
    },
    {
      "collector": "Url",
      "direction": "in",
      "filter_value": "4397",
      "from_node": "4397",
      "hints": {
        "count": "175",
        "error": "0",
        "rt": "41.54"
      },
      "target_env_id": 51,
      "to_node": "51"
    },
    {
      "collector": "Url",
      "direction": "in",
      "filter_value": "48",
      "from_node": "48",
      "hints": {
        "count": "47",
        "error": "0",
        "rt": "39.47"
      },
      "target_env_id": 51,
      "to_node": "51"
    },
    {
      "collector": "Url",
      "direction": "in",
      "filter_value": "4396",
      "from_node": "4396",
      "hints": {
        "count": "167",
        "error": "0",
        "rt": "36.15"
      },
      "target_env_id": 51,
      "to_node": "51"
    },
    {
      "collector": "Mysql",
      "direction": "out",
      "filter_value": "Mysql",
      "from_node": "51",
      "hints": {
        "count": "97402",
        "error": "14",
        "rt": "1.12"
      },
      "target_env_id": 51,
      "to_node": "Mysql"
    },
    {
      "collector": "Url",
      "direction": "in",
      "filter_value": "1104",
      "from_node": "1104",
      "hints": {
        "count": "156",
        "error": "0",
        "rt": "0.98"
      },
      "target_env_id": 51,
      "to_node": "51"
    },
    {
      "collector": "Url",
      "direction": "in",
      "filter_value": "913",
      "from_node": "913",
      "hints": {
        "count": "686",
        "error": "0",
        "rt": "64.91"
      },
      "target_env_id": 51,
      "to_node": "51"
    },
    {
      "collector": "Url",
      "direction": "in",
      "filter_value": "3568",
      "from_node": "3568",
      "hints": {
        "count": "563",
        "error": "0",
        "rt": "30.67"
      },
      "target_env_id": 51,
      "to_node": "51"
    },
    {
      "collector": "Url",
      "direction": "in",
      "filter_value": "54",
      "from_node": "54",
      "hints": {
        "count": "682",
        "error": "0",
        "rt": "1.86"
      },
      "target_env_id": 51,
      "to_node": "51"
    },
    {
      "collector": "Url",
      "direction": "in",
      "filter_value": "43",
      "from_node": "43",
      "hints": {
        "count": "409",
        "error": "0",
        "rt": "1.03"
      },
      "target_env_id": 51,
      "to_node": "51"
    },
    {
      "collector": "Url",
      "direction": "in",
      "filter_value": "42",
      "from_node": "42",
      "hints": {
        "count": "401",
        "error": "0",
        "rt": "1.26"
      },
      "target_env_id": 51,
      "to_node": "51"
    },
    {
      "collector": "Url",
      "direction": "in",
      "filter_value": "53",
      "from_node": "53",
      "hints": {
        "count": "1035",
        "error": "0",
        "rt": "3.78"
      },
      "target_env_id": 51,
      "to_node": "51"
    },
    {
      "collector": "Url",
      "direction": "in",
      "filter_value": "45",
      "from_node": "45",
      "hints": {
        "count": "48",
        "error": "0",
        "rt": "31.25"
      },
      "target_env_id": 51,
      "to_node": "51"
    },
    {
      "collector": "Url",
      "direction": "in",
      "filter_value": "55",
      "from_node": "55",
      "hints": {
        "count": "94",
        "error": "0",
        "rt": "1.13"
      },
      "target_env_id": 51,
      "to_node": "51"
    }
  ],
  "node_list": [
    {
      "env_id": 55,
      "node_id": "55",
      "node_name": "apm-task:cn-east-204",
      "node_type": "Env"
    },
    {
      "env_id": 45,
      "node_id": "45",
      "node_name": "apm-api:cn-east-204-az2",
      "node_type": "Env"
    },
    {
      "env_id": 4394,
      "node_id": "4394",
      "node_name": "apm-archive:cn-east-204",
      "node_type": "Env"
    },
    {
      "env_id": 46,
      "node_id": "46",
      "node_name": "apm-store:cn-east-204-az1",
      "node_type": "Env"
    },
    {
      "env_id": 47,
      "node_id": "47",
      "node_name": "apm-store:cn-east-204-az2",
      "node_type": "Env"
    },
    {
      "env_id": 48,
      "node_id": "48",
      "node_name": "apm-api:cn-east-204-az1",
      "node_type": "Env"
    },
    {
      "env_id": 4396,
      "node_id": "4396",
      "node_name": "apm-pu-task:cn-east-204-az1",
      "node_type": "Env"
    },
    {
      "env_id": 4397,
      "node_id": "4397",
      "node_name": "apm-pu-task:cn-east-204-az2",
      "node_type": "Env"
    },
    {
      "env_id": 1104,
      "node_id": "1104",
      "node_name": "apm-deliver:cn-east-204",
      "node_type": "Env"
    },
    {
      "env_id": 3568,
      "node_id": "3568",
      "node_name": "apm-merge:cn-east-204",
      "node_type": "Env"
    },
    {
      "env_id": null,
      "node_id": "Mysql",
      "node_name": "Mysql",
      "node_type": "Mysql"
    },
    {
      "env_id": 913,
      "node_id": "913",
      "node_name": "apm-alarm:cn-east-204",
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
    },
    {
      "env_id": 42,
      "node_id": "42",
      "node_name": "apm-access:cn-east-204-AZ1",
      "node_type": "Env"
    },
    {
      "env_id": 53,
      "node_id": "53",
      "node_name": "apm-master:cn-east-204",
      "node_type": "Env"
    },
    {
      "env_id": 54,
      "node_id": "54",
      "node_name": "apm-front:cn-east-204",
      "node_type": "Env"
    },
    {
      "env_id": 43,
      "node_id": "43",
      "node_name": "apm-access:cn-east-204-AZ2",
      "node_type": "Env"
    }
  ],
  "real_end_time": 1667466896000,
  "real_start_time": 1667465696000
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
