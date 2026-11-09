# InviteAccount

向另一个账号发送邀请，受邀账号将以成员账号加入您的组织。此操作只能由组织的管理账号调用。

- 云服务：Organizations（Organizations）
- 接口版本：v1
- 请求方式：`POST /v1/organizations/accounts/invite`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --X-Security-Token
    optional    string    header    如果正在使用临时安全凭据，则此header是必需的，该值是临时安全凭据的安全令牌（会话令牌）。
  --notes
    required    string    body    给收件账号所有者的邮件中的附加信息。
  --target.entity
    required    string    body    如果指定 'type:account'，则必须提供账号ID作为实体。如果指定 'type:name'，则必须指定账号名称作为实体。
  --target.type
    required    string    body    目标类型，account：账户id，name：账户名称。
  --tags.[N].key
    optional    string    body    标签键的密钥标识符或名称。
  --tags.[N].value
    optional    string    body    与标签键关联的字符串值。您可以将标签的值设置为空字符串，但不能将标签的值设置为NULL。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud Organizations InviteAccount --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Organizations InviteAccount --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "notes": "string",
    "tags": [
      {
        "key": "string",
        "value": "string"
      }
    ],
    "target": {
      "entity": "string",
      "type": "string"
    }
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Organizations InviteAccount --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  handshake.id
    string    邀请（握手）的唯一标识符（ID）。源账号在发起邀请（握手）时创建ID。
  handshake.urn
    string    邀请（握手）的统一资源名称。
  handshake.updated_at
    string    邀请（握手）请求被接受、取消、拒绝或到期的日期和时间。
  handshake.created_at
    string    提出邀请（握手）请求的日期和时间。
  handshake.expired_at
    string    邀请（握手）过期的日期和时间。
  handshake.management_account_id
    string    组织管理账号的唯一标识符（ID）。
  handshake.management_account_name
    string    组织管理账号的名称。
  handshake.organization_id
    string    组织的唯一标识符（ID）。
  handshake.notes
    string    给收件账号所有者的邮件中的附加信息。
  handshake.target.type
    string    目标类型，account：账户id，name：账户名称。
  handshake.target.entity
    string    如果指定 'type:account'，则必须提供账号ID作为实体。如果指定 'type:name'，则必须指定账号名称作为实体。
  handshake.status
    string    邀请（握手）的当前状态, pending：邀请中；accepted：接受邀请；cancelled：取消邀请；declined：拒绝邀请；expired：邀请过期。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "handshake": {
    "created_at": "2022-08-25T08:11:20Z",
    "expired_at": "2022-09-08T08:11:20Z",
    "id": "h-awjp43m7bz3b8jgy5v61jrfwakt3og8w",
    "management_account_id": "0a6d25d23900d45c0faac010e0fb4de0",
    "management_account_name": "paas_iam_573331",
    "notes": "test-notes",
    "organization_id": "o-fhkmi6mek7wlqdp6nideqhb47qwtjdsv",
    "status": "pending",
    "target": {
      "entity": "05c734152f00d4200f2bc0179ac6c5e0",
      "type": "account"
    },
    "updated_at": "2022-08-25T08:11:53Z",
    "urn": "organizations::0a6d25d23900d45c0faac010e0fb4de0:policy:o-fhkmi6mek7wlqdp6nideqhb47qwtjdsv/service_control_policy/p-b4wpejd02o66g0pvfinvsatp4t9krfum"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
