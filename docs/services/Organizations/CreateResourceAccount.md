# CreateResourceAccount

创建一个帐号，不携带手机号邮箱联系方式，生成的帐号将自动成为调用此接口的帐号所属组织的成员。此操作只能由组织的管理帐号调用。组织云服务将在新帐号中创建所需的服务关联委托和帐号访问委托。

- 云服务：Organizations（Organizations）
- 接口版本：v1
- 请求方式：`POST /v2/organizations/accounts`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --X-Security-Token
    optional    string    header    如果正在使用临时安全凭据，则此header是必需的，该值是临时安全凭据的安全令牌（会话令牌）。
  --name
    required    string    body    帐号名称。
  --agency_name
    optional    string    body    委托名称
  --description
    optional    string    body    描述信息。
  --tags.[N].key
    optional    string    body    标签键的密钥标识符或名称。
  --tags.[N].value
    optional    string    body    与标签键关联的字符串值。您可以将标签的值设置为空字符串，但不能将标签的值设置为NULL。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud Organizations CreateResourceAccount --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Organizations CreateResourceAccount --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "agency_name": "OrganizationAccountAccessAgency",
    "description": "string",
    "name": "string",
    "tags": [
      {
        "key": "string",
        "value": "string"
      }
    ]
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Organizations CreateResourceAccount --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 202）字段：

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

### 成功响应示例（HTTP 202）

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
