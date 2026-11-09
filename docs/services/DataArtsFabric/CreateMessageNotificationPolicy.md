# CreateMessageNotificationPolicy

创建消息通知策略

- 云服务：DataArtsFabric（DataArtsFabric）
- 接口版本：v1
- 请求方式：`POST /v1/workspaces/{{workspace_id}}/messages`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --workspace_id
    required    string    path    Workspace的ID
  --message_notification_policy_list.[N].message_type
    required    string    body    消息类型。job:任务执行结果。
  --message_notification_policy_list.[N].name_pattern
    required    string    body    名称样式，用来匹配消息类型中所有符合该样式的消息。比如，message_type设置为job，name_pattern设置为ray_job*，表示匹配到所有以"ray_job"开头的job发出的消息。
  --message_notification_policy_list.[N].notification_types.[N]
    required    array<string>    body    通知类型。SUCCESS:成功通知；FAILED：失败通知
  --message_notification_policy_list.[N].topic_urn
    required    string    body    消息通知主题。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DataArtsFabric CreateMessageNotificationPolicy --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DataArtsFabric CreateMessageNotificationPolicy --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "message_notification_policy_list": [
      {
        "message_type": "job",
        "name_pattern": "ray_job*",
        "notification_types": [
          {}
        ],
        "topic_urn": "smn:topic:xxxxxxx"
      }
    ]
  },
  "path": {
    "workspace_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DataArtsFabric CreateMessageNotificationPolicy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    id
  message_type
    string    消息类型。job:任务执行结果。
  name_pattern
    string    名称样式，用来匹配消息类型中所有符合该样式的消息。比如，message_type设置为job，name_pattern设置为ray_job*，表示匹配到所有以"ray_job"开头的job发出的消息。
  notification_types.[N]
    array<string>    通知类型。SUCCESS:成功通知；FAILED：失败通知
  topic_urn
    string    消息通知主题。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "id": "ray_job_123456789",
  "message_type": "job",
  "name_pattern": "ray_job*",
  "notification_types": "[SUCCESS,FAILED]",
  "topic_urn": "smn:topic:xxxxxxx"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "common.01000001",
  "error_msg": "failed to read http request, please check your input, code: 400, reason: Type mismatch., cause: TypeMismatchException"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "APIG.1002",
  "error_msg": "Incorrect token or token resolution failed"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error": {
    "code": "403",
    "message": "X-Auth-Token is invalid in the request",
    "title": "Forbidden"
  },
  "error_code": 403,
  "error_msg": "X-Auth-Token is invalid in the request",
  "title": "Forbidden"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "common.01000001",
  "error_msg": "response status exception, code: 404"
}
```
### 错误响应示例（HTTP 408）

```json
{
  "error_code": "common.00000408",
  "error_msg": "timeout exception occurred"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "common.00000500",
  "error_msg": "internal error"
}
```

## 常见错误码

该云服务暂无内置错误码数据。
