# SetDefaultPolicyVersionV5

该接口可以用于将指定身份策略的指定版本设置为默认版本。

- 云服务：IAM（IAM）
- 接口版本：v5
- 请求方式：`POST /v5/policies/{{policy_id}}/versions/{{version_id}}/set-default`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --policy_id
    required    string    path    身份策略ID，长度为1到64个字符，只包含字母、数字和"-"的字符串。
  --version_id
    required    string    path    身份策略版本号，以"v"开头后跟数字的字符串，例如"v5"。
```

## 请求示例

```bash
hcloud IAM SetDefaultPolicyVersionV5/v5 --cli-profile=profileName --policy_id=value --version_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 错误响应示例（HTTP 403）

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string",
  "request_id": "string"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "string",
  "error_msg": "string",
  "request_id": "string"
}
```
### 错误响应示例（HTTP 409）

```json
{
  "error_code": "string",
  "error_msg": "string",
  "request_id": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
