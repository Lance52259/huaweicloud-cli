# UpdateJob

修改作业

- 云服务：DLF（DLF）
- 接口版本：v1
- 请求方式：`PUT /v1/{{project_id}}/jobs/{{job_name}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace
    optional    string    header    工作空间id
  --job_name
    required    string    path    作业名称.
  --basicConfig.customFields
    optional    object    body    用户自定义属性字段
  --basicConfig.executeUser
    optional    string    body    作业执行用户
  --basicConfig.instanceTimeout
    optional    integer    body    实例超时时间
  --basicConfig.owner
    optional    string    body    作业责任人
  --basicConfig.priority
    optional    integer    body    执行优先级
  --basicConfig.taskPriority
    optional    integer    body    作业优先级，取值范围[0, 2]，默认值是0。0代表高优先级，1代表中优先级，2代表低优先级。
  --directory
    optional    string    body    -
  --id
    optional    integer    body    -
  --jobType
    optional    string    body    -
  --lastUpdateUser
    optional    string    body    -
  --name
    optional    string    body    -
  --nodes.[N].condition.[N].expression
    optional    string    body    -
  --nodes.[N].condition.[N].preNodeName
    optional    string    body    -
  --nodes.[N].cronTrigger.dependJobs.dependFailPolicy
    optional    string    body    依赖作业任务执行失败处理策略
  --nodes.[N].cronTrigger.dependJobs.dependPeriod
    optional    string    body    依赖周期
  --nodes.[N].cronTrigger.dependJobs.jobs.[N]
    optional    array<string>    body    依赖的作业名称列表，必须依赖已存在的作业.
  --nodes.[N].cronTrigger.dependJobs.otherWorkSpaceJobs.[N].dependOnLastPeriod
    optional    boolean    body    是否依赖最近一个周期
  --nodes.[N].cronTrigger.dependJobs.otherWorkSpaceJobs.[N].jobName
    optional    string    body    作业名
  --nodes.[N].cronTrigger.dependJobs.otherWorkSpaceJobs.[N].workSpace
    optional    string    body    工作空间名
  --nodes.[N].cronTrigger.dependJobs.sameWorkSpaceJobs.[N].dependOnLastPeriod
    optional    boolean    body    是否依赖最近一个周期
  --nodes.[N].cronTrigger.dependJobs.sameWorkSpaceJobs.[N].jobName
    optional    string    body    作业名
  --nodes.[N].cronTrigger.dependJobs.sameWorkSpaceJobs.[N].workSpace
    optional    string    body    工作空间名
  --nodes.[N].cronTrigger.dependPrePeriod
    optional    boolean    body    是否依赖本作业上一个运行周期任务的执行结果
  --nodes.[N].cronTrigger.endTime
    optional    string    body    -
  --nodes.[N].cronTrigger.expression
    optional    string    body    Cron表达式
  --nodes.[N].cronTrigger.startTime
    optional    string    body    -
  --nodes.[N].eventTrigger.channel
    optional    string    body    DIS通道名称
  --nodes.[N].eventTrigger.concurrent
    optional    integer    body    调度并发数
  --nodes.[N].eventTrigger.eventType
    optional    string    body    事件类型
  --nodes.[N].eventTrigger.failPolicy
    optional    string    body    执行失败处理策略
  --nodes.[N].eventTrigger.readPolicy
    optional    string    body    读取策略
  --nodes.[N].failPolicy
    optional    string    body    作业失败策略
  --nodes.[N].location.x
    optional    integer    body    -
  --nodes.[N].location.y
    optional    integer    body    -
  --nodes.[N].maxExecutionTime
    optional    integer    body    节点最大执行时间
  --nodes.[N].name
    optional    string    body    -
  --nodes.[N].nodeProperties
    optional    string    body    节点的属性
  --nodes.[N].nodeType
    optional    string    body    节点的类型
  --nodes.[N].pollingInterval
    optional    integer    body    轮询节点执行结果时间间隔
  --nodes.[N].preNodeNames
    optional    string    body    本节点依赖的前一个节点名称
  --nodes.[N].retryInterval
    optional    integer    body    失败重试时间间隔
  --nodes.[N].retryTimes
    optional    integer    body    节点失败重试次数
  --params.[N].name
    optional    string    body    -
  --params.[N].paramType
    optional    string    body    -
  --params.[N].value
    optional    string    body    -
  --schedule.cron.dependJobs.dependFailPolicy
    optional    string    body    依赖作业任务执行失败处理策略
  --schedule.cron.dependJobs.dependPeriod
    optional    string    body    依赖周期
  --schedule.cron.dependJobs.jobs.[N]
    optional    array<string>    body    依赖的作业名称列表，必须依赖已存在的作业.
  --schedule.cron.dependJobs.otherWorkSpaceJobs.[N].dependOnLastPeriod
    optional    boolean    body    是否依赖最近一个周期
  --schedule.cron.dependJobs.otherWorkSpaceJobs.[N].jobName
    optional    string    body    作业名
  --schedule.cron.dependJobs.otherWorkSpaceJobs.[N].workSpace
    optional    string    body    工作空间名
  --schedule.cron.dependJobs.sameWorkSpaceJobs.[N].dependOnLastPeriod
    optional    boolean    body    是否依赖最近一个周期
  --schedule.cron.dependJobs.sameWorkSpaceJobs.[N].jobName
    optional    string    body    作业名
  --schedule.cron.dependJobs.sameWorkSpaceJobs.[N].workSpace
    optional    string    body    工作空间名
  --schedule.cron.dependPrePeriod
    optional    boolean    body    是否依赖本作业上一个运行周期任务的执行结果
  --schedule.cron.endTime
    optional    string    body    -
  --schedule.cron.expression
    optional    string    body    Cron表达式
  --schedule.cron.startTime
    optional    string    body    -
  --schedule.event.channel
    optional    string    body    DIS通道名称
  --schedule.event.concurrent
    optional    integer    body    调度并发数
  --schedule.event.eventType
    optional    string    body    事件类型
  --schedule.event.failPolicy
    optional    string    body    执行失败处理策略
  --schedule.event.readPolicy
    optional    string    body    读取策略
  --schedule.scheType
    optional    string    body    -
```

