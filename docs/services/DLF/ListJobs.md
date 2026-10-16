# ListJobs

查询作业列表

- 云服务：DLF（DLF）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/jobs`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace
    optional    string    header    工作空间id
```

## 请求示例

```bash
hcloud DLF ListJobs --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    -
  jobs.[N].name
    string    -
  jobs.[N].id
    integer    -
  jobs.[N].nodes.[N].name
    string    -
  jobs.[N].nodes.[N].nodeType
    string    节点的类型
  jobs.[N].nodes.[N].location.x
    integer    -
  jobs.[N].nodes.[N].location.y
    integer    -
  jobs.[N].nodes.[N].preNodeNames
    string    本节点依赖的前一个节点名称
  jobs.[N].nodes.[N].condition.[N].preNodeName
    string    -
  jobs.[N].nodes.[N].condition.[N].expression
    string    -
  jobs.[N].nodes.[N].nodeProperties
    string    节点的属性
  jobs.[N].nodes.[N].pollingInterval
    integer    轮询节点执行结果时间间隔
  jobs.[N].nodes.[N].maxExecutionTime
    integer    节点最大执行时间
  jobs.[N].nodes.[N].retryTimes
    integer    节点失败重试次数
  jobs.[N].nodes.[N].retryInterval
    integer    失败重试时间间隔
  jobs.[N].nodes.[N].failPolicy
    string    作业失败策略
  jobs.[N].nodes.[N].eventTrigger.eventType
    string    事件类型
  jobs.[N].nodes.[N].eventTrigger.channel
    string    DIS通道名称
  jobs.[N].nodes.[N].eventTrigger.failPolicy
    string    执行失败处理策略
  jobs.[N].nodes.[N].eventTrigger.concurrent
    integer    调度并发数
  jobs.[N].nodes.[N].eventTrigger.readPolicy
    string    读取策略
  jobs.[N].nodes.[N].cronTrigger.startTime
    string    -
  jobs.[N].nodes.[N].cronTrigger.endTime
    string    -
  jobs.[N].nodes.[N].cronTrigger.expression
    string    Cron表达式
  jobs.[N].nodes.[N].cronTrigger.dependPrePeriod
    boolean    是否依赖本作业上一个运行周期任务的执行结果
  jobs.[N].nodes.[N].cronTrigger.dependJobs.jobs.[N]
    array<string>    依赖的作业名称列表，必须依赖已存在的作业.
  jobs.[N].nodes.[N].cronTrigger.dependJobs.dependPeriod
    string    依赖周期
  jobs.[N].nodes.[N].cronTrigger.dependJobs.dependFailPolicy
    string    依赖作业任务执行失败处理策略
  jobs.[N].nodes.[N].cronTrigger.dependJobs.sameWorkSpaceJobs.[N].dependOnLastPeriod
    boolean    是否依赖最近一个周期
  jobs.[N].nodes.[N].cronTrigger.dependJobs.sameWorkSpaceJobs.[N].jobName
    string    作业名
  jobs.[N].nodes.[N].cronTrigger.dependJobs.sameWorkSpaceJobs.[N].workSpace
    string    工作空间名
  jobs.[N].nodes.[N].cronTrigger.dependJobs.otherWorkSpaceJobs.[N].dependOnLastPeriod
    boolean    是否依赖最近一个周期
  jobs.[N].nodes.[N].cronTrigger.dependJobs.otherWorkSpaceJobs.[N].jobName
    string    作业名
  jobs.[N].nodes.[N].cronTrigger.dependJobs.otherWorkSpaceJobs.[N].workSpace
    string    工作空间名
  jobs.[N].schedule.scheType
    string    -
  jobs.[N].schedule.cron.startTime
    string    -
  jobs.[N].schedule.cron.endTime
    string    -
  jobs.[N].schedule.cron.expression
    string    Cron表达式
  jobs.[N].schedule.cron.dependPrePeriod
    boolean    是否依赖本作业上一个运行周期任务的执行结果
  jobs.[N].schedule.cron.dependJobs.jobs.[N]
    array<string>    依赖的作业名称列表，必须依赖已存在的作业.
  jobs.[N].schedule.cron.dependJobs.dependPeriod
    string    依赖周期
  jobs.[N].schedule.cron.dependJobs.dependFailPolicy
    string    依赖作业任务执行失败处理策略
  jobs.[N].schedule.cron.dependJobs.sameWorkSpaceJobs.[N].dependOnLastPeriod
    boolean    是否依赖最近一个周期
  jobs.[N].schedule.cron.dependJobs.sameWorkSpaceJobs.[N].jobName
    string    作业名
  jobs.[N].schedule.cron.dependJobs.sameWorkSpaceJobs.[N].workSpace
    string    工作空间名
  jobs.[N].schedule.cron.dependJobs.otherWorkSpaceJobs.[N].dependOnLastPeriod
    boolean    是否依赖最近一个周期
  jobs.[N].schedule.cron.dependJobs.otherWorkSpaceJobs.[N].jobName
    string    作业名
  jobs.[N].schedule.cron.dependJobs.otherWorkSpaceJobs.[N].workSpace
    string    工作空间名
  jobs.[N].schedule.event.eventType
    string    事件类型
  jobs.[N].schedule.event.channel
    string    DIS通道名称
  jobs.[N].schedule.event.failPolicy
    string    执行失败处理策略
  jobs.[N].schedule.event.concurrent
    integer    调度并发数
  jobs.[N].schedule.event.readPolicy
    string    读取策略
  jobs.[N].params.[N].name
    string    -
  jobs.[N].params.[N].value
    string    -
  jobs.[N].params.[N].paramType
    string    -
  jobs.[N].directory
    string    -
  jobs.[N].jobType
    string    -
  jobs.[N].lastUpdateUser
    string    -
  jobs.[N].basicConfig.owner
    string    作业责任人
  jobs.[N].basicConfig.priority
    integer    执行优先级
  jobs.[N].basicConfig.taskPriority
    integer    作业优先级，取值范围[0, 2]，默认值是0。0代表高优先级，1代表中优先级，2代表低优先级。
  jobs.[N].basicConfig.executeUser
    string    作业执行用户
  jobs.[N].basicConfig.instanceTimeout
    integer    实例超时时间
  jobs.[N].basicConfig.customFields
    object    用户自定义属性字段
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
