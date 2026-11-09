# CreateTask

创建采集任务

- 云服务：DataArtsStudio（DataArtsStudio）
- 接口版本：v1
- 请求方式：`POST /v3/{{project_id}}/metadata/tasks/create`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace
    required    string    header    DataArts Studio工作空间ID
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

1. **获取操作参数JSON骨架**

执行 `hcloud DataArtsStudio CreateTask --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DataArtsStudio CreateTask --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "create_time": "string",
    "data_source_type": "string",
    "data_source_workspace_id": "string",
    "description": "string",
    "dir_id": "string",
    "duty_person": "string",
    "end_time": "string",
    "id": "string",
    "last_run_time": "string",
    "name": "string",
    "next_run_time": "string",
    "parameter_config": [
      {
        "description": "string",
        "task_id": "string",
        "type": "string"
      }
    ],
    "path": "string",
    "project_id": "string",
    "schedule_config": {
      "cron_expression": "string",
      "enabled": 0,
      "end_time": "string",
      "interval": "string",
      "job_id": 0,
      "max_time_out": 0,
      "schedule_type": "string",
      "start_time": "string"
    },
    "start_time": "string",
    "task_config": {},
    "update_time": "string",
    "update_type": "string",
    "user_id": "string",
    "user_name": "string"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DataArtsStudio CreateTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  task_id
    string    任务id
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "task_id": "8a9480ed8353e491018354b87f63009e"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
