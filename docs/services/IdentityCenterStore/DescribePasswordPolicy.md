# DescribePasswordPolicy

查询自定义密码策略。此操作只能由组织的管理账号或作为服务委托管理员的成员账号调用。

- 云服务：IdentityCenterStore（IdentityCenterStore）
- 接口版本：v1
- 请求方式：`GET /v1/identity-stores/{{identity_store_id}}/password-policy`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --X-Security-Token
    optional    string    header    如果正在使用临时安全凭据，则此header是必需的，该值是临时安全凭据的安全令牌（会话令牌）。
  --identity_store_id
    required    string    path    身份源的全局唯一标识符（ID）
```

## 请求示例

```bash
hcloud IdentityCenterStore DescribePasswordPolicy --cli-profile=profileName --identity_store_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  password_policy
    string    自定义密码策略信息
  password_policy.minimum_password_length
    integer    最小密码长度
  password_policy.require_lowercase_characters
    boolean    是否要求小写字母
  password_policy.require_numbers
    boolean    是否要求数字
  password_policy.require_symbols
    boolean    是否要求特殊字符
  password_policy.require_uppercase_characters
    boolean    是否要求大写字母
  password_policy.max_password_age
    integer    密码有效期
  password_policy.password_reuse_prevention
    integer    密码重复使用次数，默认只支持1
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "password_policy": {
    "minimum_password_length": 8,
    "password_reuse_prevention": 1,
    "require_lowercase_characters": true,
    "require_numbers": true,
    "require_symbols": true,
    "require_uppercase_characters": true
  }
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
