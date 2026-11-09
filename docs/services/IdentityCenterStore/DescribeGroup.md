# DescribeGroup

根据用户组ID，查询IAM身份中心用户组的详情信息。此操作只能由组织的管理账号或作为服务委托管理员的成员账号调用。

- 云服务：IdentityCenterStore（IdentityCenterStore）
- 接口版本：v1
- 请求方式：`GET /v1/identity-stores/{{identity_store_id}}/groups/{{group_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --X-Security-Token
    optional    string    header    如果正在使用临时安全凭据，则此header是必需的，该值是临时安全凭据的安全令牌（会话令牌）。
  --group_id
    required    string    path    身份源中IdentityCenter用户组的全局唯一标识符（ID）
  --identity_store_id
    required    string    path    身份源的全局唯一标识符（ID）
```

## 请求示例

```bash
hcloud IdentityCenterStore DescribeGroup --cli-profile=profileName --group_id=value --identity_store_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  description
    string    包含组描述的字符串
  display_name
    string    包含组显示名称的字符串
  external_id
    string    外部身份源分配给此资源的标识符
  external_ids.[N].id
    string    外部身份提供商颁发给此资源的标识符
  external_ids.[N].issuer
    string    外部标识符的颁发者
  group_id
    string    身份源中IdentityCenter用户组的全局唯一标识符（ID）
  identity_store_id
    string    身份源的全局唯一标识符（ID）
  created_at
    integer    创建时的时间戳
  created_by
    string    创建者
  updated_at
    integer    更新时的时间戳
  updated_by
    string    更新者
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "created_at": 1677175760379,
  "created_by": "5146d03d8aaaaaaaaaaaabbae60620a5",
  "description": "示例用户组",
  "display_name": "用户组名g1",
  "external_ids": null,
  "group_id": "0efaa0db-6aa4-7aaa-6aa5-c222aaaaf31a",
  "identity_store_id": "d-a00aaaa33f",
  "updated_at": 1677175760379,
  "updated_by": "5146d03d8aaaaaaaaaaaabbae60620a5"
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
