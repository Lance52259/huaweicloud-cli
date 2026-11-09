# ListReceivedHandshakes

列出账号收到的所有邀请。此操作可以由任何账号调用。

- 云服务：Organizations（Organizations）
- 接口版本：v1
- 请求方式：`GET /v1/received-handshakes`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --X-Security-Token
    optional    string    header    如果正在使用临时安全凭据，则此header是必需的，该值是临时安全凭据的安全令牌（会话令牌）。
  --limit
    optional    integer    query    页面中最大结果数量。
  --marker
    optional    string    query    分页标记。
```

## 请求示例

```bash
hcloud Organizations ListReceivedHandshakes --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  handshakes.[N].id
    string    邀请（握手）的唯一标识符（ID）。源账号在发起邀请（握手）时创建ID。
  handshakes.[N].urn
    string    邀请（握手）的统一资源名称。
  handshakes.[N].updated_at
    string    邀请（握手）请求被接受、取消、拒绝或到期的日期和时间。
  handshakes.[N].created_at
    string    提出邀请（握手）请求的日期和时间。
  handshakes.[N].expired_at
    string    邀请（握手）过期的日期和时间。
  handshakes.[N].management_account_id
    string    组织管理账号的唯一标识符（ID）。
  handshakes.[N].management_account_name
    string    组织管理账号的名称。
  handshakes.[N].organization_id
    string    组织的唯一标识符（ID）。
  handshakes.[N].notes
    string    给收件账号所有者的邮件中的附加信息。
  handshakes.[N].target.type
    string    目标类型，account：账户id，name：账户名称。
  handshakes.[N].target.entity
    string    如果指定 'type:account'，则必须提供账号ID作为实体。如果指定 'type:name'，则必须指定账号名称作为实体。
  handshakes.[N].status
    string    邀请（握手）的当前状态, pending：邀请中；accepted：接受邀请；cancelled：取消邀请；declined：拒绝邀请；expired：邀请过期。
  page_info.next_marker
    string    如果存在，则表示可用的输出比当前响应中包含的输出多。在对操作的后续调用中，在标签请求参数中使用此值，以获取输出的下一部分。您应该重复此操作，直到next_marker响应元素返回为null。
  page_info.current_count
    integer    本页返回条目数量
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "handshakes": [
    {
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
      "urn": "organizations::0a6d25d23900d45c0faac010e0fb4de0:handshake:o-fhkmi6mek7wlqdp6nideqhb47qwtjdsv/h-awjp43m7bz3b8jgy5v61jrfwakt3og8w"
    }
  ],
  "page_info": {
    "current_count": 100,
    "next_marker": "ou-taowxgy4xbme6m4x3c2iijbxw7yj8fcw"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
