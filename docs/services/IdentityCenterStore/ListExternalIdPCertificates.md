# ListExternalIdPCertificates

查询外部身份提供商证书列表。此操作只能由组织的管理账号或作为服务委托管理员的成员账号调用。

- 云服务：IdentityCenterStore（IdentityCenterStore）
- 接口版本：v1
- 请求方式：`GET /v1/identity-stores/{{identity_store_id}}/external-idp/{{idp_id}}/certificate`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --X-Security-Token
    optional    string    header    如果正在使用临时安全凭据，则此header是必需的，该值是临时安全凭据的安全令牌（会话令牌）。
  --identity_store_id
    required    string    path    身份源的全局唯一标识符（ID）
  --idp_id
    required    string    path    外部身份提供商的全局唯一标识符（ID）
```

## 请求示例

```bash
hcloud IdentityCenterStore ListExternalIdPCertificates --cli-profile=profileName --identity_store_id=value --idp_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  idp_certificates.[N].certificate_id
    string    证书全局唯一标识符（ID）
  idp_certificates.[N].issuer_name
    string    身份提供商签发者
  idp_certificates.[N].not_after
    number    证书有效期
  idp_certificates.[N].not_before
    number    证书有效期
  idp_certificates.[N].public_key
    string    证书公钥
  idp_certificates.[N].serial_number
    number    证书序列号
  idp_certificates.[N].serial_number_string
    string    证书序列号文本
  idp_certificates.[N].signature_algorithm_name
    string    签名算法
  idp_certificates.[N].subject_name
    string    Subject
  idp_certificates.[N].version
    number    版本
  idp_certificates.[N].x509_Certificate_in_pem
    string    x509格式证书
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "idp_certificates": [
    {
      "certificate_id": "47e2272e-7dc9-4dd0-880b-9exxxxxx",
      "issuer_name": "CN=Microsoft Azure Federated SSO Certificate",
      "not_after": 1799587006000,
      "not_before": 1704892606000,
      "public_key": "your public key",
      "serial_number": 1.0778418080746175e+38,
      "serial_number_string": "107784180807461748442456173960326386288",
      "signature_algorithm_name": "SHA256withRSA",
      "subject_name": "CN=Microsoft Azure Federated SSO Certificate",
      "version": 3,
      "x509_Certificate_in_pem": "X509 Certificate"
    }
  ]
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
