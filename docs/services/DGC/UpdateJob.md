# UpdateJob

修改作业

- 云服务：DGC（DGC）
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
  --name
    required    string    body    作业名称
  --nodes.[N].location.x
    required    string    body    节点在作业画布上的横轴位置
  --nodes.[N].location.y
    required    string    body    节点在作业画布上的纵轴位置
  --nodes.[N].name
    required    string    body    节点名称，只能包含六种字符：英文字母、数字、中文、中划线、下划线和点号，且长度小于等于128个字符。同一个作业中节点名称不能重复。
  --nodes.[N].properties.[N].name
    required    string    body    属性名称
  --nodes.[N].properties.[N].value
    required    string    body    属性值
  --nodes.[N].type
    required    string    body    节点的类型
  --processType
    required    string    body    作业类型，REAL_TIME： 实时处理，BATCH：批处理
  --approvers.[N].approverName
    optional    string    body    审批人名称
  --basicConfig.agency
    optional    string    body    作业委托的名称
  --basicConfig.customFields
    optional    object    body    用户自定义属性字段
  --basicConfig.executeUser
    optional    string    body    作业执行用户
  --basicConfig.instanceTimeout
    optional    integer    body    实例超时时间
  --basicConfig.isIgnoreWaiting
    optional    integer    body    实例超时是否忽略等待时间, 取值范围为0和1, 0：表示实例超时不忽略等待时间1：表示实例超时忽略等待时间
  --basicConfig.owner
    optional    string    body    作业责任人
  --basicConfig.priority
    optional    integer    body    执行优先级
  --basicConfig.tags.[N]
    optional    array<string>    body    作业标签列表
  --basicConfig.taskPriority
    optional    integer    body    作业优先级，取值范围[0, 2]，默认值是0。0代表高优先级，1代表中优先级，2代表低优先级。
  --cleanOverdueDays
    optional    integer    body    设置作业的最大超时时间。
  --cleanWaitingJob
    optional    string    body    清除等待的作业。
  --directory
    optional    string    body    作业在目录树上的路径。创建作业时如果路径目录不存在，会自动创建目录，如/dir/a/，默认在根目录/。
  --emptyRunningJob
    optional    string    body    取值为0和1，1表示空跑，0表示：取消空跑，不设置该参数时，默认为0。
  --lastUpdateUser
    optional    string    body    作业最后修改人
  --logPath
    optional    string    body    作业运行日志存放的OBS路径。
  --nodes.[N].conditions.[N].expression
    optional    string    body    EL表达式，如果EL表达式的计算结果为true，则触发执行本节点
  --nodes.[N].conditions.[N].preNodeName
    optional    string    body    本节点依赖的前一个节点名称
  --nodes.[N].cronTrigger.concurrent
    optional    integer    body    并发调用数
  --nodes.[N].cronTrigger.dependJobs.dependFailPolicy
    optional    string    body    依赖作业任务执行失败处理策略
  --nodes.[N].cronTrigger.dependJobs.dependPeriod
    optional    string    body    依赖周期
  --nodes.[N].cronTrigger.dependJobs.jobs.[N]
    optional    array<string>    body    依赖的作业名称列表，必须依赖已存在的作业.
  --nodes.[N].cronTrigger.dependJobs.otherWorkSpaceJobs.[N].dependOnLastNPeriodValue
    optional    integer    body    依赖上N个周期
  --nodes.[N].cronTrigger.dependJobs.otherWorkSpaceJobs.[N].dependOnLastPeriod
    optional    boolean    body    是否依赖最近一个周期
  --nodes.[N].cronTrigger.dependJobs.otherWorkSpaceJobs.[N].dependType
    optional    string    body    依赖的规则
  --nodes.[N].cronTrigger.dependJobs.otherWorkSpaceJobs.[N].jobName
    optional    string    body    作业名
  --nodes.[N].cronTrigger.dependJobs.otherWorkSpaceJobs.[N].workSpace
    optional    string    body    工作空间名
  --nodes.[N].cronTrigger.dependJobs.otherWorkSpaceJobs.[N].workSpaceId
    optional    string    body    工作空间名ID
  --nodes.[N].cronTrigger.dependJobs.sameWorkSpaceJobs.[N].dependOnLastNPeriodValue
    optional    integer    body    依赖上N个周期
  --nodes.[N].cronTrigger.dependJobs.sameWorkSpaceJobs.[N].dependOnLastPeriod
    optional    boolean    body    是否依赖最近一个周期
  --nodes.[N].cronTrigger.dependJobs.sameWorkSpaceJobs.[N].dependType
    optional    string    body    依赖的规则
  --nodes.[N].cronTrigger.dependJobs.sameWorkSpaceJobs.[N].jobName
    optional    string    body    作业名
  --nodes.[N].cronTrigger.dependJobs.sameWorkSpaceJobs.[N].workSpace
    optional    string    body    工作空间名
  --nodes.[N].cronTrigger.dependJobs.sameWorkSpaceJobs.[N].workSpaceId
    optional    string    body    工作空间名ID
  --nodes.[N].cronTrigger.dependPrePeriod
    optional    boolean    body    是否依赖本作业上一个运行周期任务的执行结果
  --nodes.[N].cronTrigger.endTime
    optional    string    body    调度结束时间，采用ISO 8601时间表示方法，格式为yyyy-MM-dd'T'HH:mm:ssZ，例如2018-10-22T23:59:59+08表示的时间为2018年10月22日23时59分59秒，在正8区，即北京时区。如果结束时间不配置，作业会按照调度周期一直执行下去。
  --nodes.[N].cronTrigger.expression
    optional    string    body    Cron表达式
  --nodes.[N].cronTrigger.expressionTimeZone
    optional    string    body    时区
  --nodes.[N].cronTrigger.period
    optional    string    body    用于描述运行的间隔时间，格式为时间+时间单位。需要与expression中的表达式对应
  --nodes.[N].cronTrigger.startTime
    optional    string    body    调度开始时间，采用ISO 8601时间表示方法，格式为yyyy-MM-dd'T'HH:mm:ssZ，例如2018-10-22T23:59:59+08表示的时间为2018年10月22日23时59分59秒，在正8区，即北京时区。
  --nodes.[N].eventTrigger.channel
    optional    string    body    DIS通道名称
  --nodes.[N].eventTrigger.concurrent
    optional    integer    body    调度并发数
  --nodes.[N].eventTrigger.eventType
    optional    string    body    事件类型
  --nodes.[N].eventTrigger.failPolicy
    optional    string    body    执行失败处理策略
  --nodes.[N].eventTrigger.readPolicy
    optional    string    body    读取策略，LAST ：从上次位置读取，NEW- 从最新位置读取，默认为LAST
  --nodes.[N].execTimeOutRetry
    optional    string    body    节点是否超时重试
  --nodes.[N].failPolicy
    optional    string    body    作业失败策略
  --nodes.[N].maxExecutionTime
    optional    integer    body    节点最大执行时间
  --nodes.[N].pollingInterval
    optional    integer    body    轮询节点执行结果时间间隔
  --nodes.[N].preNodeName.[N]
    optional    array<string>    body    本本节点依赖的前面的节点名称列表
  --nodes.[N].retryInterval
    optional    integer    body    失败重试时间间隔
  --nodes.[N].retryTimes
    optional    integer    body    节点失败重试次数
  --params.[N].name
    optional    string    body    参数名称，只能包含英文字母、数字、中划线和下划线。
  --params.[N].type
    optional    string    body    参数类型
  --params.[N].value
    optional    string    body    参数值
  --schedule.cron.dependJobs.dependFailPolicy
    optional    string    body    依赖作业任务执行失败处理策略
  --schedule.cron.dependJobs.dependPeriod
    optional    string    body    依赖周期
  --schedule.cron.dependJobs.jobs.[N]
    optional    array<string>    body    依赖的作业名称列表，必须依赖已存在的作业.
  --schedule.cron.dependJobs.otherWorkSpaceJobs.[N].dependOnLastNPeriodValue
    optional    integer    body    依赖上N个周期
  --schedule.cron.dependJobs.otherWorkSpaceJobs.[N].dependOnLastPeriod
    optional    boolean    body    是否依赖最近一个周期
  --schedule.cron.dependJobs.otherWorkSpaceJobs.[N].dependType
    optional    string    body    依赖的规则
  --schedule.cron.dependJobs.otherWorkSpaceJobs.[N].jobName
    optional    string    body    作业名
  --schedule.cron.dependJobs.otherWorkSpaceJobs.[N].workSpace
    optional    string    body    工作空间名
  --schedule.cron.dependJobs.otherWorkSpaceJobs.[N].workSpaceId
    optional    string    body    工作空间名ID
  --schedule.cron.dependJobs.sameWorkSpaceJobs.[N].dependOnLastNPeriodValue
    optional    integer    body    依赖上N个周期
  --schedule.cron.dependJobs.sameWorkSpaceJobs.[N].dependOnLastPeriod
    optional    boolean    body    是否依赖最近一个周期
  --schedule.cron.dependJobs.sameWorkSpaceJobs.[N].dependType
    optional    string    body    依赖的规则
  --schedule.cron.dependJobs.sameWorkSpaceJobs.[N].jobName
    optional    string    body    作业名
  --schedule.cron.dependJobs.sameWorkSpaceJobs.[N].workSpace
    optional    string    body    工作空间名
  --schedule.cron.dependJobs.sameWorkSpaceJobs.[N].workSpaceId
    optional    string    body    工作空间名ID
  --schedule.cron.dependPrePeriod
    optional    boolean    body    是否依赖本作业上一个运行周期任务的执行结果
  --schedule.cron.endTime
    optional    string    body    调度结束时间，采用ISO 8601时间表示方法，格式为yyyy-MM-dd'T'HH:mm:ssZ，例如2018-10-22T23:59:59+08表示的时间为2018年10月22日23时59分59秒，在正8区，即北京时区。如果结束时间不配置，作业会按照调度周期一直执行下去
  --schedule.cron.expression
    optional    string    body    Cron表达式，格式为"<秒> <分> <时> <天> <月> <星期>"
  --schedule.cron.expressionTimeZone
    optional    string    body    Cron表达式对应的时区信息，例如GMT+8
  --schedule.cron.intervalType
    optional    string    body    调度间隔类型：
    - minutes：分钟
    - hours：小时
    - days：天
    - weeks： 周
    - months：月
    - seasons： 季
    - years：年
  --schedule.cron.startTime
    optional    string    body    调度开始时间，采用ISO 8601时间表示方法，格式为yyyy-MM-dd'T'HH:mm:ssZ，例如2018-10-22T23:59:59+08表示的时间为2018年10月22日23时59分59秒，在正8区，即北京时区
  --schedule.event.channel
    optional    string    body    DIS通道名称
  --schedule.event.concurrent
    optional    integer    body    调度并发数
  --schedule.event.eventType
    optional    string    body    事件类型
  --schedule.event.failPolicy
    optional    string    body    执行失败处理策略
  --schedule.event.readPolicy
    optional    string    body    读取策略，LAST ：从上次位置读取，NEW- 从最新位置读取，默认为LAST
  --schedule.type
    optional    string    body    调度类型
    - EXECUTE_ONCE: 作业立即运行，只运行一次。
    - CRON: 作业按指定频率周期执行。
    - EVENT:  根据事件触发执行。
  --singleNodeJobFlag
    optional    boolean    body    是否选择单任务，默认为false
  --singleNodeJobType
    optional    string    body    单任务类型
  --targetStatus
    optional    string    body    在开启审批开关后，需要填写该字段。表示创建作业的目标状态，有三种状态：SAVED、SUBMITTED和PRODUCTION，分别表示作业创建后是保存态，提交态，生产态。
