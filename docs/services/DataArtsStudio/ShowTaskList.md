# ShowTaskList

查询采集任务列表

- 云服务：DataArtsStudio（DataArtsStudio）
- 接口版本：v1
- 请求方式：`POST /v3/{{project_id}}/metadata/tasks/search`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace
    required    string    header    DataArts Studio工作空间ID
  --bucket_name
    optional    string    body    桶名
  --data_connection_id
    optional    string    body    数据连接id
  --data_source_type
    optional    string    body    数据源类型
  --directory_id
    optional    string    body    目录id
  --end_time
    optional    string    body    结束时间
  --limit
    optional    integer    body    分页参数limit，默认值：10
  --name
    optional    string    body    任务名
  --offset
    optional    integer    body    分页参数offset，默认值：0
  --start_time
    optional    string    body    开始时间
  --user_name
    optional    string    body    创建人
```

## 请求示例

1. 执行 `hcloud DataArtsStudio ShowTaskList --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DataArtsStudio ShowTaskList --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "bucket_name": "value",
    "data_connection_id": "value",
    "data_source_type": "value",
    "directory_id": "value",
    "end_time": "value",
    "limit": 1,
    "name": "value",
    "offset": 1,
    "start_time": "value",
    "user_name": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud DataArtsStudio ShowTaskList --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    查询采集任务数量
  total_records
    integer    同一projectId下已创建采集任务数量
  max_records
    integer    同一projectId下允许创建采集任务数量
  resources.[N].id
    string    任务id
  resources.[N].name
    string    任务名称
  resources.[N].description
    string    任务描述
  resources.[N].user_id
    string    用户id
  resources.[N].create_time
    string    创建时间
  resources.[N].project_id
    string    产品id
  resources.[N].dir_id
    string    目录id
  resources.[N].schedule_config.cron_expression
    string    表达式
  resources.[N].schedule_config.end_time
    string    结束时间
  resources.[N].schedule_config.max_time_out
    integer    最大超时时间
  resources.[N].schedule_config.interval
    string    间隔
  resources.[N].schedule_config.schedule_type
    string    调度类型
  resources.[N].schedule_config.start_time
    string    开始时间
  resources.[N].schedule_config.job_id
    integer    工作id
  resources.[N].schedule_config.enabled
    integer    启用
  resources.[N].parameter_config.[N].description
    string    描述
  resources.[N].parameter_config.[N].type
    string    类型
  resources.[N].parameter_config.[N].task_id
    string    任务id
  resources.[N].update_time
    string    修改时间
  resources.[N].user_name
    string    用户名
  resources.[N].path
    string    路径
  resources.[N].last_run_time
    string    最后一次执行时间
  resources.[N].start_time
    string    开始时间
  resources.[N].end_time
    string    结束时间
  resources.[N].next_run_time
    string    下一次执行时间
  resources.[N].duty_person
    string    责任人
  resources.[N].update_type
    string    修改类型
  resources.[N].data_source_type
    string    数据来源类型
  resources.[N].task_config
    object    任务信息Map<String, Object>
  resources.[N].data_source_workspace_id
    string    数据来源工作空间id
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 1,
  "max_records": 100,
  "resources": [
    {
      "create_time": "1663722819809",
      "data_source_type": "HIVE",
      "data_source_workspace_id": null,
      "description": null,
      "dir_id": "0",
      "duty_person": "user_demo",
      "end_time": "0",
      "id": "8a948047835b945101835d9b90e1010f",
      "last_run_time": "1663723446000",
      "name": "hive921",
      "next_run_time": "0",
      "parameter_config": [],
      "path": null,
      "project_id": null,
      "schedule_config": [
        {
          "cron_expression": null,
          "enabled": 4,
          "end_time": null,
          "interval": null,
          "job_id": 262070,
          "max_time_out": 60,
          "schedule_type": "RUN_ONCE",
          "start_time": null
        }
      ],
      "start_time": "0",
      "task_config": [],
      "update_time": "1663722819809",
      "update_type": null,
      "user_id": "0833a573fe80d5401f6dc010a775569a",
      "user_name": "user_demo"
    }
  ],
  "total_records": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
