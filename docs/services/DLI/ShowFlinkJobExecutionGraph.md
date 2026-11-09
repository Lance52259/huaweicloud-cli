# ShowFlinkJobExecutionGraph

查询Flink作业执行计划。

- 云服务：DLI（DLI）
- 接口版本：v1
- 请求方式：`GET /v1.0/{{project_id}}/streaming/jobs/{{job_id}}/execute-graph`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --job_id
    required    integer    path    作业ID。
```

## 请求示例

```bash
hcloud DLI ShowFlinkJobExecutionGraph --cli-profile=profileName --project_id=value --job_id=1
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  execute_graph.duration
    integer    作业运行时长。
  execute_graph.end-time
    integer    作业停止时间。
  execute_graph.isStoppable
    boolean    是否可停止。
  execute_graph.jid
    string    flink作业id。
  execute_graph.name
    string    flink作业名字。
  execute_graph.start-time
    integer    作业启动时间。
  execute_graph.state
    string    作业运行状态。
  is_success
    string    请求是否成功
  message
    string    消息内容。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "execute_graph": {
    "duration": 516274,
    "end-time": -1,
    "isStoppable": false,
    "jid": "4e966f43f2c90b0e1bf3188ecf55504b",
    "jmx-metric-port": -1,
    "name": "",
    "now": 1578905004710,
    "plan": {
      "jid": "4e966f43f2c90b0e1bf3188ecf55504b",
      "name": "",
      "nodes": [
        {
          "description": "Sink: AUDI_CHEAPER_THAN_30W",
          "id": "15262ed2e480542a546ce9514170c8bf",
          "inputs": [
            {
              "exchange": "pipelined_bounded",
              "id": "c9235a26195589826000b27f7d761f13",
              "num": 0,
              "ship_strategy": "FORWARD"
            }
          ],
          "operator": "",
          "operator_strategy": "",
          "optimizer_properties": {},
          "parallelism": 1
        },
        {
          "description": "Map -\u0026gt; where: (AND(LIKE(CAR_BRAND, _UTF-16LE'audi%'), \u0026lt;(CAR_PRICE, 30))), select: (CAR_ID, CAR_OWNER, CAR_BRAND, CAR_PRICE) -\u0026gt; to: Tuple2 -\u0026gt; Flat Map",
          "id": "c9235a26195589826000b27f7d761f13",
          "inputs": [
            {
              "exchange": "pipelined_bounded",
              "id": "bc764cd8ddf7a0cff126f51c16239658",
              "num": 0,
              "ship_strategy": "FORWARD"
            }
          ],
          "operator": "",
          "operator_strategy": "",
          "optimizer_properties": {},
          "parallelism": 1
        },
        {
          "description": "Source: DIS_128_CAR_INFOS",
          "id": "bc764cd8ddf7a0cff126f51c16239658",
          "operator": "",
          "operator_strategy": "",
          "optimizer_properties": {},
          "parallelism": 1
        },
        {
          "description": "Sink: CAR_INFO_DATA",
          "id": "6a739966c5220e4a0f256fe41d02793b",
          "inputs": [
            {
              "exchange": "pipelined_bounded",
              "id": "6cdc5bb954874d922eaee11a8e7b5dd5",
              "num": 0,
              "ship_strategy": "FORWARD"
            }
          ],
          "operator": "",
          "operator_strategy": "",
          "optimizer_properties": {},
          "parallelism": 1
        },
        {
          "description": "Source: Custom Source -\u0026gt; select: (_UTF-16LE'1' AS CAR_ID, _UTF-16LE'lilei' AS CAR_OWNER, _UTF-16LE'bmw320i' AS CAR_BRAND, 28 AS CAR_PRICE) -\u0026gt; to: Tuple2 -\u0026gt; Flat Map",
          "id": "6cdc5bb954874d922eaee11a8e7b5dd5",
          "operator": "",
          "operator_strategy": "",
          "optimizer_properties": {},
          "parallelism": 1
        },
        {
          "description": "Sink: CAR_INFO_DATA",
          "id": "ac1799ab18d143a12ca3550fb1dfc3a5",
          "inputs": [
            {
              "exchange": "pipelined_bounded",
              "id": "2963852293169ba90d9d1e7d6308db5c",
              "num": 0,
              "ship_strategy": "FORWARD"
            }
          ],
          "operator": "",
          "operator_strategy": "",
          "optimizer_properties": {},
          "parallelism": 1
        },
        {
          "description": "Source: Custom Source -\u0026gt; select: (_UTF-16LE'2' AS CAR_ID, _UTF-16LE'hanmeimei' AS CAR_OWNER, _UTF-16LE'audia4' AS CAR_BRAND, 27 AS CAR_PRICE) -\u0026gt; to: Tuple2 -\u0026gt; Flat Map",
          "id": "2963852293169ba90d9d1e7d6308db5c",
          "operator": "",
          "operator_strategy": "",
          "optimizer_properties": {},
          "parallelism": 1
        }
      ]
    },
    "start-time": 1578904488436,
    "state": "RUNNING",
    "status-counts": {
      "CANCELED": 0,
      "CANCELING": 0,
      "CREATED": 0,
      "DEPLOYING": 0,
      "FAILED": 0,
      "FINISHED": 4,
      "RECONCILING": 0,
      "RUNNING": 3,
      "SCHEDULED": 0
    },
    "timestamps": {
      "CANCELED": 0,
      "CANCELLING": 0,
      "CREATED": 1578904488436,
      "FAILED": 0,
      "FAILING": 0,
      "FINISHED": 0,
      "RECONCILING": 0,
      "RESTARTING": 0,
      "RUNNING": 1578904488665,
      "SUSPENDED": 0,
      "SUSPENDING": 0
    },
    "vertices": [
      {
        "backpressure-level": "ok",
        "duration": 499580,
        "end-time": -1,
        "id": "bc764cd8ddf7a0cff126f51c16239658",
        "metrics": {
          "read-bytes": 0,
          "read-bytes-complete": true,
          "read-records": 0,
          "read-records-complete": true,
          "write-bytes": 0,
          "write-bytes-complete": true,
          "write-records": 50,
          "write-records-complete": true
        },
        "name": "Source: DIS_128_CAR_INFOS",
        "parallelism": 1,
        "start-time": 1578904505130,
        "status": "RUNNING",
        "tasks": {
          "CANCELED": 0,
          "CANCELING": 0,
          "CREATED": 0,
          "DEPLOYING": 0,
          "FAILED": 0,
          "FINISHED": 0,
          "RECONCILING": 0,
          "RUNNING": 1,
          "SCHEDULED": 0
        }
      },
      {
        "duration": 871,
        "end-time": 1578904506009,
        "id": "6cdc5bb954874d922eaee11a8e7b5dd5",
        "metrics": {
          "read-bytes": 0,
          "read-bytes-complete": true,
          "read-records": 0,
          "read-records-complete": true,
          "write-bytes": 0,
          "write-bytes-complete": true,
          "write-records": 1,
          "write-records-complete": true
        },
        "name": "Source: Custom Source -\u003e select: (_UTF-16LE'1' AS CAR_ID, _UTF-16LE'lilei' AS CAR_OWNER, _UTF-16LE'bmw320i' AS CAR_BRAND, 28 AS CAR_PRICE) -\u003e to: Tuple2 -\u003e Flat Map",
        "parallelism": 1,
        "start-time": 1578904505138,
        "status": "FINISHED",
        "tasks": {
          "CANCELED": 0,
          "CANCELING": 0,
          "CREATED": 0,
          "DEPLOYING": 0,
          "FAILED": 0,
          "FINISHED": 1,
          "RECONCILING": 0,
          "RUNNING": 0,
          "SCHEDULED": 0
        }
      },
      {
        "duration": 877,
        "end-time": 1578904506017,
        "id": "2963852293169ba90d9d1e7d6308db5c",
        "metrics": {
          "read-bytes": 0,
          "read-bytes-complete": true,
          "read-records": 0,
          "read-records-complete": true,
          "write-bytes": 0,
          "write-bytes-complete": true,
          "write-records": 1,
          "write-records-complete": true
        },
        "name": "Source: Custom Source -\u003e select: (_UTF-16LE'2' AS CAR_ID, _UTF-16LE'hanmeimei' AS CAR_OWNER, _UTF-16LE'audia4' AS CAR_BRAND, 27 AS CAR_PRICE) -\u003e to: Tuple2 -\u003e Flat Map",
        "parallelism": 1,
        "start-time": 1578904505140,
        "status": "FINISHED",
        "tasks": {
          "CANCELED": 0,
          "CANCELING": 0,
          "CREATED": 0,
          "DEPLOYING": 0,
          "FAILED": 0,
          "FINISHED": 1,
          "RECONCILING": 0,
          "RUNNING": 0,
          "SCHEDULED": 0
        }
      },
      {
        "backpressure-level": "ok",
        "duration": 499569,
        "end-time": -1,
        "id": "c9235a26195589826000b27f7d761f13",
        "metrics": {
          "read-bytes": 1495,
          "read-bytes-complete": true,
          "read-records": 50,
          "read-records-complete": true,
          "write-bytes": 0,
          "write-bytes-complete": true,
          "write-records": 49,
          "write-records-complete": true
        },
        "name": "Map -\u003e where: (AND(LIKE(CAR_BRAND, _UTF-16LE'audi%'), \u003c(CAR_PRICE, 30))), select: (CAR_ID, CAR_OWNER, CAR_BRAND, CAR_PRICE) -\u003e to: Tuple2 -\u003e Flat Map",
        "parallelism": 1,
        "start-time": 1578904505141,
        "status": "RUNNING",
        "tasks": {
          "CANCELED": 0,
          "CANCELING": 0,
          "CREATED": 0,
          "DEPLOYING": 0,
          "FAILED": 0,
          "FINISHED": 0,
          "RECONCILING": 0,
          "RUNNING": 1,
          "SCHEDULED": 0
        }
      },
      {
        "backpressure-level": "ok",
        "duration": 499434,
        "end-time": -1,
        "id": "15262ed2e480542a546ce9514170c8bf",
        "metrics": {
          "read-bytes": 2695,
          "read-bytes-complete": true,
          "read-records": 49,
          "read-records-complete": true,
          "write-bytes": 0,
          "write-bytes-complete": true,
          "write-records": 0,
          "write-records-complete": true
        },
        "name": "Sink: AUDI_CHEAPER_THAN_30W",
        "parallelism": 1,
        "start-time": 1578904505276,
        "status": "RUNNING",
        "tasks": {
          "CANCELED": 0,
          "CANCELING": 0,
          "CREATED": 0,
          "DEPLOYING": 0,
          "FAILED": 0,
          "FINISHED": 0,
          "RECONCILING": 0,
          "RUNNING": 1,
          "SCHEDULED": 0
        }
      },
      {
        "duration": 1566,
        "end-time": 1578904506843,
        "id": "6a739966c5220e4a0f256fe41d02793b",
        "metrics": {
          "read-bytes": 56,
          "read-bytes-complete": true,
          "read-records": 1,
          "read-records-complete": true,
          "write-bytes": 0,
          "write-bytes-complete": true,
          "write-records": 0,
          "write-records-complete": true
        },
        "name": "Sink: CAR_INFO_DATA",
        "parallelism": 1,
        "start-time": 1578904505277,
        "status": "FINISHED",
        "tasks": {
          "CANCELED": 0,
          "CANCELING": 0,
          "CREATED": 0,
          "DEPLOYING": 0,
          "FAILED": 0,
          "FINISHED": 1,
          "RECONCILING": 0,
          "RUNNING": 0,
          "SCHEDULED": 0
        }
      },
      {
        "duration": 1432,
        "end-time": 1578904506711,
        "id": "ac1799ab18d143a12ca3550fb1dfc3a5",
        "metrics": {
          "read-bytes": 59,
          "read-bytes-complete": true,
          "read-records": 1,
          "read-records-complete": true,
          "write-bytes": 0,
          "write-bytes-complete": true,
          "write-records": 0,
          "write-records-complete": true
        },
        "name": "Sink: CAR_INFO_DATA",
        "parallelism": 1,
        "start-time": 1578904505279,
        "status": "FINISHED",
        "tasks": {
          "CANCELED": 0,
          "CANCELING": 0,
          "CREATED": 0,
          "DEPLOYING": 0,
          "FAILED": 0,
          "FINISHED": 1,
          "RECONCILING": 0,
          "RUNNING": 0,
          "SCHEDULED": 0
        }
      }
    ]
  },
  "is_success": "true",
  "message": "查询作业执行流图成功"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DLI.14001",
  "error_msg": "作业的执行流图不存在作业的执行流图不存在"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
