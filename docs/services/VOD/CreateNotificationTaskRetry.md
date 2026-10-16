# CreateNotificationTaskRetry

斗鱼场景回调消息重试


- 云服务：VOD（VOD）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/asset/customization/task/notification`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --end_time
    optional    string    body    重发回调消息的结束时间，UTC时间，格式YYYYMMSSHHMISS<br/>
  --notification_status
    optional    string    body    重发回调消息的任务状态<br/>
  --start_time
    optional    string    body    重发回调消息的起始时间，UTC时间，格式YYYYMMSSHHMISS<br/>
  --task_id.[N]
    optional    array<string>    body    重发回调消息的任务id.<br/>
  --task_type
    optional    string    body    重发回调消息的任务类型<br/>
```

## 请求示例

1. 执行 `hcloud VOD CreateNotificationTaskRetry --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud VOD CreateNotificationTaskRetry --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "end_time": "value",
    "notification_status": "value",
    "start_time": "value",
    "task_id": [
      {}
    ],
    "task_type": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud VOD CreateNotificationTaskRetry --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  retry_result_array.[N].task_id
    string    任务ID<br/>
  retry_result_array.[N].status
    string    重试状态<br/>
  total
    integer    -
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "retry_result_array": [
    {
      "status": "FAILED",
      "task_id": "string"
    }
  ],
  "total": 0
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
