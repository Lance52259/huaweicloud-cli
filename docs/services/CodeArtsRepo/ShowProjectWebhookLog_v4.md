# ShowProjectWebhookLog

获取项目下指定Webhook的指定日志详情

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v4
- 请求方式：`GET /v4/projects/{{project_id}}/hooks/{{hook_id}}/logs/{{log_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --hook_id
    required    integer    path    **参数解释：**
     Webhook id。
  --log_id
    required    integer    path    **参数解释：**
     Webhook 日志id。
```

## 请求示例

```bash
hcloud CodeArtsRepo ShowProjectWebhookLog/v4 --cli-profile=profileName --project_id=value --hook_id=1 --log_id=1
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "created_at": "2025-05-23T14:54:37.78+08:00",
  "execution_duration": 0.01,
  "id": 664135687,
  "request_data": {
    "object_kind": "push"
  },
  "request_headers": {
    "Content-Type": "application/json"
  },
  "response_body": "{\"result\": \"success\"}",
  "response_headers": {
    "Content-Length": 0
  },
  "response_status": "200",
  "trigger": "push_hooks",
  "updated_at": "2025-05-23T14:54:37.78+08:00",
  "url": "http://demo.com",
  "uuid": "161f36e5-fe6c-428d-9c17-1ce833f810e6",
  "web_hook_id": 990085
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "DEV.00000003",
  "error_msg": "认证信息过期"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "CH.004403",
  "error_msg": "您没有操作权限，请升级权限后重试。"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
