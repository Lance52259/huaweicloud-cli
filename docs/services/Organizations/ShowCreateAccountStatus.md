# ShowCreateAccountStatus

检索创建账号的异步请求的当前状态。此操作只能由组织的管理账号或作为服务委托管理员的成员账号调用。

- 云服务：Organizations（Organizations）
- 接口版本：v1
- 请求方式：`GET /v1/organizations/create-account-status/{{create_account_status_id}}`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --X-Security-Token
    optional    string    header    如果正在使用临时安全凭据，则此header是必需的，该值是临时安全凭据的安全令牌（会话令牌）。
  --create_account_status_id
    required    string    path    指定唯一标识CreateAccount请求的ID值。
```

## 请求示例

```bash
hcloud Organizations ShowCreateAccountStatus --cli-profile=profileName --create_account_status_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  create_account_status.account_id
    string    如果账号创建成功，则为新账号的唯一标识符（ID）。
  create_account_status.account_name
    string    账号名称
  create_account_status.completed_at
    string    创建账号和完成请求的日期和时间。
  create_account_status.created_at
    string    请求创建账号的日期和时间。
  create_account_status.id
    string    请求的唯一标识符（ID）。您可以从创建账号的初始CreateAccount请求的响应中获得此值。
  create_account_status.state
    string    创建账号的异步请求的状态，in_progress：处理中，succeeded：成功，failed：失败。
  create_account_status.failure_reason
    string    如果请求失败，则说明失败原因。
  create_account_status.failure_detail_msg.error_msg
    string    透传错误码
  create_account_status.failure_detail_msg.encoded_authorization_message
    string    透传鉴权失败信息
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "create_account_status": {
    "account_id": "0a6d25d23900d45c0faac010e0fb4de0",
    "account_name": "paas_iam_573331",
    "completed_at": "2022-08-24T06:41:15Z",
    "created_at": "2022-08-24T06:41:15Z",
    "failure_reason": "string",
    "id": "h-awjp43m7bz3b8jgy5v61jrfwakt3og8w",
    "state": "in_progress"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
