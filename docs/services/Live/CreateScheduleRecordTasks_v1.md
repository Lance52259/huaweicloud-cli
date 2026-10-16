# CreateScheduleRecordTasks

通过使用指定录制模板ID对应的配置创建一个在指定时间启动、结束的录制任务。

- 云服务：Live（Live）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/schedule/record/tasks`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --app
    required    string    body    应用名称
  --domain
    required    string    body    推流域名
  --end_time
    required    integer    body    录制任务结束时间，Unix时间戳。设置时间必须大于StartTime及当前时间，且小于当前时间+7天。
  --stream
    required    string    body    流名称
  --template_id
    required    string    body    录制模板ID，对应模板必须存在否则会启动失败。
  --start_time
    optional    integer    body    录制任务开始时间，Unix时间戳。如果不填表示立即启动录制。EndTime - StartTime不能超过24小时。
```

## 请求示例

1. 执行 `hcloud Live CreateScheduleRecordTasks/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Live CreateScheduleRecordTasks/v1 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "app": "value",
    "domain": "value",
    "end_time": 1,
    "start_time": 1,
    "stream": "value",
    "template_id": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud Live CreateScheduleRecordTasks/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 201）字段：

```text
  task_id
    string    创建成功的任务ID
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "task_id": "42810594c2fc9xxxx36b7784c76a06e8"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "LIVE.100011001",
  "error_msg": "Request Illegal"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
