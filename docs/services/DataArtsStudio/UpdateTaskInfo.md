# UpdateTaskInfo

编辑采集任务

- 云服务：DataArtsStudio（DataArtsStudio）
- 接口版本：v1
- 请求方式：`PUT /v3/{{project_id}}/metadata/tasks/{{task_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace
    required    string    header    DataArts Studio工作空间ID
  --task_id
    required    string    path    任务id
  --data_source_type
    required    string    body    数据来源类型
  --dir_id
    required    string    body    目录id
  --name
    required    string    body    任务名称
  --task_config
    required    object    body    任务信息Map<String, Object>
  --user_id
    required    string    body    用户id
  --create_time
    optional    string    body    创建时间
  --data_source_workspace_id
    optional    string    body    数据来源工作空间id
  --description
    optional    string    body    任务描述
  --duty_person
    optional    string    body    责任人
  --end_time
    optional    string    body    结束时间
  --id
    optional    string    body    任务id
  --last_run_time
    optional    string    body    最后一次执行时间
  --next_run_time
    optional    string    body    下一次执行时间
  --parameter_config.[N].description
    optional    string    body    描述
  --parameter_config.[N].task_id
    optional    string    body    任务id
  --parameter_config.[N].type
    optional    string    body    类型
  --path
    optional    string    body    路径
  --project_id
    optional    string    body    产品id
  --schedule_config.cron_expression
    optional    string    body    表达式
  --schedule_config.enabled
    optional    integer    body    启用
  --schedule_config.end_time
    optional    string    body    结束时间
  --schedule_config.interval
    optional    string    body    间隔
  --schedule_config.job_id
    optional    integer    body    工作id
  --schedule_config.max_time_out
    optional    integer    body    最大超时时间
  --schedule_config.schedule_type
    optional    string    body    调度类型
  --schedule_config.start_time
    optional    string    body    开始时间
  --start_time
    optional    string    body    开始时间
  --update_time
    optional    string    body    修改时间
  --update_type
    optional    string    body    修改类型
  --user_name
    optional    string    body    用户名
```

## 请求示例

1. 执行 `hcloud DataArtsStudio UpdateTaskInfo --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DataArtsStudio UpdateTaskInfo --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "create_time": "value",
    "data_source_type": "value",
    "data_source_workspace_id": "value",
    "description": "value",
    "dir_id": "value",
    "duty_person": "value",
    "end_time": "value",
    "id": "value",
    "last_run_time": "value",
    "name": "value",
    "next_run_time": "value",
    "parameter_config": [
      {
        "description": "value",
        "task_id": "value",
        "type": "value"
      }
    ],
    "path": "value",
    "project_id": "value",
    "schedule_config": {
      "cron_expression": "value",
      "enabled": 1,
      "end_time": "value",
      "interval": "value",
      "job_id": 1,
      "max_time_out": 1,
      "schedule_type": "value",
      "start_time": "value"
    },
    "start_time": "value",
    "task_config": "value",
    "update_time": "value",
    "update_type": "value",
    "user_id": "value",
    "user_name": "value"
  },
  "path": {
    "project_id": "value",
    "task_id": "value"
  }
}
```

```bash
hcloud DataArtsStudio UpdateTaskInfo --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
