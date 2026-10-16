# ShowJob

查询作业详情

- 云服务：DLF（DLF）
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
```

## 请求示例

```bash
hcloud DLF ShowJob --cli-profile=profileName --project_id=value --job_name=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  name
    string    -
  id
    integer    -
  nodes.[N].name
    string    -
  nodes.[N].nodeType
    string    节点的类型
  nodes.[N].location.x
    integer    -
  nodes.[N].location.y
    integer    -
  nodes.[N].preNodeNames
    string    本节点依赖的前一个节点名称
  nodes.[N].condition.[N].preNodeName
    string    -
  nodes.[N].condition.[N].expression
    string    -
  nodes.[N].nodeProperties
    string    节点的属性
  nodes.[N].pollingInterval
    integer    轮询节点执行结果时间间隔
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
    string    读取策略
  nodes.[N].cronTrigger.startTime
    string    -
  nodes.[N].cronTrigger.endTime
    string    -
  nodes.[N].cronTrigger.expression
    string    Cron表达式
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
  nodes.[N].cronTrigger.dependJobs.sameWorkSpaceJobs.[N].workSpace
    string    工作空间名
  nodes.[N].cronTrigger.dependJobs.otherWorkSpaceJobs.[N].dependOnLastPeriod
    boolean    是否依赖最近一个周期
  nodes.[N].cronTrigger.dependJobs.otherWorkSpaceJobs.[N].jobName
    string    作业名
  nodes.[N].cronTrigger.dependJobs.otherWorkSpaceJobs.[N].workSpace
    string    工作空间名
  schedule.scheType
    string    -
  schedule.cron.startTime
    string    -
  schedule.cron.endTime
    string    -
  schedule.cron.expression
    string    Cron表达式
  schedule.cron.dependPrePeriod
    boolean    是否依赖本作业上一个运行周期任务的执行结果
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
  schedule.cron.dependJobs.sameWorkSpaceJobs.[N].workSpace
    string    工作空间名
  schedule.cron.dependJobs.otherWorkSpaceJobs.[N].dependOnLastPeriod
    boolean    是否依赖最近一个周期
  schedule.cron.dependJobs.otherWorkSpaceJobs.[N].jobName
    string    作业名
  schedule.cron.dependJobs.otherWorkSpaceJobs.[N].workSpace
    string    工作空间名
  schedule.event.eventType
    string    事件类型
  schedule.event.channel
    string    DIS通道名称
  schedule.event.failPolicy
    string    执行失败处理策略
  schedule.event.concurrent
    integer    调度并发数
  schedule.event.readPolicy
    string    读取策略
  params.[N].name
    string    -
  params.[N].value
    string    -
  params.[N].paramType
    string    -
  directory
    string    -
  jobType
    string    -
  lastUpdateUser
    string    -
  basicConfig.owner
    string    作业责任人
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
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
