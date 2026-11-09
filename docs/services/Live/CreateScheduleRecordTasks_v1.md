# CreateScheduleRecordTasks

通过使用指定录制模板ID对应的配置创建一个在指定时间启动、结束的录制任务。

- 云服务：Live（Live）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/schedule/record/tasks`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud Live CreateScheduleRecordTasks/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Live CreateScheduleRecordTasks/v1 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "app": "string",
    "domain": "string",
    "end_time": 0,
    "start_time": 0,
    "stream": "string",
    "template_id": "string"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Live CreateScheduleRecordTasks/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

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
