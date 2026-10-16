# ShowTaskInfo

查询采集任务详情

- 云服务：DataArtsStudio（DataArtsStudio）
- 接口版本：v1
- 请求方式：`GET /v3/{{project_id}}/metadata/tasks/{{task_id}}`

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
```

## 请求示例

```bash
hcloud DataArtsStudio ShowTaskInfo --cli-profile=profileName --project_id=value --workspace=value --task_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    任务id
  name
    string    任务名称
  description
    string    任务描述
  user_id
    string    用户id
  create_time
    string    创建时间
  project_id
    string    产品id
  dir_id
    string    目录id
  schedule_config.cron_expression
    string    表达式
  schedule_config.end_time
    string    结束时间
  schedule_config.max_time_out
    integer    最大超时时间
  schedule_config.interval
    string    间隔
  schedule_config.schedule_type
    string    调度类型
  schedule_config.start_time
    string    开始时间
  schedule_config.job_id
    integer    工作id
  schedule_config.enabled
    integer    启用
  parameter_config.[N].description
    string    描述
  parameter_config.[N].type
    string    类型
  parameter_config.[N].task_id
    string    任务id
  update_time
    string    修改时间
  user_name
    string    用户名
  path
    string    路径
  last_run_time
    string    最后一次执行时间
  start_time
    string    开始时间
  end_time
    string    结束时间
  next_run_time
    string    下一次执行时间
  duty_person
    string    责任人
  update_type
    string    修改类型
  data_source_type
    string    数据来源类型
  task_config
    object    任务信息Map<String, Object>
  data_source_workspace_id
    string    数据来源工作空间id
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "create_time": "1663573720930",
  "data_source_type": "HIVE",
  "data_source_workspace_id": null,
  "description": "",
  "dir_id": "0",
  "duty_person": "user_demo",
  "end_time": "0",
  "id": "8a9480ed8353e491018354b87f63009e",
  "last_run_time": "1663574072000",
  "name": "采集验证一汽大众需求",
  "next_run_time": "0",
  "parameter_config": [],
  "path": "",
  "project_id": null,
  "schedule_config": [
    {
      "cron_expression": null,
      "enabled": 4,
      "end_time": null,
      "interval": null,
      "job_id": 261593,
      "max_time_out": 60,
      "schedule_type": "RUN_ONCE",
      "start_time": null
    }
  ],
  "start_time": "0",
  "task_config": [],
  "update_time": "1663573720930",
  "update_type": null,
  "user_id": "0833a573fe80d5401f6dc010a775569a",
  "user_name": "user_demo"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
