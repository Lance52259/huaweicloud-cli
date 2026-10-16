# ListMonitorInfos

查询所有任务的监控信息

- 云服务：ROMA（ROMA）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/fdi/instances/{{instance_id}}/task-monitors`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID
  --execute_status
    optional    string    query    需要搜索任务的执行状态, 只允许如下枚举值：UNSTARTED-未启动, WAITING-等待执行,RUNNING-执行中, SUCCESS-执行成功, CANCELLED-任务取消, ERROR-执行异常</br> 非必填参数，如果为空，搜索所有任务
  --limit
    optional    integer    query    每页显示条目数量，最大数量999，超过999后只返回999
  --offset
    optional    integer    query    偏移量，表示从此偏移量开始查询， offset大于等于1
  --task_name
    optional    string    query    需要搜索的任务名称，支持模糊搜索，大小写敏感，非必填参数，如果为空，搜索所有任务
```

## 请求示例

1. 执行 `hcloud ROMA ListMonitorInfos --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ROMA ListMonitorInfos --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "execute_status": "value",
    "limit": 1,
    "offset": 1,
    "task_name": "value"
  }
}
```

```bash
hcloud ROMA ListMonitorInfos --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    总数
  size
    integer    当前页监控信息数量
  entities.[N].task_id
    string    任务ID
  entities.[N].task_name
    string    任务名称
  entities.[N].task_type
    string    任务类型, 只允许两种类型:TIMING-定时任务, REALTIME-实时任务
  entities.[N].status
    integer    任务状态, 只允许两种类型:0-停止, 1-运行中
  entities.[N].last_execute_time
    integer    任务最近一次执行时间，格式timestamp(ms)，使用UTC时区
  entities.[N].use_quartz_cron
    boolean    任务是否使用Quartz表达式，只有定时任务才有该属性
  entities.[N].cron
    string    CRON表达式，只有定时任务且use_quartz_cron为true时才有该属性
  entities.[N].period
    string    调度周期的单位，如天，小时等，只有定时任务且use_quartz_cron为false时才有该属性，当前仅允许如下类型：MIN-分钟, HOUR-小时, DAY-天, WEEK-周, MON-月
  entities.[N].dispatch_interval
    integer    调度周期，和period字段一起可以确定每隔多长时间调度一次，只有定时任务且use_quartz_cron为false时才有该属性
  entities.[N].position
    string    标识最近一次任务执行到哪一个阶段，允许如下值：ADAPTER-任务处于初始化阶段, READER-任务正在执行Reader读操作, WRITER-任务正在执行Writer写操作
  entities.[N].execute_status
    string    任务最近一次执行状态，允许如下值：UNSTARTED-未启动, WAITING-等待调度中, RUNNING-执行中, SUCCESS-执行成功, CANCELLED-任务取消, ERROR-执行异常
  entities.[N].source_app_id
    string    任务源端数据源所属应用ID
  entities.[N].source_app_name
    string    任务源端数据源所属应用名称
  entities.[N].source_instance_id
    string    任务源端数据源所属实例ID
  entities.[N].target_app_id
    string    任务目标端数据源所属应用ID
  entities.[N].target_app_name
    string    任务目标端数据源所属应用名称
  entities.[N].target_instance_id
    string    任务目标端数据源所属实例ID
  entities.[N].ext_type
    string    任务扩展类型，当前如果是CDC组合任务，该字段为CDC，否则为null
  entities.[N].enterprise_project_id
    string    任务所属企业项目ID，默认为0
  entities.[N].task_tag
    string    任务标签
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
