# ImportExternalIdPCertificate

导入外部身份提供商证书。此操作只能由组织的管理账号或作为服务委托管理员的成员账号调用。

- 云服务：IdentityCenterStore（IdentityCenterStore）
- 接口版本：v1
- 请求方式：`POST /v1/identity-stores/{{identity_store_id}}/external-idp/{{idp_id}}/certificate`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Security-Token
    optional    string    header    如果正在使用临时安全凭据，则此header是必需的，该值是临时安全凭据的安全令牌（会话令牌）。
  --identity_store_id
    required    string    path    身份源的全局唯一标识符（ID）
  --idp_id
    required    string    path    外部身份提供商的全局唯一标识符（ID）
  --certificate_use
    required    string    body    身份提供商证书用途，目前仅支持签名
  --x509_certificate_in_pem
    required    string    body    PEM格式的身份提供商证书内容
```

## 请求示例

1. 执行 `hcloud IdentityCenterStore ImportExternalIdPCertificate --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IdentityCenterStore ImportExternalIdPCertificate --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "certificate_use": "value",
    "x509_certificate_in_pem": "value"
  },
  "path": {
    "identity_store_id": "value",
    "idp_id": "value"
  }
}
```

```bash
hcloud IdentityCenterStore ImportExternalIdPCertificate --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "certificate_id": "cef00a42-28a6-4218-a137-xxxxxxxx"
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
