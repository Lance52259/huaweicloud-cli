# ListFactoryJobs

查询作业列表清单，支持按作业类型、名称、ID、状态、标签、数据连接等条件筛选。

- 云服务：DataArtsStudio（DataArtsStudio）
- 接口版本：v1
- 请求方式：`GET /v2/{{project_id}}/factory/jobs`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace
    required    string    header    工作空间ID，获取方法请参见[实例ID和工作空间ID](dataartsstudio_02_0350.xml)。
  --connection_name
    optional    string    query    数据连接名称，按数据连接筛选作业。
  --job_id
    optional    string    query    作业ID，支持多个ID逗号分隔查询，最多50个ID，总长度不超过1000字符。
    每个ID必须为纯数字。
  --job_name
    optional    string    query    作业名称
  --job_type
    optional    string    query    作业类型:
     - REAL_TIME: 实时处理
     - BATCH: 批处理
  --limit
    optional    integer    query    分页参数：每页限定数量
  --match_all_tags
    optional    boolean    query    标签匹配模式：
     - false: 任一标签匹配即返回（OR模式）
     - true: 所有标签都匹配才返回（AND模式）
  --need_alarms
    optional    boolean    query    是否返回作业告警信息，默认为false。
  --offset
    optional    integer    query    分页参数：页数
  --sink_name
    optional    string    query    目的端数据连接名称，按目的端数据名称筛选作业。
  --sink_type
    optional    string    query    目的端数据连接类型，按目的端数据类型筛选作业。
  --source_name
    optional    string    query    源端数据连接名称，按源端数据名称筛选作业。
  --source_type
    optional    string    query    源端数据连接类型，按源端数据类型筛选作业。
  --status
    optional    string    query    作业状态，支持多个状态逗号分隔查询。
    批处理作业状态：
     - SCHEDULING: 调度中
     - STOPPED: 停止
     - PAUSED: 暂停
    实时作业状态：
     - STARTING: 启动中
     - NORMAL: 正常
     - EXCEPTION: 异常
     - STOPPING: 停止中
     - STOPPED: 停止
     - PAUSE: 暂停
     - ABNORMAL: 异常
  --tags
    optional    string    query    作业标签，多个标签逗号分隔。
```

## 请求示例

1. 执行 `hcloud DataArtsStudio ListFactoryJobs --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DataArtsStudio ListFactoryJobs --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "connection_name": "value",
    "job_id": "value",
    "job_name": "value",
    "job_type": "value",
    "limit": 1,
    "match_all_tags": true,
    "need_alarms": true,
    "offset": 1,
    "sink_name": "value",
    "sink_type": "value",
    "source_name": "value",
    "source_type": "value",
    "status": "value",
    "tags": "value"
  }
}
```

```bash
hcloud DataArtsStudio ListFactoryJobs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    作业总数。
  jobs.[N].name
    string    作业名称。
  jobs.[N].job_type
    string    作业类型：
    - BATCH: 批处理作业
    - REAL_TIME: 实时作业
  jobs.[N].status
    string    作业状态。
  jobs.[N].create_user
    string    作业创建者。
  jobs.[N].create_time
    integer    作业创建时间，13位时间戳。
  jobs.[N].start_time
    integer    作业开始时间，13位时间戳。
  jobs.[N].end_time
    integer    作业结束时间，13位时间戳。
  jobs.[N].last_instance_status
    string    上次实例运行状态。
  jobs.[N].last_instance_end_time
    integer    上次实例结束时间，13位时间戳。
  jobs.[N].owner
    string    作业负责人。
  jobs.[N].last_update_user
    string    最后更新人。
  jobs.[N].priority
    integer    作业优先级。
  jobs.[N].flink_job_info
    string    Flink作业信息。
  jobs.[N].path
    string    作业路径。
  jobs.[N].single_node_job_flag
    boolean    是否为单节点作业。
  jobs.[N].alarms.[N].alarmType
    string    告警类型。
  jobs.[N].alarms.[N].topicUrn
    string    消息通知主题URN。
  jobs.[N].last_update_time
    integer    最后更新时间，13位时间戳。
  jobs.[N].single_node_job_type
    string    单节点作业类型。
  jobs.[N].empty_running_job
    string    空跑作业标识。
  jobs.[N].next_plan_time
    string    下次计划执行时间。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "jobs": [
    {
      "alarms": [
        {
          "alarmType": "string",
          "topicUrn": "string"
        }
      ],
      "create_time": 0,
      "create_user": "string",
      "empty_running_job": "string",
      "end_time": 0,
      "flink_job_info": "string",
      "job_type": "string",
      "last_instance_end_time": 0,
      "last_instance_status": "string",
      "last_update_time": 0,
      "last_update_user": "string",
      "name": "string",
      "next_plan_time": "string",
      "owner": "string",
      "path": "string",
      "priority": 0,
      "single_node_job_flag": true,
      "single_node_job_type": "string",
      "start_time": 0,
      "status": "string"
    }
  ],
  "total": 0
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DLF.3051",
  "error_msg": "The request parameter is invalid."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