```

## 请求示例

1. 执行 `hcloud DGC UpdateJob --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DGC UpdateJob --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "approvers": [
      {
        "approverName": "value"
      }
    ],
    "basicConfig": {
      "agency": "value",
      "customFields": "value",
      "executeUser": "value",
      "instanceTimeout": 1,
      "isIgnoreWaiting": 1,
      "owner": "value",
      "priority": 1,
      "tags": [
        {}
      ],
      "taskPriority": 1
    },
    "cleanOverdueDays": 1,
    "cleanWaitingJob": "value",
    "directory": "value",
    "emptyRunningJob": "value",
    "lastUpdateUser": "value",
    "logPath": "value",
    "name": "value",
    "nodes": [
      {
        "conditions": [
          {
            "expression": "value",
            "preNodeName": "value"
          }
        ],
        "cronTrigger": {
          "concurrent": 1,
          "dependJobs": {
            "dependFailPolicy": "value",
            "dependPeriod": "value",
            "jobs": [
              {}
            ],
            "otherWorkSpaceJobs": [
              {
                "dependOnLastNPeriodValue": 1,
                "dependOnLastPeriod": true,
                "dependType": "value",
                "jobName": "value",
                "workSpace": "value",
                "workSpaceId": "value"
              }
            ],
            "sameWorkSpaceJobs": [
              {
                "dependOnLastNPeriodValue": 1,
                "dependOnLastPeriod": true,
                "dependType": "value",
                "jobName": "value",
                "workSpace": "value",
                "workSpaceId": "value"
              }
            ]
          },
          "dependPrePeriod": true,
          "endTime": "value",
          "expression": "value",
          "expressionTimeZone": "value",
          "period": "value",
          "startTime": "value"
        },
        "eventTrigger": {
          "channel": "value",
          "concurrent": 1,
          "eventType": "value",
          "failPolicy": "value",
          "readPolicy": "value"
        },
        "execTimeOutRetry": "value",
        "failPolicy": "value",
        "location": {
          "x": "value",
          "y": "value"
        },
        "maxExecutionTime": 1,
        "name": "value",
        "pollingInterval": 1,
        "preNodeName": [
          {}
        ],
        "properties": [
          {
            "name": "value",
            "value": "value"
          }
        ],
        "retryInterval": 1,
        "retryTimes": 1,
        "type": "value"
      }
    ],
    "params": [
      {
        "name": "value",
        "type": "value",
        "value": "value"
      }
    ],
    "processType": "value",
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
              "dependOnLastNPeriodValue": 1,
              "dependOnLastPeriod": true,
              "dependType": "value",
              "jobName": "value",
              "workSpace": "value",
              "workSpaceId": "value"
            }
          ],
          "sameWorkSpaceJobs": [
            {
              "dependOnLastNPeriodValue": 1,
              "dependOnLastPeriod": true,
              "dependType": "value",
              "jobName": "value",
              "workSpace": "value",
              "workSpaceId": "value"
            }
          ]
        },
        "dependPrePeriod": true,
        "endTime": "value",
        "expression": "value",
        "expressionTimeZone": "value",
        "intervalType": "value",
        "startTime": "value"
      },
      "event": {
        "channel": "value",
        "concurrent": 1,
        "eventType": "value",
        "failPolicy": "value",
        "readPolicy": "value"
      },
      "type": "value"
    },
    "singleNodeJobFlag": true,
    "singleNodeJobType": "value",
    "targetStatus": "value"
  },
  "path": {
    "job_name": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud DGC UpdateJob --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
