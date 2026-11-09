# DescribeGroupMembership

根据关联关系ID，查询此关联关系的详情信息。此操作只能由组织的管理账号或作为服务委托管理员的成员账号调用。

- 云服务：IdentityCenterStore（IdentityCenterStore）
- 接口版本：v1
- 请求方式：`GET /v1/identity-stores/{{identity_store_id}}/group-memberships/{{membership_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --X-Security-Token
    optional    string    header    如果正在使用临时安全凭据，则此header是必需的，该值是临时安全凭据的安全令牌（会话令牌）。
  --identity_store_id
    required    string    path    身份源的全局唯一标识符（ID）
  --membership_id
    required    string    path    身份源中用户和组关联关系的全局唯一标识符（ID）
```

## 请求示例

```bash
hcloud IdentityCenterStore DescribeGroupMembership --cli-profile=profileName --identity_store_id=value --membership_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  group_id
    string    身份源中IdentityCenter用户组的全局唯一标识符（ID）
  identity_store_id
    string    身份源的全局唯一标识符（ID）
  member_id
    string    包含组成员标识符的对象
  member_id.user_id
    string    身份源中IdentityCenter用户的全局唯一标识符（ID）
  membership_id
    string    身份源中用户和组关联关系的全局唯一标识符（ID）
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "group_id": "0efaa0db-6aa4-7aaa-6aa5-c222aaaaf31a",
  "identity_store_id": "d-a00aaaa33f",
  "member_id": {
    "user_id": "ac6aa714-daa7-1aaa-aaa2-6715aaaa4dd9"
  },
  "membership_id": "2b0aa970-7aa4-3aaf-0aae-7a2eaaaae3a5"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "string",
  "error_msg": "string",
  "request_id": "string"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string",
  "request_id": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