## 请求示例

1. 执行 `hcloud DLF UpdateJob --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DLF UpdateJob --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "basicConfig": {
      "customFields": "value",
      "executeUser": "value",
      "instanceTimeout": 1,
      "owner": "value",
      "priority": 1,
      "taskPriority": 1
    },
    "directory": "value",
    "id": 1,
    "jobType": "value",
    "lastUpdateUser": "value",
    "name": "value",
    "nodes": [
      {
        "condition": [
          {
            "expression": "value",
            "preNodeName": "value"
          }
        ],
        "cronTrigger": {
          "dependJobs": {
            "dependFailPolicy": "value",
            "dependPeriod": "value",
            "jobs": [
              {}
            ],
            "otherWorkSpaceJobs": [
              {
                "dependOnLastPeriod": true,
                "jobName": "value",
                "workSpace": "value"
              }
            ],
            "sameWorkSpaceJobs": [
              {
                "dependOnLastPeriod": true,
                "jobName": "value",
                "workSpace": "value"
              }
            ]
          },
          "dependPrePeriod": true,
          "endTime": "value",
          "expression": "value",
          "startTime": "value"
        },
        "eventTrigger": {
          "channel": "value",
          "concurrent": 1,
          "eventType": "value",
          "failPolicy": "value",
          "readPolicy": "value"
        },
        "failPolicy": "value",
        "location": {
          "x": 1,
          "y": 1
        },
        "maxExecutionTime": 1,
        "name": "value",
        "nodeProperties": "value",
        "nodeType": "value",
        "pollingInterval": 1,
        "preNodeNames": "value",
        "retryInterval": 1,
        "retryTimes": 1
      }
    ],
    "params": [
      {
        "name": "value",
        "paramType": "value",
        "value": "value"
      }
    ],
    "schedule": {
      "cron": {
        "dependJobs": {
          "dependFailPolicy": "value",
          "dependPeriod": "value",
          "jobs": [
            {}
          ],
          "otherWorkSpaceJobs": [
            {
              "dependOnLastPeriod": true,
              "jobName": "value",
              "workSpace": "value"
            }
          ],
          "sameWorkSpaceJobs": [
            {
              "dependOnLastPeriod": true,
              "jobName": "value",
              "workSpace": "value"
            }
          ]
        },
        "dependPrePeriod": true,
        "endTime": "value",
        "expression": "value",
        "startTime": "value"
      },
      "event": {
        "channel": "value",
        "concurrent": 1,
        "eventType": "value",
        "failPolicy": "value",
        "readPolicy": "value"
      },
      "scheType": "value"
    }
  },
  "path": {
    "job_name": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud DLF UpdateJob --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
