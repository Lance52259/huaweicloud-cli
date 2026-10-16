# ShowJob

查询作业详情

- 云服务：DGC（DGC）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/jobs/{{job_name}}`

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
  --dependencies
    optional    boolean    query    返回下游依赖当前作业的作业，只返回第一层。
  --getJobSubmitVersion
    optional    boolean    query    该字段仅在version未设置时生效，true：作业最新提交版本，false：开发态作业（即最新保存版本）。
  --version
    optional    integer    query    作业版本号，若传入版本号，则查询指定提交版本号的作业。
```

## 请求示例

1. 执行 `hcloud DGC ShowJob --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DGC ShowJob --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "job_name": "value",
    "project_id": "value"
  },
  "query": {
    "dependencies": true,
    "getJobSubmitVersion": true,
    "version": 1
  }
}
```

```bash
hcloud DGC ShowJob --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  name
    string    作业名称
  nodes.[N].name
    string    节点名称，只能包含六种字符：英文字母、数字、中文、中划线、下划线和点号，且长度小于等于128个字符。同一个作业中节点名称不能重复。
  nodes.[N].type
    string    节点的类型
  nodes.[N].location.x
    string    节点在作业画布上的横轴位置
  nodes.[N].location.y
    string    节点在作业画布上的纵轴位置
  nodes.[N].preNodeName.[N]
    array<string>    本本节点依赖的前面的节点名称列表
  nodes.[N].conditions.[N].preNodeName
    string    本节点依赖的前一个节点名称
  nodes.[N].conditions.[N].expression
    string    EL表达式，如果EL表达式的计算结果为true，则触发执行本节点
  nodes.[N].properties.[N].name
    string    属性名称
  nodes.[N].properties.[N].value
    string    属性值
  nodes.[N].pollingInterval
    integer    轮询节点执行结果时间间隔
  nodes.[N].execTimeOutRetry
    string    节点是否超时重试
  nodes.[N].maxExecutionTime
    integer    节点最大执行时间
  nodes.[N].retryTimes
    integer    节点失败重试次数
  nodes.[N].retryInterval
    integer    失败重试时间间隔
  nodes.[N].failPolicy
    string    作业失败策略
  nodes.[N].eventTrigger.eventType
    string    事件类型
  nodes.[N].eventTrigger.channel
    string    DIS通道名称
  nodes.[N].eventTrigger.failPolicy
    string    执行失败处理策略
  nodes.[N].eventTrigger.concurrent
    integer    调度并发数
  nodes.[N].eventTrigger.readPolicy
    string    读取策略，LAST ：从上次位置读取，NEW- 从最新位置读取，默认为LAST
  nodes.[N].cronTrigger.startTime
    string    调度开始时间，采用ISO 8601时间表示方法，格式为yyyy-MM-dd'T'HH:mm:ssZ，例如2018-10-22T23:59:59+08表示的时间为2018年10月22日23时59分59秒，在正8区，即北京时区。
  nodes.[N].cronTrigger.endTime
    string    调度结束时间，采用ISO 8601时间表示方法，格式为yyyy-MM-dd'T'HH:mm:ssZ，例如2018-10-22T23:59:59+08表示的时间为2018年10月22日23时59分59秒，在正8区，即北京时区。如果结束时间不配置，作业会按照调度周期一直执行下去。
  nodes.[N].cronTrigger.expression
    string    Cron表达式
  nodes.[N].cronTrigger.expressionTimeZone
    string    时区
  nodes.[N].cronTrigger.period
    string    用于描述运行的间隔时间，格式为时间+时间单位。需要与expression中的表达式对应
  nodes.[N].cronTrigger.dependPrePeriod
    boolean    是否依赖本作业上一个运行周期任务的执行结果
  nodes.[N].cronTrigger.dependJobs.jobs.[N]
    array<string>    依赖的作业名称列表，必须依赖已存在的作业.
  nodes.[N].cronTrigger.dependJobs.dependPeriod
    string    依赖周期
  nodes.[N].cronTrigger.dependJobs.dependFailPolicy
    string    依赖作业任务执行失败处理策略
  nodes.[N].cronTrigger.dependJobs.sameWorkSpaceJobs.[N].dependOnLastPeriod
    boolean    是否依赖最近一个周期
  nodes.[N].cronTrigger.dependJobs.sameWorkSpaceJobs.[N].jobName
    string    作业名
  nodes.[N].cronTrigger.dependJobs.sameWorkSpaceJobs.[N].workSpaceId
    string    工作空间名ID
  nodes.[N].cronTrigger.dependJobs.sameWorkSpaceJobs.[N].workSpace
    string    工作空间名
  nodes.[N].cronTrigger.dependJobs.sameWorkSpaceJobs.[N].dependType
    string    依赖的规则
  nodes.[N].cronTrigger.dependJobs.sameWorkSpaceJobs.[N].dependOnLastNPeriodValue
    integer    依赖上N个周期
  nodes.[N].cronTrigger.dependJobs.otherWorkSpaceJobs.[N].dependOnLastPeriod
    boolean    是否依赖最近一个周期
  nodes.[N].cronTrigger.dependJobs.otherWorkSpaceJobs.[N].jobName
    string    作业名
  nodes.[N].cronTrigger.dependJobs.otherWorkSpaceJobs.[N].workSpaceId
    string    工作空间名ID
  nodes.[N].cronTrigger.dependJobs.otherWorkSpaceJobs.[N].workSpace
    string    工作空间名
  nodes.[N].cronTrigger.dependJobs.otherWorkSpaceJobs.[N].dependType
    string    依赖的规则
  nodes.[N].cronTrigger.dependJobs.otherWorkSpaceJobs.[N].dependOnLastNPeriodValue
    integer    依赖上N个周期
  nodes.[N].cronTrigger.concurrent
    integer    并发调用数
  schedule.type
    string    调度类型
    - EXECUTE_ONCE: 作业立即运行，只运行一次。
    - CRON: 作业按指定频率周期执行。
    - EVENT:  根据事件触发执行。
  schedule.cron.startTime
    string    调度开始时间，采用ISO 8601时间表示方法，格式为yyyy-MM-dd'T'HH:mm:ssZ，例如2018-10-22T23:59:59+08表示的时间为2018年10月22日23时59分59秒，在正8区，即北京时区
  schedule.cron.endTime
    string    调度结束时间，采用ISO 8601时间表示方法，格式为yyyy-MM-dd'T'HH:mm:ssZ，例如2018-10-22T23:59:59+08表示的时间为2018年10月22日23时59分59秒，在正8区，即北京时区。如果结束时间不配置，作业会按照调度周期一直执行下去
  schedule.cron.expression
    string    Cron表达式，格式为"<秒> <分> <时> <天> <月> <星期>"
  schedule.cron.expressionTimeZone
    string    Cron表达式对应的时区信息，例如GMT+8
  schedule.cron.dependPrePeriod
    boolean    是否依赖本作业上一个运行周期任务的执行结果
  schedule.cron.intervalType
    string    调度间隔类型：
    - minutes：分钟
    - hours：小时
    - days：天
    - weeks： 周
    - months：月
    - seasons： 季
    - years：年
  schedule.cron.dependJobs.jobs.[N]
    array<string>    依赖的作业名称列表，必须依赖已存在的作业.
  schedule.cron.dependJobs.dependPeriod
    string    依赖周期
  schedule.cron.dependJobs.dependFailPolicy
    string    依赖作业任务执行失败处理策略
  schedule.cron.dependJobs.sameWorkSpaceJobs.[N].dependOnLastPeriod
    boolean    是否依赖最近一个周期
  schedule.cron.dependJobs.sameWorkSpaceJobs.[N].jobName
    string    作业名
  schedule.cron.dependJobs.sameWorkSpaceJobs.[N].workSpaceId
    string    工作空间名ID
  schedule.cron.dependJobs.sameWorkSpaceJobs.[N].workSpace
    string    工作空间名
  schedule.cron.dependJobs.sameWorkSpaceJobs.[N].dependType
    string    依赖的规则
  schedule.cron.dependJobs.sameWorkSpaceJobs.[N].dependOnLastNPeriodValue
    integer    依赖上N个周期
  schedule.cron.dependJobs.otherWorkSpaceJobs.[N].dependOnLastPeriod
    boolean    是否依赖最近一个周期
  schedule.cron.dependJobs.otherWorkSpaceJobs.[N].jobName
    string    作业名
  schedule.cron.dependJobs.otherWorkSpaceJobs.[N].workSpaceId
    string    工作空间名ID
  schedule.cron.dependJobs.otherWorkSpaceJobs.[N].workSpace
    string    工作空间名
  schedule.cron.dependJobs.otherWorkSpaceJobs.[N].dependType
    string    依赖的规则
  schedule.cron.dependJobs.otherWorkSpaceJobs.[N].dependOnLastNPeriodValue
    integer    依赖上N个周期
  schedule.event.eventType
    string    事件类型
  schedule.event.channel
    string    DIS通道名称
  schedule.event.failPolicy
    string    执行失败处理策略
  schedule.event.concurrent
    integer    调度并发数
  schedule.event.readPolicy
    string    读取策略，LAST ：从上次位置读取，NEW- 从最新位置读取，默认为LAST
  params.[N].name
    string    参数名称，只能包含英文字母、数字、中划线和下划线。
  params.[N].value
    string    参数值
  params.[N].type
    string    参数类型
  directory
    string    作业在目录树上的路径。创建作业时如果路径目录不存在，会自动创建目录，如/dir/a/，默认在根目录/。
  downstreamJobs.[N].workSpace
    string    下游作业的工作空间名称
  downstreamJobs.[N].jobName
    string    下游作业名称
  downstreamJobs.[N].jobId
    integer    下游作业ID
  processType
    string    作业类型，REAL_TIME： 实时处理，BATCH：批处理
  id
    integer    作业Id, 用户查询作业时使用。
  createTime
    integer    作业创建时间.
  singleNodeJobFlag
    boolean    是否选择单任务，默认为false
  singleNodeJobType
    string    单任务类型
  lastUpdateUser
    string    作业最后修改人
  logPath
    string    作业运行日志存放的OBS路径。
  basicConfig.owner
    string    作业责任人
  basicConfig.agency
    string    作业委托的名称
  basicConfig.isIgnoreWaiting
    integer    实例超时是否忽略等待时间, 取值范围为0和1, 0：表示实例超时不忽略等待时间1：表示实例超时忽略等待时间
  basicConfig.priority
    integer    执行优先级
  basicConfig.taskPriority
    integer    作业优先级，取值范围[0, 2]，默认值是0。0代表高优先级，1代表中优先级，2代表低优先级。
  basicConfig.executeUser
    string    作业执行用户
  basicConfig.instanceTimeout
    integer    实例超时时间
  basicConfig.customFields
    object    用户自定义属性字段
  basicConfig.tags.[N]
    array<string>    作业标签列表
  description
    string    作业描述信息
  cleanOverdueDays
    integer    设置作业的最大超时时间。
  cleanWaitingJob
    string    清除等待的作业。
  emptyRunningJob
    string    是否空跑。
  version
    string    作业版本信息。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
