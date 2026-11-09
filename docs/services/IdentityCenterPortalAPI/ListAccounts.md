# ListAccounts

列出分配给用户的所有账号

- 云服务：IdentityCenterPortalAPI（IdentityCenterPortalAPI）
- 接口版本：v1
- 请求方式：`GET /v1/assigned-accounts`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --access-token
    required    string    header    创建令牌接口调用签发的访问令牌
  --limit
    optional    integer    query    页面中最大结果数量。
  --marker
    optional    string    query    分页标记。非分页的接口，不使用该值。
```

## 请求示例

```bash
hcloud IdentityCenterPortalAPI ListAccounts --cli-profile=profileName --access-token=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  account_list.[N].account_id
    string    分配给用户的账号的全局唯一标识符（ID）
  account_list.[N].account_name
    string    分配给用户的账号的名称
  account_list.[N].email_address
    string    分配给用户的账号的电子邮箱地址
  page_info
    string    包含分页信息的对象
  page_info.next_marker
    string    如果存在，则表示可用的输出比当前响应中包含的输出多。在对操作的后续调用中，在标签请求参数中使用此值，以获取输出的下一部分。您应该重复此操作，直到next_marker响应元素返回为null
  page_info.current_count
    integer    本页返回条目数量
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "account_list": [
    {
      "account_id": "5146d03d8aaaaaaaaaaaabbae60620a5",
      "account_name": "example-account-name",
      "email_address": "email@example.com"
    }
  ],
  "page_info": {
    "current_count": 1,
    "next_marker": null
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
