# GetAsymmetricSignatureSwitchV5

该接口用于获取账号非对称签名开关的状态。

- 云服务：IAM（IAM）
- 接口版本：v5
- 请求方式：`GET /v5/asymmetric-signature-switch`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
```

## 请求示例

```bash
hcloud IAM GetAsymmetricSignatureSwitchV5/v5 --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  asymmetric_signature.domain_id
    string    账号ID。
  asymmetric_signature.asymmetric_signature_switch
    boolean    非对称签名开关。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "asymmetric_signature": {
    "asymmetric_signature_switch": true,
    "domain_id": "xxxxx"
  }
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
