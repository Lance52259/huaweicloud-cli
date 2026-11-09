# CreateSchedule

用户通过北向接口在指定边缘节点上创建调度计划

- 云服务：IoTEdge（IoTEdge）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/edge-nodes/{{edge_node_id}}/schedules`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --edge_node_id
    required    string    path    边缘节点ID
  --cycle_type
    required    string    body    调度计划的循环类型，once表示在start_time执行，end_time结束；daliy表示start_time-end_time之间每天都执行
  --enabled
    required    boolean    body    调度计划是否生效
  --end_time
    required    integer    body    调度计划结束时间，毫秒级别的时间戳
  --name
    required    string    body    调度计划名称
  --priority
    required    integer    body    调度计划优先级。
  --tasks.[N].action
    required    string    body    任务执行的动作，当前支持SetProperties
  --tasks.[N].device_ids.[N]
    required    array<string>    body    设备id数组
  --tasks.[N].paras
    required    object    body    对应action的参数
  --daily.exceptional_dates.invalid_dates.[N]
    optional    array<string>    body    无效日期
  --daily.exceptional_dates.valid_dates.[N]
    optional    array<string>    body    例外日期
  --daily.time_spans.[N].end
    optional    string    body    结束时间，不包含日期，为本地时刻，根据网关侧的本地时间进行调度
  --daily.time_spans.[N].start
    optional    string    body    开始时间；不包含日期，为本地时刻，根据网关侧的本地时间进行调度
  --daily.weekdays
    optional    object    body    描述此任务有效的星期几，为数组。如果为null，则表示start_time-endtime之间，每天都执行；如果为空数组，则表示start_time-endtime之间，每天都不执行；如果为[1, 2]，则表示每周一、二执行。
  --schedule_id
    optional    string    body    调度计划id，租户下唯一，选填如不填则随机生成
  --start_time
    optional    integer    body    调度计划起始时间，毫秒级别的时间戳，可选值，不填表示立即执行
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud IoTEdge CreateSchedule/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IoTEdge CreateSchedule/v2 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "cycle_type": "daily",
    "daily": {
      "exceptional_dates": {
        "invalid_dates": [
          {}
        ],
        "valid_dates": [
          {}
        ]
      },
      "time_spans": [
        {
          "end": "11:49:00",
          "start": "11:40:00"
        }
      ],
      "weekdays": {}
    },
    "enabled": true,
    "end_time": 1691572410000,
    "name": "H1照明控制",
    "priority": 8,
    "schedule_id": "1A",
    "start_time": 1691572410000,
    "tasks": [
      {
        "action": "SetProperties",
        "device_ids": [
          {}
        ],
        "paras": [
          {
            "properties": {
              "Switch": 1
            },
            "service_id": "dataService"
          }
        ]
      }
    ]
  },
  "path": {
    "edge_node_id": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud IoTEdge CreateSchedule/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 201）字段：

```text
  schedule_id
    string    调度计划id，租户下唯一
  node_id
    string    节点id
  name
    string    调度计划名称
  cycle_type
    string    调度计划的循环类型
  enabled
    boolean    调度计划是否生效
  reset_current_task
    boolean    是否立即执行
  start_time
    integer    调度计划起始时间，毫秒级别的时间戳
  end_time
    integer    调度计划结束时间，毫秒级别的时间戳
  priority
    integer    调度计划优先级, 1-16
  daily.exceptional_dates.valid_dates.[N]
    array<string>    例外日期
  daily.exceptional_dates.invalid_dates.[N]
    array<string>    无效日期
  daily.time_spans.[N].start
    string    开始时间；不包含日期，为本地时刻，根据网关侧的本地时间进行调度
  daily.time_spans.[N].end
    string    结束时间，不包含日期，为本地时刻，根据网关侧的本地时间进行调度
  daily.weekdays
    object    描述此任务有效的星期几，为数组。如果为null，则表示start_time-endtime之间，每天都执行；如果为空数组，则表示start_time-endtime之间，每天都不执行；如果为[1, 2]，则表示每周一、二执行。
  tasks.[N].device_ids.[N]
    array<string>    设备id数组
  tasks.[N].action
    string    任务执行的动作，当前支持SetProperties
  tasks.[N].paras
    object    对应action的参数
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "cycle_type": "daily",
  "daily": {
    "exceptional_dates": {
      "invalid_dates": [
        "2023-01-02"
      ],
      "valid_dates": [
        "2023-01-01"
      ]
    },
    "time_spans": [
      {
        "end": "11:49:00",
        "start": "11:40:00"
      }
    ],
    "weekdays": [
      1,
      2,
      3
    ]
  },
  "enabled": true,
  "end_time": 1691572410000,
  "name": "H1照明控制",
  "node_id": "node1",
  "priority": 8,
  "reset_current_task": false,
  "schedule_id": "1A",
  "start_time": 1691572410000,
  "tasks": [
    {
      "action": "SetProperties",
      "device_ids": [
        "device1"
      ],
      "paras": [
        {
          "properties": {
            "Switch": 1
          },
          "service_id": "dataService"
        }
      ]
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
